export type Direction = "income" | "expense" | "transfer";
export type Theme = "light" | "dark";

export type DemoTransaction = {
  id: string;
  date: string;
  amountSatang: bigint;
  direction: Direction;
  category: string;
  merchant: string;
  accountId: string;
  toAccountId?: string;
  source?: "manual" | "document";
  reference?: string;
};

export type BankCode = "bbl" | "kbank" | "scb" | "ktb" | "ttb" | "bay" | "gsb" | "uob" | "kkp";

export type AccountIdentity = {
  aliases: string[];
  bankCode: BankCode | "";
  accountSuffix: string;
};

export type RecipientRule = {
  id: string;
  label: string;
  aliases: string[];
  bankCode: BankCode | "";
  accountSuffix: string;
  category: string;
};

export type DemoAccount = {
  id: string;
  name: string;
  kind: "cash" | "bank";
  openingSatang: bigint;
  identity?: AccountIdentity;
};

export type Pocket = {
  id: string;
  name: string;
  icon: string;
  savedSatang: bigint;
  targetSatang: bigint;
  color: string;
};

export type MonthTotals = { income: bigint; expense: bigint; transfer: bigint };

export function monthKey(date: Date): string {
  return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, "0")}`;
}

export function dayKey(date: Date): string {
  return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, "0")}-${String(date.getDate()).padStart(2, "0")}`;
}

export function canSelectCalendarDate(key: string, today: string): boolean {
  return key <= today;
}

export function calendarMonthDate(month: string, selectedDate: string, today: string): string {
  const [year, monthNumber] = month.split("-").map(Number);
  const day = Math.min(dateFromKey(selectedDate).getDate(), new Date(year, monthNumber, 0).getDate());
  const candidate = month + "-" + String(day).padStart(2, "0");
  return candidate > today ? today : candidate;
}

export function dateFromKey(key: string): Date {
  const [year, month, day] = key.split("-").map(Number);
  return new Date(year, month - 1, day, 12);
}

export function monthLabel(key: string, options: Intl.DateTimeFormatOptions = { month: "long", year: "numeric" }): string {
  const [year, month] = key.split("-").map(Number);
  return new Intl.DateTimeFormat("th-TH", options).format(new Date(year, month - 1, 1, 12));
}

export function formatMoney(satang: bigint, decimals = true): string {
  const negative = satang < 0n;
  const absolute = negative ? -satang : satang;
  const whole = (absolute / 100n).toLocaleString("th-TH");
  const fraction = String(absolute % 100n).padStart(2, "0");
  return `${negative ? "−" : ""}฿${whole}${decimals ? `.${fraction}` : ""}`;
}

export function formatBahtInput(satang: bigint): string {
  const whole = satang / 100n;
  const fraction = String(satang % 100n).padStart(2, "0");
  return `${whole}.${fraction}`;
}

export function formatCompact(satang: bigint): string {
  const baht = satang / 100n;
  if (baht >= 1000000n) return `${(Number(baht) / 1000000).toLocaleString("th-TH", { maximumFractionDigits: 1 })}ล.`;
  if (baht >= 10000n) return `${(Number(baht) / 1000).toLocaleString("th-TH", { maximumFractionDigits: 0 })}พ.`;
  return formatMoney(satang, false);
}

export function parseBaht(value: string): bigint | null {
  const normalized = value.trim();
  if (!/^\d+(?:\.\d{1,2})?$/.test(normalized)) return null;
  const [whole, fraction = ""] = normalized.split(".");
  try {
    const value = BigInt(whole) * 100n + BigInt(fraction.padEnd(2, "0"));
    return value <= 9007199254740991n ? value : null;
  } catch {
    return null;
  }
}

export function percent(part: bigint, total: bigint): number {
  if (total <= 0n) return 0;
  return Number((part * 10000n) / total) / 100;
}

export function mondayIndex(date: Date): number {
  return (date.getDay() + 6) % 7;
}

export function monthGrid(key: string): Date[] {
  const [year, month] = key.split("-").map(Number);
  const first = new Date(year, month - 1, 1, 12);
  const start = new Date(year, month - 1, 1 - mondayIndex(first), 12);
  const daysInMonth = new Date(year, month, 0, 12).getDate();
  const count = Math.ceil((mondayIndex(first) + daysInMonth) / 7) * 7;
  return Array.from({ length: count }, (_, index) => new Date(start.getFullYear(), start.getMonth(), start.getDate() + index, 12));
}

export function weekDays(date: Date): Date[] {
  const start = new Date(date.getFullYear(), date.getMonth(), date.getDate() - mondayIndex(date), 12);
  return Array.from({ length: 7 }, (_, index) => new Date(start.getFullYear(), start.getMonth(), start.getDate() + index, 12));
}

export function addMonths(key: string, offset: number): string {
  const [year, month] = key.split("-").map(Number);
  return monthKey(new Date(year, month - 1 + offset, 1, 12));
}

export const transactionCategories = {
  income: ["เงินเดือน", "งานเสริม", "ของขวัญ"],
  expense: ["อาหาร", "เดินทาง", "บ้าน", "สุขภาพ", "ความสุข"],
  transfer: [],
} as const;

export type TransactionPatch = Pick<DemoTransaction, "direction" | "amountSatang" | "date" | "merchant" | "category" | "accountId" | "toAccountId">;
export type CorrectionResult = { ok: true; transaction: DemoTransaction } | { ok: false; issue: "missing" | "amount" | "date" | "direction" | "merchant" | "category" | "account" | "destination" | "balance"; message: string };

export function validateTransactionCorrection(id: string, patch: TransactionPatch, transactions: DemoTransaction[], accounts: DemoAccount[]): CorrectionResult {
  const original = transactions.find(t => t.id === id);
  if (!original) return { ok: false, issue: "missing", message: "ไม่พบรายการนี้" };
  if (patch.direction !== "income" && patch.direction !== "expense" && patch.direction !== "transfer") return { ok: false, issue: "direction", message: "เลือกประเภทรายการ" };
  if (typeof patch.amountSatang !== "bigint" || patch.amountSatang <= 0n || patch.amountSatang > 9007199254740991n) return { ok: false, issue: "amount", message: "ใส่จำนวนเงินมากกว่า 0 และใช้ทศนิยมได้ไม่เกิน 2 ตำแหน่ง" };
  if (typeof patch.date !== "string" || !/^\d{4}-\d{2}-\d{2}$/.test(patch.date) || dayKey(dateFromKey(patch.date)) !== patch.date) return { ok: false, issue: "date", message: "เลือกวันที่ที่ถูกต้อง" };
  if (!accounts.some(a => a.id === patch.accountId)) return { ok: false, issue: "account", message: "เลือกบัญชีที่มีอยู่ในข้อมูลตัวอย่าง" };
  if (patch.direction === "transfer" && (!patch.toAccountId || patch.toAccountId === patch.accountId || !accounts.some(a => a.id === patch.toAccountId))) return { ok: false, issue: "destination", message: "เลือกบัญชีต้นทางและปลายทางคนละบัญชี" };
  if (patch.direction !== "transfer" && (typeof patch.merchant !== "string" || !patch.merchant.trim())) return { ok: false, issue: "merchant", message: "ใส่ชื่อรายการหรือร้านค้า" };
  if (patch.direction !== "transfer" && !(transactionCategories[patch.direction] as readonly string[]).includes(patch.category)) return { ok: false, issue: "category", message: "เลือกหมวดหมู่ก่อนบันทึกรายการ" };
  const candidate: DemoTransaction = { ...original, direction: patch.direction, amountSatang: patch.amountSatang, date: patch.date, merchant: patch.direction === "transfer" ? (typeof patch.merchant === "string" && patch.merchant.trim() || "ย้ายเงินระหว่างบัญชี") : patch.merchant.trim(), category: patch.direction === "transfer" ? "" : patch.category, accountId: patch.accountId };
  if (patch.direction === "transfer") candidate.toAccountId = patch.toAccountId;
  else delete candidate.toAccountId;
  function balance(account: DemoAccount, rows: DemoTransaction[]) {
    return rows.reduce((sum, row) => sum + (row.accountId === account.id ? (row.direction === "income" ? row.amountSatang : -row.amountSatang) : 0n) + (row.direction === "transfer" && row.toAccountId === account.id ? row.amountSatang : 0n), account.openingSatang);
  }
  const afterRows = transactions.map(t => t.id === id ? candidate : t);
  const affected = new Set([original.accountId, original.toAccountId, candidate.accountId, candidate.toAccountId]);
  for (const account of accounts) if (affected.has(account.id)) {
    const before = balance(account, transactions), after = balance(account, afterRows);
    if (after < 0n && after < before) return { ok: false, issue: "balance", message: `ยอดเงินในบัญชี ${account.name} ไม่เพียงพอสำหรับการแก้ไข` };
  }
  return { ok: true, transaction: candidate };
}
