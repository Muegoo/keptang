import { describe, expect, it } from "vitest";
import type { DemoAccount, RecipientRule } from "#lib/model";
import { classifySlip, type SlipDocument, type SlipParty } from "#lib/slip-model";

const goodParty = (name: string, bank_code = "bbl", account_suffix = "1234"): SlipParty => ({
  name, bank_code, account_suffix, confidence: "high", complete: true,
});
const account = (id: string, alias: string): DemoAccount => ({
  id, name: id, kind: "bank", openingSatang: 1000000n,
  identity: { aliases: [alias], bankCode: "bbl", accountSuffix: "1234" },
});
const slip = (sender: SlipParty | null, recipient: SlipParty | null): SlipDocument => ({
  document: {
    type: "transfer", issuer: "bbl", amount_satang: "24500", occurred_at: "2026-10-25T17:30:00Z",
    counterparty: recipient?.name ?? "", reference: "ref-1",
    confidence: { amount: "high", counterparty: "high", occurred_at: "high" },
  },
  parties: { sender, recipient }, reference_trusted: false, review_reasons: [],
});
const defaults = { incomeCategory: "เงินเดือน", expenseCategory: "อาหาร" };

describe("slip classification", () => {
  it("maps an owned sender and external recipient to an expense", () => {
    const result = classifySlip(slip(goodParty("คุณ มีนา"), goodParty("ร้านข้าว", "scb", "9876")), [account("bank-1", "คุณ มีนา")], defaults, () => 50000n);
    expect(result).toMatchObject({ status: "auto", direction: "expense", accountId: "bank-1", category: "อาหาร", merchant: "ร้านข้าว", amountSatang: 24500n, date: "2026-10-26" });
  });

  it("uses the sender as the counterparty for income", () => {
    const result = classifySlip(slip(goodParty("ผู้จ่าย", "scb", "9876"), goodParty("คุณ มีนา")), [account("bank-1", "คุณ มีนา")], defaults);
    expect(result).toMatchObject({ status: "auto", direction: "income", accountId: "bank-1", category: "เงินเดือน", merchant: "ผู้จ่าย" });
  });

  it("classifies different owned accounts as a transfer with no income or expense category", () => {
    const accounts = [account("bank-1", "คุณ มีนา"), { ...account("bank-2", "มีนา"), identity: { aliases: ["มีนา"], bankCode: "kbank" as const, accountSuffix: "5678" } }];
    const result = classifySlip(slip(goodParty("คุณ มีนา"), goodParty("มีนา", "kbank", "5678")), accounts, { incomeCategory: "", expenseCategory: "" });
    expect(result).toMatchObject({ status: "auto", direction: "transfer", accountId: "bank-1", toAccountId: "bank-2", category: "" });
  });

  it("keeps duplicate aliases ambiguous until bank and suffix identify one account", () => {
    const accounts = [account("bank-1", "คุณ มีนา"), { ...account("bank-2", "คุณ มีนา"), identity: { aliases: ["คุณ มีนา"], bankCode: "kbank" as const, accountSuffix: "5678" } }];
    const unknown = classifySlip(slip(goodParty("คุณ มีนา", "", ""), goodParty("ร้านข้าว", "scb", "9876")), accounts, defaults);
    const identified = classifySlip(slip(goodParty("คุณ มีนา", "kbank", "5678"), goodParty("ร้านข้าว", "scb", "9876")), accounts, defaults);
    expect(unknown.status).toBe("review");
    expect(unknown.reasons).toContain("account_identity_needs_review");
    expect(identified).toMatchObject({ status: "auto", accountId: "bank-2" });
  });

  it("does not select a generic duplicate alias by eliminating a hinted account", () => {
    const accounts = [account("bank-specific", "คุณ มีนา"), {
      id: "bank-generic", name: "ธนาคารทั่วไป", kind: "bank" as const, openingSatang: 1000000n,
      identity: { aliases: ["คุณ มีนา"], bankCode: "" as const, accountSuffix: "" },
    }];
    const missingHint = classifySlip(slip(goodParty("คุณ มีนา", "", ""), goodParty("ร้านข้าว", "scb", "9876")), accounts, defaults);
    const conflictingHint = classifySlip(slip(goodParty("คุณ มีนา", "scb", "8888"), goodParty("ร้านข้าว", "scb", "9876")), accounts, defaults);
    expect(missingHint.status).toBe("review");
    expect(conflictingHint.status).toBe("review");
  });

  it("requires category defaults and valid positive amount and sufficient balance", () => {
    const doc = slip(goodParty("คุณ มีนา"), goodParty("ร้านข้าว", "scb", "9876"));
    expect(classifySlip(doc, [account("bank-1", "คุณ มีนา")], { incomeCategory: "", expenseCategory: "" }).reasons).toContain("default_category_needs_review");
    doc.document.amount_satang = "0";
    expect(classifySlip(doc, [account("bank-1", "คุณ มีนา")], defaults).reasons).toContain("amount_needs_review");
    doc.document.amount_satang = "24500";
    expect(classifySlip(doc, [account("bank-1", "คุณ มีนา")], defaults, () => 100n).reasons).toContain("balance_needs_review");
  });

  it("requires complete parties and rejects a transfer back to the same account", () => {
    const incomplete = goodParty("คุณ มีนา");
    incomplete.complete = false;
    expect(classifySlip(slip(incomplete, goodParty("ร้านข้าว", "scb", "9876")), [account("bank-1", "คุณ มีนา")], defaults).status).toBe("review");
    expect(classifySlip(slip(goodParty("คุณ มีนา"), goodParty("คุณ มีนา")), [account("bank-1", "คุณ มีนา")], defaults).reasons).toContain("same_account");
  });

  it("normalizes aliases without fuzzy matching", () => {
    expect(classifySlip(slip(goodParty("  คุณ   มีนา "), goodParty("ร้านข้าว", "scb", "9876")), [account("bank-1", "คุณ มีนา")], defaults).status).toBe("auto");
    expect(classifySlip(slip(goodParty("คุณ มีนาจันทร์"), goodParty("ร้านข้าว", "scb", "9876")), [account("bank-1", "คุณ มีนา")], defaults).status).toBe("review");
  });
});


describe("recurring recipient rules", () => {
  const own = [account("bank-1", "คุณ มีนา")];
  const rule: RecipientRule = { id: "car", label: "ค่ารถ", aliases: ["ร้านข้าว", "บริษัท รถ"], bankCode: "scb" as const, accountSuffix: "9876", category: "เดินทาง" };
  const resolve = (doc: SlipDocument, rules = [rule]) => classifySlip(doc, own, defaults, () => 50000n, rules);
  it("uses the unique recipient label and category, including aliases, and falls back for unmatched names", () => {
    expect(resolve(slip(goodParty("คุณ มีนา"), goodParty("บริษัท รถ", "scb", "9876")))).toMatchObject({ status: "auto", category: "เดินทาง", merchant: "ค่ารถ" });
    expect(resolve(slip(goodParty("คุณ มีนา"), goodParty("อื่น", "scb", "9876")))).toMatchObject({ status: "auto", category: "อาหาร", merchant: "อื่น" });
    const other = { ...rule, id: "electric", label: "ค่าไฟ", aliases: ["การไฟฟ้า"], category: "บ้าน" };
    expect(resolve(slip(goodParty("คุณ มีนา"), goodParty("การไฟฟ้า", "scb", "9876")), [rule, other])).toMatchObject({ status: "auto", category: "บ้าน", merchant: "ค่าไฟ" });
  });
  it("requires review for missing or conflicting hints, ambiguous rules, and invalid rules", () => {
    const sender = goodParty("คุณ มีนา");
    for (const doc of [slip(sender, goodParty("ร้านข้าว", "", "")), slip(sender, goodParty("ร้านข้าว", "bbl", "9876"))]) expect(resolve(doc).reasons).toContain("recipient_rule_needs_review");
    const doc = slip(sender, goodParty("ร้านข้าว", "scb", "9876"));
    expect(resolve(doc, [rule, { ...rule, id: "other", label: "ค่าไฟ" }]).reasons).toContain("recipient_rule_needs_review");
    expect(resolve(doc, [rule, { ...rule, id: "other", bankCode: "bbl", label: "ค่าไฟ" }])).toMatchObject({ status: "auto", merchant: "ค่ารถ" });
    expect(resolve(slip(sender, goodParty("ร้านข้าว", "scb", "")), [rule, { ...rule, id: "other", bankCode: "bbl" }]).reasons).toContain("recipient_rule_needs_review");
    expect(resolve(doc, [{ ...rule, category: "invalid" }]).reasons).toContain("recipient_rule_needs_review");
  });
  it("does not override transfer, income, or confidence checks", () => {
    const ownRecipient = { ...rule, aliases: ["คุณ มีนา"] };
    expect(resolve(slip(goodParty("ร้านข้าว", "scb", "9876"), goodParty("คุณ มีนา")), [ownRecipient])).toMatchObject({ direction: "income", category: "เงินเดือน" });
    const accounts = [...own, { ...account("bank-2", "มีนา"), identity: { aliases: ["มีนา"], bankCode: "scb" as const, accountSuffix: "9876" } }];
    expect(classifySlip(slip(goodParty("คุณ มีนา"), goodParty("มีนา", "scb", "9876")), accounts, defaults, () => 50000n, [{ ...rule, aliases: ["มีนา"] }]).direction).toBe("transfer");
    expect(resolve(slip(goodParty("คุณ มีนา"), { ...goodParty("ร้านข้าว", "scb", "9876"), confidence: "low" })).status).toBe("review");
  });
});
