import { describe, expect, it } from "vitest";
import { findCategoryRule, normalizeCounterparty, validateTransactionDrafts, type TransactionDraft } from "./transaction-drafts";
import type { Account, Category, CategoryRule } from "./types";

const accounts: Account[] = [
  { id: "cash", name: "เงินสด", kind: "cash", balance: "100.00" },
  { id: "bank", name: "เงินฝาก", kind: "bank", balance: "20.00" },
  { id: "stocks", name: "หุ้น", kind: "stocks", balance: "20.00" },
  { id: "debt", name: "หนี้", kind: "debt", balance: "40.00" },
];
const categories: Category[] = [{ id: "food", name: "อาหาร", kind: "expense" }];

function draft(overrides: Partial<TransactionDraft> = {}): TransactionDraft {
  return {
    key: "draft-1",
    occurred_at: "2026-10-25T09:00",
    amount: "10.00",
    direction: "expense",
    category_id: "food",
    counterparty_name: "ร้านอาหาร",
    note: "",
    account_id: "cash",
    to_account_id: "",
    source: "manual",
    remember_category: false,
    ...overrides,
  };
}

describe("transaction draft validation", () => {
  it("ตรวจยอดคงเหลือแบบต่อเนื่องตลอด batch ก่อนส่ง atomic save", () => {
    const result = validateTransactionDrafts([
      draft({ key: "first", amount: "80.00" }),
      draft({ key: "second", amount: "30.00" }),
    ], accounts, categories);
    expect(result.transactions).toBeNull();
    expect(result.errors.second).toContain("ยอดเงินในบัญชีต้นทางไม่พอ");
  });

  it("รักษายอดรวมเมื่อโอนระหว่างบัญชีสินทรัพย์", () => {
    const result = validateTransactionDrafts([
      draft({ direction: "transfer", amount: "15.00", category_id: "", counterparty_name: "", note: "ย้ายเงิน", account_id: "cash", to_account_id: "bank" }),
    ], accounts, categories);
    expect(result.errors).toEqual({});
    expect(result.transactions?.[0]).toMatchObject({ direction: "transfer", account_id: "cash", to_account_id: "bank", category_id: null });
  });

  it("ปฏิเสธการโอนเข้าหนี้และการจำหมวดหมู่ให้รายการโอน", () => {
    const result = validateTransactionDrafts([
      draft({ direction: "transfer", category_id: "", counterparty_name: "", note: "โอน", to_account_id: "debt", remember_category: true }),
    ], accounts, categories);
    expect(result.transactions).toBeNull();
    expect(result.errors["draft-1"]).toContain("การโอนต้องใช้บัญชีเงินสดหรือเงินฝากธนาคาร");
    expect(result.errors["draft-1"]).toContain("การโอนไม่ใช้ความจำหมวดหมู่");
  });

  it("ยอมรับการโอนที่ไม่มีบันทึก และปฏิเสธบัญชีลงทุนทั้งต้นทางหรือปลายทาง", () => {
    const valid = validateTransactionDrafts([draft({ direction: "transfer", category_id: "", counterparty_name: "", note: "", account_id: "cash", to_account_id: "bank" })], accounts, categories);
    expect(valid.transactions).not.toBeNull();
    for (const [account_id, to_account_id] of [["stocks", "bank"], ["cash", "stocks"]]) {
      const invalid = validateTransactionDrafts([draft({ direction: "transfer", category_id: "", counterparty_name: "", account_id, to_account_id })], accounts, categories);
      expect(invalid.errors["draft-1"]).toContain("การโอนต้องใช้บัญชีเงินสดหรือเงินฝากธนาคาร");
    }
  });

  it("ตรวจเพดานยอดสินทรัพย์ในแต่ละขั้นและไม่จำลองยอดของรายการที่ไม่ผ่าน", () => {
    const capAccounts: Account[] = [
      { id: "large", name: "บัญชีหลัก", kind: "bank", balance: "90071992547409.91" },
      { id: "small", name: "บัญชีรอง", kind: "cash", balance: "0.00" },
    ];
    const result = validateTransactionDrafts([
      draft({ key: "overflow", direction: "income", amount: "0.01", account_id: "small", category_id: "", counterparty_name: "ดอกเบี้ย" }),
      draft({ key: "after", direction: "expense", amount: "0.01", account_id: "large", category_id: "food" }),
    ], capAccounts, categories);
    expect(result.transactions).toBeNull();
    expect(result.errors.overflow).toContain("ยอดรวมสินทรัพย์หรือหนี้สินสูงเกินกว่าที่ระบบรองรับ");
    expect(result.errors.after).toBeUndefined();
  });

  it("หยุดเมื่อ API ส่งยอดบัญชีผิดรูปแบบแทนการแทนยอดด้วยศูนย์", () => {
    const result = validateTransactionDrafts([draft()], [{ ...accounts[0], balance: "ไม่ทราบ" }], categories);
    expect(result.transactions).toBeNull();
    expect(result.errors.batch).toContain("ยอดบัญชีไม่ถูกต้อง โหลดข้อมูลบัญชีใหม่ก่อนบันทึก");
  });

  it("จับคู่ความจำหลัง normalize NFC, ช่องว่าง และตัวพิมพ์", () => {
    const rules: CategoryRule[] = [{ id: "rule", counterparty_name: "Cafe  Noon", direction: "expense", category_id: "food" }];
    expect(normalizeCounterparty("  Cafe\u00a0Noon ")).toBe("cafe noon");
    expect(findCategoryRule(rules, "cafe   noon", "expense")?.category_id).toBe("food");
    expect(findCategoryRule(rules, "cafe noon", "income")).toBeUndefined();
  });
});
