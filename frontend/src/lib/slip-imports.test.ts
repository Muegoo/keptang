import { describe, expect, it, vi } from "vitest";
import type { DemoAccount, DemoTransaction, RecipientRule } from "#lib/model";
import { createSlipImportManager } from "#lib/slip-imports.svelte";
import type { SlipDocument } from "#lib/slip-model";

const accounts: DemoAccount[] = [{
  id: "bank-1", name: "ธนาคารตัวอย่าง", kind: "bank", openingSatang: 100000n,
  identity: { aliases: ["คุณ มีนา"], bankCode: "bbl", accountSuffix: "1234" },
}];
const document = (): SlipDocument => ({
  document: {
    type: "transfer", issuer: "bbl", amount_satang: "2500", occurred_at: "2026-10-26T12:30:00+07:00",
    counterparty: "ร้านข้าว", reference: "ref-1",
    confidence: { amount: "high", counterparty: "high", occurred_at: "high" },
  },
  parties: {
    sender: { name: "คุณ มีนา", bank_code: "bbl", account_suffix: "1234", confidence: "high", complete: true },
    recipient: { name: "ร้านข้าว", bank_code: "scb", account_suffix: "5678", confidence: "high", complete: true },
  },
  reference_trusted: false, review_reasons: [],
});

function makeManager(overrides: {
  read?: (file: File, signal: AbortSignal) => Promise<SlipDocument>;
  balance?: (id: string) => bigint;
  accounts?: DemoAccount[];
  defaults?: () => { incomeCategory: string; expenseCategory: string };
  recipientRules?: () => RecipientRule[];
} = {}) {
  let revision = 0;
  let resetListener: (() => void) | undefined;
  const added: DemoTransaction[] = [];
  const manager = createSlipImportManager({
    revision: () => revision,
    accounts: () => overrides.accounts ?? accounts,
    defaults: overrides.defaults ?? (() => ({ incomeCategory: "เงินเดือน", expenseCategory: "อาหาร" })),
    recipientRules: overrides.recipientRules,
    balance: overrides.balance ?? (() => 100000n),
    read: overrides.read ?? (async () => document()),
    add: (transaction) => added.push(transaction),
    onReset: (listener) => { resetListener = listener; return () => { resetListener = undefined; }; },
  });
  return {
    manager, added,
    reset() { revision += 1; resetListener?.(); },
    revision() { return revision; },
  };
}

function image(name = "slip.png", bytes = "same-slip-content") {
  return new File([bytes], name, { type: "image/png" });
}

describe("slip import queue", () => {
  it("keeps saved items in the queue and deduplicates by content hash", async () => {
    const { manager, added } = makeManager();
    const file = image();
    await manager.enqueueFiles([file]);
    await vi.waitFor(() => expect(manager.state.items[0]?.status).toBe("saved"));
    expect(added).toHaveLength(1);
    manager.remove(manager.state.items[0].id);
    expect(manager.state.items).toHaveLength(1);
    await manager.enqueueFiles([image("renamed.png")]);
    expect(manager.state.items[0]?.status).toBe("saved");
    expect(added).toHaveLength(1);
    manager.destroy();
  });

  it("retains saved linkage and duplicate evidence after ledger correction", async () => {
    const { manager, added } = makeManager();
    await manager.enqueueFiles([image("first.png", "original-hash")]);
    await vi.waitFor(() => expect(manager.state.items[0]?.status).toBe("saved"));
    const original = added[0]!;
    expect(manager.state.items[0]!.transactionId).toBe(original.id);
    added[0] = { ...original, merchant: "แก้ชื่อ", amountSatang: 1000n };
    await manager.enqueueFiles([image("same.png", "original-hash")]);
    expect(added).toHaveLength(1);
    await manager.enqueueFiles([image("new.png", "different-hash")]);
    await vi.waitFor(() => expect(manager.state.items.find(item => item.file.name === "new.png")?.status).toBe("needs_review"));
    expect(manager.state.items.find(item => item.file.name === "new.png")?.reasons).toContain("reference_possible_duplicate");
    expect(added).toHaveLength(1);
    manager.destroy();
  });

  it("clears pending items while retaining saved items, then reset clears all", async () => {
    const revoke = vi.spyOn(URL, "revokeObjectURL");
    const read = vi.fn(async (file: File) => {
      if (file.name === "pending.png") throw new Error("OCR unavailable");
      return document();
    });
    const { manager, reset } = makeManager({ read });
    await manager.enqueueFiles([image("saved.png", "saved-content")]);
    await vi.waitFor(() => expect(manager.state.items[0]?.status).toBe("saved"));
    await manager.enqueueFiles([image("pending.png", "pending-content")]);
    await vi.waitFor(() => expect(manager.state.items.find((item) => item.file.name === "pending.png")?.status).toBe("error"));
    expect(manager.state.items).toHaveLength(2);
    const pendingUrl = manager.state.items.find((item) => item.file.name === "pending.png")!.previewUrl;

    manager.clearQueue();
    expect(manager.state.items.map((item) => item.status)).toEqual(["saved"]);
    expect(revoke).toHaveBeenCalledWith(pendingUrl);
    manager.remove(manager.state.items[0]!.id);
    expect(manager.state.items).toHaveLength(1);
    const savedUrl = manager.state.items[0]!.previewUrl;

    reset();
    expect(manager.state.items).toHaveLength(0);
    expect(revoke).toHaveBeenCalledWith(savedUrl);
    await manager.enqueueFiles([image("saved-again.png", "saved-again-content")]);
    await vi.waitFor(() => expect(manager.state.items[0]?.status).toBe("saved"));
    const finalUrl = manager.state.items[0]!.previewUrl;
    manager.destroy();
    expect(manager.state.items).toHaveLength(0);
    expect(revoke).toHaveBeenCalledWith(finalUrl);
    revoke.mockRestore();
  });

  it("focuses the existing item for matching files while OCR is pending or after save", async () => {
    const read = vi.fn(async () => document());
    const { manager, added } = makeManager({ read });
    const first = image("same.png", "same-content");
    const second = image("same-copy.png", "same-content");
    const firstIntake = manager.enqueueFiles([first]);
    const secondIntake = manager.enqueueFiles([second]);
    await Promise.all([firstIntake, secondIntake]);
    await vi.waitFor(() => expect(manager.state.items[0]?.status).toBe("saved"));
    expect(manager.state.items).toHaveLength(1);
    expect(added).toHaveLength(1);
    expect(read).toHaveBeenCalledTimes(1);

    await manager.enqueueFiles([image("same-again.png", "same-content")]);
    expect(manager.state.items).toHaveLength(1);
    expect(manager.state.items[0]?.status).toBe("saved");
    expect(added).toHaveLength(1);
    expect(read).toHaveBeenCalledTimes(1);
    manager.destroy();
  });

  it("preserves edited fields and requires manual save after rechecking settings", async () => {
    let expenseCategory = "";
    const { manager, added } = makeManager({ defaults: () => ({ incomeCategory: "เงินเดือน", expenseCategory }) });
    await manager.enqueueFiles([image()]);
    await vi.waitFor(() => expect(manager.state.items[0]?.status).toBe("needs_review"));
    const item = manager.state.items[0];
    manager.setDraft(item.id, "amount", "99");
    expenseCategory = "อาหาร";
    manager.recheckNames(item.id);
    expect(item.draft.amount).toBe("99");
    expect(item.status).toBe("needs_review");
    expect(item.reasons).toContain("manual_edits_needs_review");
    expect(added).toHaveLength(0);

    manager.setDraft(item.id, "category", "อาหาร");
    expect(manager.saveReviewed(item.id)).toBe(true);
    expect(added).toHaveLength(1);
    expect(added[0]?.amountSatang).toBe(9900n);
    expect(manager.saveReviewed(item.id)).toBe(false);
    expect(added).toHaveLength(1);
    manager.destroy();
  });

  it("leaves unresolved transfer accounts blank and blocks save until both are chosen", async () => {
    const secondAccount: DemoAccount = {
      id: "bank-2", name: "ธนาคารสอง", kind: "bank", openingSatang: 100000n,
      identity: { aliases: ["ชื่อที่ไม่เกี่ยวข้อง"], bankCode: "scb", accountSuffix: "9999" },
    };
    const unresolved = document();
    unresolved.parties.sender = { name: "คนที่ไม่รู้จัก", bank_code: "bbl", account_suffix: "9999", confidence: "high", complete: true };
    unresolved.parties.recipient = { name: "ร้านที่ไม่รู้จัก", bank_code: "scb", account_suffix: "8888", confidence: "high", complete: true };
    const { manager, added } = makeManager({ accounts: [accounts[0]!, secondAccount], read: async () => unresolved });
    await manager.enqueueFiles([image()]);
    await vi.waitFor(() => expect(manager.state.items[0]?.status).toBe("needs_review"));
    const item = manager.state.items[0];
    expect(item.draft.direction).toBe("transfer");
    expect(item.draft.accountId).toBe("");
    expect(item.draft.toAccountId).toBe("");
    expect(manager.saveReviewed(item.id)).toBe(false);
    expect(added).toHaveLength(0);

    manager.setDraft(item.id, "accountId", "bank-1");
    manager.setDraft(item.id, "toAccountId", "bank-2");
    expect(manager.saveReviewed(item.id)).toBe(true);
    expect(added).toHaveLength(1);
    expect(added[0]?.accountId).toBe("bank-1");
    expect(added[0]?.toAccountId).toBe("bank-2");
    manager.destroy();
  });

  it("discards a late OCR result when synchronous demo reset advances the revision", async () => {
    let finishRead: ((value: SlipDocument) => void) | undefined;
    const read = vi.fn(() => new Promise<SlipDocument>((resolve) => { finishRead = resolve; }));
    const { manager, added, reset } = makeManager({ read });
    await manager.enqueueFiles([image()]);
    await vi.waitFor(() => expect(manager.state.items[0]?.status).toBe("reading"));
    reset();
    finishRead?.(document());
    await vi.waitFor(() => expect(read).toHaveBeenCalledTimes(1));
    await new Promise((resolve) => setTimeout(resolve, 0));
    expect(manager.state.items).toHaveLength(0);
    expect(added).toHaveLength(0);
    manager.destroy();
  });

  it("enforces the queue cap across overlapping selections", async () => {
    const { manager } = makeManager({ read: async () => { throw new Error("OCR unavailable"); } });
    const first = Array.from({ length: 20 }, (_, index) => image(`first-${index}.png`, `first-${index}`));
    const second = Array.from({ length: 20 }, (_, index) => image(`second-${index}.png`, `second-${index}`));
    await Promise.all([manager.enqueueFiles(first), manager.enqueueFiles(second)]);
    expect(manager.state.items).toHaveLength(30);
    expect(manager.state.message).toContain("30 รูป");
    manager.destroy();
  });

  it("does not restore an intake batch after reset while hashing is pending", async () => {
    const { manager, reset } = makeManager();
    const file = image();
    let finishBytes: ((value: ArrayBuffer) => void) | undefined;
    Object.defineProperty(file, "arrayBuffer", { value: () => new Promise<ArrayBuffer>((resolve) => { finishBytes = resolve; }) });
    const intake = manager.enqueueFiles([file, image("later.png", "later")]);
    await vi.waitFor(() => expect(manager.state.items).toHaveLength(1));
    reset();
    finishBytes?.(new TextEncoder().encode("same-slip-content").buffer);
    await intake;
    expect(manager.state.items).toHaveLength(0);
    manager.destroy();
  });

  it("does not restore an intake batch after clearing while hashing is pending", async () => {
    const read = vi.fn(async () => document());
    const { manager, added } = makeManager({ read });
    const file = image();
    let finishBytes: ((value: ArrayBuffer) => void) | undefined;
    Object.defineProperty(file, "arrayBuffer", { value: () => new Promise<ArrayBuffer>((resolve) => { finishBytes = resolve; }) });
    const intake = manager.enqueueFiles([file, image("later.png", "later")]);
    await vi.waitFor(() => expect(manager.state.items).toHaveLength(1));
    manager.clearQueue();
    finishBytes?.(new TextEncoder().encode("same-slip-content").buffer);
    await intake;
    expect(manager.state.items).toHaveLength(0);
    expect(added).toHaveLength(0);
    expect(read).not.toHaveBeenCalled();
    manager.destroy();
  });

  it("drains new work after old aborted reads settle", async () => {
    const pending: Array<(value: SlipDocument) => void> = [];
    const read = vi.fn(() => new Promise<SlipDocument>((resolve) => { pending.push(resolve); }));
    const { manager, added, reset } = makeManager({ read });
    await manager.enqueueFiles([image("old-1.png", "old-1"), image("old-2.png", "old-2")]);
    await vi.waitFor(() => expect(read).toHaveBeenCalledTimes(2));
    reset();
    await manager.enqueueFiles([image("new.png", "new")]);
    await vi.waitFor(() => expect(manager.state.items.some((item) => item.status === "queued")).toBe(true));
    pending[0](document());
    pending[1](document());
    await vi.waitFor(() => expect(read).toHaveBeenCalledTimes(3));
    pending[2](document());
    await vi.waitFor(() => expect(manager.state.items[0]?.status).toBe("saved"));
    expect(added).toHaveLength(1);
    manager.destroy();
  });
});


describe("recipient rule reassessment", () => {
  it("rechecks untouched pending items while preserving dirty and saved items", async () => {
    let rules: RecipientRule[] = [];
    const { manager, added } = makeManager({ defaults: () => ({ incomeCategory: "เงินเดือน", expenseCategory: "" }), recipientRules: () => rules });
    await manager.enqueueFiles([image("pending.png", "pending"), image("dirty.png", "dirty")]);
    await vi.waitFor(() => expect(manager.state.items.every((item) => item.status === "needs_review")).toBe(true));
    const dirty = manager.state.items.find((item) => item.file.name === "dirty.png")!;
    manager.setDraft(dirty.id, "merchant", "แก้เอง");
    rules = [{ id: "meal", label: "ค่าอาหาร", aliases: ["ร้านข้าว"], bankCode: "scb", accountSuffix: "5678", category: "อาหาร" }];
    manager.reassessPending();
    expect(added).toHaveLength(1);
    expect(added[0]).toMatchObject({ merchant: "ค่าอาหาร", category: "อาหาร" });
    expect(dirty.draft.merchant).toBe("แก้เอง");
    expect(dirty.status).toBe("needs_review");
    rules = [{ ...rules[0], label: "ชื่อใหม่" }];
    manager.reassessPending();
    expect(added).toHaveLength(1);
    expect(added[0].merchant).toBe("ค่าอาหาร");
    manager.destroy();
  });
});
