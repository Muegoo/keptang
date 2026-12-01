import { addDemoTransaction, demo, getBalance, onDemoReset } from "#lib/demo.svelte";
import { dayKey, formatBahtInput, parseBaht, type Direction, type DemoAccount, type DemoTransaction, type RecipientRule } from "#lib/model";
import { readSlip } from "#lib/slip-api";
import { classifySlip, slipDateKey, type SlipDocument, type SlipResolution } from "#lib/slip-model";

export type SlipStatus = "queued" | "reading" | "needs_review" | "saved" | "duplicate" | "error";
export type SlipDraft = {
  direction: Direction;
  accountId: string;
  toAccountId: string;
  category: string;
  merchant: string;
  amount: string;
  date: string;
  reference: string;
  referenceConfirmed: boolean;
};
export type SlipQueueItem = {
  id: string;
  file: File;
  hash: string;
  previewUrl: string;
  status: SlipStatus;
  document: SlipDocument | null;
  draft: SlipDraft;
  error: string;
  reasons: string[];
  dirty: boolean;
  committed: boolean;
  transactionId?: string;
};

type ManagerState = { items: SlipQueueItem[]; activeId: string | null; message: string };
type ManagerDeps = {
  revision: () => number;
  accounts: () => DemoAccount[];
  defaults: () => { incomeCategory: string; expenseCategory: string };
  recipientRules?: () => RecipientRule[];
  balance: (accountId: string) => bigint;
  read: (file: File, signal: AbortSignal) => Promise<SlipDocument>;
  add: (transaction: DemoTransaction) => void;
  onReset?: (listener: () => void) => () => void;
};

const validExpenseCategories = ["อาหาร", "เดินทาง", "บ้าน", "สุขภาพ", "ความสุข"];
const validIncomeCategories = ["เงินเดือน", "งานเสริม", "ของขวัญ"];
const maxImageBytes = 10 * 1024 * 1024;
const allowedTypes = new Set(["image/jpeg", "image/png", "image/webp"]);

export function createSlipImportManager(deps: ManagerDeps) {
  const state = $state<ManagerState>({ items: [], activeId: null, message: "" });
  const requests = new Map<string, AbortController>();
  const committedHashes = new Set<string>();
  const committedReferences = new Set<string>();
  let activeReads = 0;
  let intakeGeneration = 0;
  let disposed = false;

  const activeItem = () => state.items.find((item) => item.id === state.activeId) ?? null;

  function referenceKey(document: SlipDocument | null, reference = document?.document.reference ?? ""): string {
    if (!document || !reference.trim()) return "";
    return `${document.document.issuer.trim().toLowerCase()}\u0000${reference.trim().toLocaleLowerCase()}`;
  }

  function hasReferenceCollision(item: SlipQueueItem): boolean {
    if (item.committed) return false;
    const key = referenceKey(item.document, item.draft.reference);
    return !!key && committedReferences.has(key);
  }

  function revoke(item: SlipQueueItem): void {
    const request = requests.get(item.id);
    if (request) {
      request.abort();
      requests.delete(item.id);
    }
    if (item.previewUrl) URL.revokeObjectURL(item.previewUrl);
  }

  function removeItem(item: SlipQueueItem): void {
    revoke(item);
    state.items = state.items.filter((row) => row.id !== item.id);
    if (state.activeId === item.id) state.activeId = state.items[0]?.id ?? null;
  }

  function clearPending(clearMessage = true): void {
    intakeGeneration += 1;
    const pending = state.items.filter((item) => !item.committed);
    for (const item of pending) revoke(item);
    state.items = state.items.filter((item) => item.committed);
    if (!state.items.some((item) => item.id === state.activeId)) state.activeId = state.items[0]?.id ?? null;
    if (clearMessage) state.message = "";
  }

  function cleanupQueue(): void {
    intakeGeneration += 1;
    for (const item of [...state.items]) revoke(item);
    state.items = [];
    state.activeId = null;
    state.message = "";
  }

  function resetSession(): void {
    cleanupQueue();
    committedHashes.clear();
    committedReferences.clear();
  }

  function destroy(): void {
    disposed = true;
    cleanupQueue();
    unsubscribeReset?.();
  }

  const unsubscribeReset = deps.onReset?.(resetSession);

  function setDraft(id: string, field: keyof SlipDraft, value: string | boolean): void {
    const item = state.items.find((row) => row.id === id);
    if (!item || item.committed) return;
    item.draft[field] = value as never;
    item.dirty = true;
    if (field === "reference") item.draft.referenceConfirmed = false;
    if (item.status === "needs_review") item.error = "";
  }

  function classify(document: SlipDocument): SlipResolution {
    return classifySlip(document, deps.accounts(), deps.defaults(), deps.balance, deps.recipientRules?.() ?? []);
  }

  function toDraft(document: SlipDocument, result: SlipResolution): SlipDraft {
    return {
      direction: result.direction,
      accountId: result.accountId || "",
      toAccountId: result.toAccountId || "",
      category: result.category,
      merchant: result.merchant || document.document.counterparty,
      amount: result.amountSatang === null ? "" : formatBahtInput(result.amountSatang),
      date: result.date || slipDateKey(document.document.occurred_at),
      reference: document.document.reference,
      referenceConfirmed: false,
    };
  }

  function transactionFor(item: SlipQueueItem, values: SlipDraft): DemoTransaction | null {
    const amountSatang = parseBaht(values.amount);
    if (amountSatang === null || amountSatang <= 0n) {
      item.error = "ใส่จำนวนเงินมากกว่า 0 และใช้ทศนิยมได้ไม่เกิน 2 ตำแหน่ง";
      return null;
    }
    const date = new Date(`${values.date}T12:00:00`);
    if (!values.date || Number.isNaN(date.getTime()) || dayKey(date) !== values.date) {
      item.error = "เลือกวันที่ที่ถูกต้อง";
      return null;
    }
    const account = deps.accounts().find((candidate) => candidate.id === values.accountId);
    if (!account) {
      item.error = "เลือกบัญชีที่มีอยู่ในข้อมูลตัวอย่าง";
      return null;
    }
    if (values.direction === "transfer") {
      if (!values.toAccountId || values.toAccountId === values.accountId || !deps.accounts().some((candidate) => candidate.id === values.toAccountId)) {
        item.error = "เลือกบัญชีต้นทางและปลายทางคนละบัญชี";
        return null;
      }
      if (deps.balance(values.accountId) < amountSatang) {
        item.error = "ยอดเงินในบัญชีต้นทางไม่พอ";
        return null;
      }
    } else {
      if (!values.merchant.trim()) {
        item.error = "ใส่ชื่อรายการหรือร้านค้า";
        return null;
      }
      if (values.direction === "expense" && deps.balance(values.accountId) < amountSatang) {
        item.error = "ยอดเงินในบัญชีต้นทางไม่พอ";
        return null;
      }
      const valid = values.direction === "income" ? validIncomeCategories.includes(values.category) : validExpenseCategories.includes(values.category);
      if (!valid) {
        item.error = "เลือกหมวดหมู่ก่อนบันทึกรายการ";
        return null;
      }
    }
    return {
      id: `document-${Date.now()}-${Math.random().toString(36).slice(2, 8)}`,
      date: values.date,
      amountSatang,
      direction: values.direction,
      category: values.direction === "transfer" ? "" : values.category,
      merchant: values.direction === "transfer" ? "ย้ายเงินระหว่างบัญชี" : values.merchant.trim(),
      accountId: values.accountId,
      ...(values.direction === "transfer" ? { toAccountId: values.toAccountId } : {}),
      source: "document",
      ...(values.reference.trim() ? { reference: values.reference.trim() } : {}),
    };
  }

  function markSaved(item: SlipQueueItem, transaction: DemoTransaction): void {
    if (item.committed || !item.hash || committedHashes.has(item.hash)) return;
    item.committed = true;
    committedHashes.add(item.hash);
    const key = referenceKey(item.document, transaction.reference ?? "");
    if (key) committedReferences.add(key);
    deps.add(transaction);
    item.transactionId = transaction.id;
    item.status = "saved";
    item.error = "";
    item.reasons = [];
  }

  function attemptAutomaticCommit(item: SlipQueueItem, revision: number): boolean {
    if (revision !== deps.revision() || item.dirty || item.committed || !item.document || !item.hash || committedHashes.has(item.hash)) return false;
    if (hasReferenceCollision(item)) {
      item.status = "needs_review";
      item.reasons = ["reference_possible_duplicate"];
      item.error = "เลขอ้างอิงนี้เคยอยู่ในสลิปที่บันทึกแล้ว ตรวจรายการก่อนบันทึกซ้ำ";
      return false;
    }
    const result = classify(item.document);
    item.reasons = result.reasons;
    item.draft = toDraft(item.document, result);
    if (result.status !== "auto") {
      item.status = "needs_review";
      return false;
    }
    const transaction = transactionFor(item, item.draft);
    if (!transaction) {
      item.status = "needs_review";
      return false;
    }
    if (revision !== deps.revision() || item.committed || committedHashes.has(item.hash)) return false;
    markSaved(item, transaction);
    return item.committed;
  }

  function schedule(): void {
    if (disposed) return;
    while (activeReads < 2) {
      const item = state.items.find((row) => row.status === "queued" && row.hash.length > 0);
      if (!item) return;
      void readItem(item);
    }
  }

  async function readItem(item: SlipQueueItem): Promise<void> {
    const controller = new AbortController();
    const revision = deps.revision();
    requests.set(item.id, controller);
    activeReads += 1;
    item.status = "reading";
    item.error = "";
    try {
      const document = await deps.read(item.file, controller.signal);
      if (revision !== deps.revision() || !state.items.some((row) => row.id === item.id)) return;
      item.document = document;
      const resolution = classify(document);
      item.draft = toDraft(document, resolution);
      item.reasons = resolution.reasons;
      item.status = "needs_review";
      attemptAutomaticCommit(item, revision);
    } catch (error) {
      if (revision !== deps.revision() || !state.items.some((row) => row.id === item.id)) return;
      if (controller.signal.aborted) return;
      item.status = "error";
      item.error = error instanceof Error ? error.message : "อ่านสลิปไม่สำเร็จ ลองอีกครั้ง";
    } finally {
      if (requests.get(item.id) === controller) requests.delete(item.id);
      activeReads = Math.max(0, activeReads - 1);
      schedule();
    }
  }

  async function digest(file: File): Promise<string> {
    const data = await file.arrayBuffer();
    const hash = await crypto.subtle.digest("SHA-256", data);
    return Array.from(new Uint8Array(hash), (byte) => byte.toString(16).padStart(2, "0")).join("");
  }

  async function enqueueFiles(files: FileList | File[]): Promise<void> {
    const added = Array.from(files);
    const revision = deps.revision();
    const generation = intakeGeneration;
    let rejectedByLimit = false;
    for (const file of added) {
      if (disposed || revision !== deps.revision() || generation !== intakeGeneration) break;
      if (state.items.length >= 30) {
        rejectedByLimit = true;
        continue;
      }
      const item = $state<SlipQueueItem>({
        id: `slip-${Date.now()}-${Math.random().toString(36).slice(2, 8)}`,
        file, hash: "", previewUrl: "", status: "queued", document: null,
        draft: { direction: "expense", accountId: "", toAccountId: "", category: "", merchant: "", amount: "", date: "", reference: "", referenceConfirmed: false },
        error: "", reasons: [], dirty: false, committed: false,
      });
      state.items.push(item);
      if (!state.activeId) state.activeId = item.id;
      if (!allowedTypes.has(file.type)) {
        item.status = "error";
        item.error = "รองรับเฉพาะรูป JPEG, PNG หรือ WebP";
        continue;
      }
      if (file.size > maxImageBytes) {
        item.status = "error";
        item.error = "รูปสลิปต้องมีขนาดไม่เกิน 10 MiB";
        continue;
      }
      try {
        item.previewUrl = URL.createObjectURL(file);
        item.hash = await digest(file);
      } catch {
        item.status = "error";
        item.error = "เปิดรูปนี้ไม่ได้ ลองเลือกรูปอื่น";
        continue;
      }
      if (revision !== deps.revision() || generation !== intakeGeneration) break;
      if (!state.items.some((row) => row.id === item.id)) continue;
      const existing = state.items.find((row) => row.id !== item.id && row.hash === item.hash);
      if (existing) {
        removeItem(item);
        state.activeId = existing.id;
        state.message = "รูปนี้อยู่ในคิวแล้ว เปิดรายการเดิมเพื่อตรวจสอบ";
        continue;
      }
      if (committedHashes.has(item.hash)) {
        item.status = "duplicate";
        item.error = "สลิปไฟล์นี้บันทึกรายการไว้แล้วใน session นี้";
        continue;
      }
      schedule();
    }
    if (rejectedByLimit && generation === intakeGeneration) state.message = "เพิ่มได้สูงสุด 30 รูปต่อคิว นำรูปที่ไม่ใช้หรือกดล้างคิวก่อน";
    schedule();
  }

  function retry(id: string): void {
    const item = state.items.find((row) => row.id === id);
    if (!item || item.status !== "error" || !item.hash || item.committed) return;
    item.status = "queued";
    item.error = "";
    schedule();
  }

  function select(id: string): void {
    if (state.items.some((item) => item.id === id)) state.activeId = id;
  }

  function remove(id: string): void {
    const item = state.items.find((row) => row.id === id);
    if (item && !item.committed && item.status !== "saved") removeItem(item);
  }

  function recheckNames(id: string): void {
    const item = state.items.find((row) => row.id === id);
    if (!item?.document || item.committed) return;
    const revision = deps.revision();
    const resolution = classify(item.document);
    if (item.dirty) {
      item.reasons = [...resolution.reasons, "manual_edits_needs_review"];
      if (hasReferenceCollision(item) && !item.reasons.includes("reference_possible_duplicate")) item.reasons.push("reference_possible_duplicate");
      item.error = "";
      item.status = "needs_review";
      return;
    }
    item.draft = toDraft(item.document, resolution);
    item.reasons = resolution.reasons;
    item.error = "";
    item.status = "needs_review";
    attemptAutomaticCommit(item, revision);
  }

  function saveReviewed(id: string): boolean {
    const item = state.items.find((row) => row.id === id);
    if (!item?.document || item.status !== "needs_review" || item.committed || !item.hash) return false;
    const revision = deps.revision();
    if (revision !== deps.revision() || committedHashes.has(item.hash)) {
      item.status = "duplicate";
      item.error = "สลิปไฟล์นี้ถูกบันทึกไปแล้ว";
      return false;
    }
    if (hasReferenceCollision(item) && !item.draft.referenceConfirmed) {
      item.error = "ตรวจสอบเลขอ้างอิง หรือยืนยันว่ารายการนี้ไม่ซ้ำก่อนบันทึก";
      return false;
    }
    item.error = "";
    const transaction = transactionFor(item, item.draft);
    if (!transaction) return false;
    if (revision !== deps.revision() || item.committed || committedHashes.has(item.hash)) return false;
    markSaved(item, transaction);
    return item.committed;
  }

  function markExisting(id: string): void {
    const item = state.items.find((row) => row.id === id);
    if (!item || item.committed) return;
    if (!committedHashes.has(item.hash) && !hasReferenceCollision(item)) return;
    item.status = "duplicate";
    item.error = "ทำเครื่องหมายว่าเป็นรายการที่มีอยู่แล้ว";
    item.committed = true;
    if (item.hash) committedHashes.add(item.hash);
  }

  function reassessPending(): void {
    for (const item of state.items) if (item.status === "needs_review" && !item.committed && !item.dirty) recheckNames(item.id);
  }

  return {
    state,
    activeItem,
    enqueueFiles,
    retry,
    select,
    remove,
    clearQueue: clearPending,
    recheckNames,
    reassessPending,
    setDraft,
    saveReviewed,
    markExisting,
    hasReferenceCollision,
    destroy,
  };
}

export const slipImports = createSlipImportManager({
  revision: () => demo.resetRevision,
  accounts: () => demo.accounts,
  defaults: () => demo.slipDefaults,
  recipientRules: () => demo.recipientRules,
  balance: getBalance,
  read: readSlip,
  add: (transaction) => {
    addDemoTransaction(transaction);
    demo.selectedDate = transaction.date;
    demo.selectedMonth = transaction.date.slice(0, 7);
  },
  onReset: onDemoReset,
});
