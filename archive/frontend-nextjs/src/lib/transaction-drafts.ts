import { isSafeSatang, isValidBahtInput, isValidNonNegativeBahtInput, parseBahtToSatang } from "@/lib/money";
import type { Account, Category, CategoryRule, Direction, TransactionInput } from "@/lib/types";

export type TransactionDraft = {
  key: string;
  occurred_at: string;
  amount: string;
  direction: Direction;
  category_id: string;
  counterparty_name: string;
  note: string;
  account_id: string;
  to_account_id: string;
  source: "manual" | "document";
  remember_category: boolean;
};

export type DraftValidation = {
  errors: Record<string, string[]>;
  transactions: TransactionInput[] | null;
};

export function normalizeCounterparty(value: string): string {
  return value.normalize("NFC").trim().replace(/\s+/gu, " ").toLocaleLowerCase("th");
}

export function findCategoryRule(
  rules: CategoryRule[],
  counterpartyName: string,
  direction: "income" | "expense",
): CategoryRule | undefined {
  const normalized = normalizeCounterparty(counterpartyName);
  if (!normalized) return undefined;
  return rules.find(
    (rule) => rule.direction === direction && normalizeCounterparty(rule.counterparty_name) === normalized,
  );
}

export function validateTransactionDrafts(
  drafts: TransactionDraft[],
  accounts: Account[],
  categories: Category[],
): DraftValidation {
  const errors: Record<string, string[]> = {};
  const byId = new Map(accounts.map((account) => [account.id, account]));
  const available = new Map<string, bigint>();
  for (const account of accounts) {
    const balance = parseBahtToSatang(account.balance);
    if (!isValidNonNegativeBahtInput(account.balance) || balance === null || !isSafeSatang(balance)) {
      return { errors: { batch: ["ยอดบัญชีไม่ถูกต้อง โหลดข้อมูลบัญชีใหม่ก่อนบันทึก"] }, transactions: null };
    }
    available.set(account.id, balance);
  }
  const transactions: TransactionInput[] = [];

  if (drafts.length === 0) return { errors: {}, transactions: null };
  if (drafts.length > 30) {
    return { errors: { [drafts[30]?.key ?? "batch"]: ["บันทึกได้ไม่เกิน 30 รายการต่อชุด"] }, transactions: null };
  }

  for (const draft of drafts) {
    const rowErrors: string[] = [];
    const amount = parseBahtToSatang(draft.amount);
    const when = new Date(draft.occurred_at);
    if (!isValidBahtInput(draft.amount) || amount === null) rowErrors.push("จำนวนเงินต้องมากกว่า 0 และมีทศนิยมไม่เกิน 2 ตำแหน่ง");
    if (!draft.occurred_at || !Number.isFinite(when.getTime())) rowErrors.push("กรุณาเลือกวันที่และเวลา");
    if (!draft.account_id || !byId.has(draft.account_id)) rowErrors.push("กรุณาเลือกบัญชี");
    if (draft.direction === "transfer") {
      if (!draft.to_account_id || !byId.has(draft.to_account_id)) rowErrors.push("กรุณาเลือกบัญชีปลายทาง");
      else if (draft.account_id === draft.to_account_id) rowErrors.push("บัญชีต้นทางและปลายทางต้องต่างกัน");
      const sourceKind = byId.get(draft.account_id)?.kind;
      const destinationKind = byId.get(draft.to_account_id)?.kind;
      if ((sourceKind !== "cash" && sourceKind !== "bank") || (destinationKind !== "cash" && destinationKind !== "bank")) {
        rowErrors.push("การโอนต้องใช้บัญชีเงินสดหรือเงินฝากธนาคาร");
      }
      if (draft.category_id) rowErrors.push("การโอนไม่ใช้หมวดหมู่");
      if (draft.remember_category) rowErrors.push("การโอนไม่ใช้ความจำหมวดหมู่");
    } else {
      if (!draft.counterparty_name.trim()) rowErrors.push("กรุณากรอกชื่อคู่ค้า");
      const account = byId.get(draft.account_id);
      if (account && account.kind !== "cash" && account.kind !== "bank") {
        rowErrors.push("รายรับและรายจ่ายต้องใช้บัญชีเงินสดหรือเงินฝากธนาคาร");
      }
      if (draft.to_account_id) rowErrors.push("รายรับและรายจ่ายไม่ต้องเลือกบัญชีปลายทาง");
      if (draft.category_id) {
        const category = categories.find((item) => item.id === draft.category_id);
        if (!category || category.kind !== draft.direction) rowErrors.push("หมวดหมู่ไม่ตรงกับประเภทรายการ");
      }
      if (draft.remember_category && (!draft.counterparty_name.trim() || !draft.category_id)) {
        rowErrors.push("เลือกหมวดหมู่และกรอกชื่อคู่ค้าก่อนบันทึกความจำ");
      }
    }

    if (amount !== null && rowErrors.length === 0) {
      const candidate = new Map(available);
      const sourceBalance = available.get(draft.account_id);
      const destinationBalance = draft.direction === "transfer" ? available.get(draft.to_account_id) : undefined;
      if (sourceBalance === undefined) rowErrors.push("ไม่พบบัญชีต้นทาง");
      else if ((draft.direction === "expense" || draft.direction === "transfer") && sourceBalance < amount) {
        rowErrors.push("ยอดเงินในบัญชีต้นทางไม่พอ");
      } else {
        const nextSource = draft.direction === "income" ? sourceBalance + amount : sourceBalance - amount;
        if (!isSafeSatang(nextSource)) rowErrors.push("ยอดเงินในบัญชีสูงเกินกว่าที่ระบบรองรับ");
        else candidate.set(draft.account_id, nextSource);
        if (draft.direction === "transfer" && destinationBalance !== undefined) {
          const nextDestination = destinationBalance + amount;
          if (!isSafeSatang(nextDestination)) rowErrors.push("ยอดเงินในบัญชีปลายทางสูงเกินกว่าที่ระบบรองรับ");
          else candidate.set(draft.to_account_id, nextDestination);
        }
      }

      if (rowErrors.length === 0) {
        const totalAssets = [...candidate.entries()].filter(([id]) => byId.get(id)?.kind !== "debt").reduce((total, [, balance]) => total + balance, 0n);
        const totalDebts = [...candidate.entries()].filter(([id]) => byId.get(id)?.kind === "debt").reduce((total, [, balance]) => total + balance, 0n);
        if (!isSafeSatang(totalAssets) || !isSafeSatang(totalDebts)) rowErrors.push("ยอดรวมสินทรัพย์หรือหนี้สินสูงเกินกว่าที่ระบบรองรับ");
        else for (const [id, balance] of candidate) available.set(id, balance);
      }
    }

    if (rowErrors.length) {
      errors[draft.key] = rowErrors;
      continue;
    }

    transactions.push({
      occurred_at: when.toISOString(),
      amount: draft.amount,
      direction: draft.direction,
      category_id: draft.category_id || null,
      counterparty_name: draft.direction === "transfer" ? "" : draft.counterparty_name.trim().normalize("NFC"),
      note: draft.note,
      account_id: draft.account_id,
      to_account_id: draft.direction === "transfer" ? draft.to_account_id : null,
      source: draft.source,
      remember_category: draft.direction !== "transfer" && draft.remember_category,
    });
  }

  return { errors, transactions: Object.keys(errors).length ? null : transactions };
}
