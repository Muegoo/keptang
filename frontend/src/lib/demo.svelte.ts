import { validateTransactionCorrection, type TransactionPatch, dayKey, monthKey, type DemoAccount, type DemoTransaction, type MonthTotals, type Pocket, type RecipientRule } from "./model";

const cashId = "account-cash";
const bankId = "account-bank";

function seedTransactions(now: Date): DemoTransaction[] {
  const rows: DemoTransaction[] = [];
  const months = [-3, -2, -1, 0];
  const expenses = [
    ["อาหาร", "ครัวบ้าน", 24500], ["เดินทาง", "รถไฟฟ้า", 6800], ["บ้าน", "ตลาดสด", 21500],
    ["อาหาร", "ข้าวแกง", 12500], ["สุขภาพ", "ร้านขายยา", 8300], ["อาหาร", "กาแฟย่านบ้าน", 9500],
    ["เดินทาง", "รถรับจ้าง", 14200], ["บ้าน", "ร้านสะดวกซื้อ", 17600], ["ความสุข", "หนังสือ", 38900],
  ] as const;

  for (const offset of months) {
    const base = new Date(now.getFullYear(), now.getMonth() + offset, 1, 12);
    const month = base.getMonth();
    const year = base.getFullYear();
    const dayLimit = offset === 0 ? now.getDate() : new Date(year, month + 1, 0).getDate();
    const plannedDays = [2, 5, 8, 10, 12, 17, 21, 24, 27].filter((day) => day <= dayLimit);
    if (offset === 0) {
      plannedDays.push(Math.max(1, now.getDate() - 1), now.getDate());
    }
    const uniqueDays = [...new Set(plannedDays)].sort((a, b) => a - b);

    uniqueDays.forEach((day, index) => {
      const [category, merchant, amount] = expenses[(index + Math.abs(offset)) % expenses.length];
      const satang = BigInt(amount + ((index * 173 + Math.abs(offset) * 293) % 18000));
      rows.push({ id: `${year}-${month + 1}-expense-${day}-${index}`, date: dayKey(new Date(year, month, day, 12)), amountSatang: satang, direction: "expense", category, merchant, accountId: index % 3 === 0 ? cashId : bankId });
    });

    for (const [index, day] of [3, 15].entries()) {
      if (day <= dayLimit) rows.push({ id: `${year}-${month + 1}-income-${day}`, date: dayKey(new Date(year, month, day, 12)), amountSatang: BigInt(index === 0 ? 4200000 : 560000), direction: "income", category: index === 0 ? "เงินเดือน" : "งานเสริม", merchant: index === 0 ? "เงินเดือน" : "งานออกแบบ", accountId: bankId });
    }
    for (const [index, day] of [11, 21].entries()) {
      if (day <= dayLimit) rows.push({ id: `${year}-${month + 1}-transfer-${day}`, date: dayKey(new Date(year, month, day, 12)), amountSatang: BigInt(index === 0 ? 350000 : 125000), direction: "transfer", category: "ย้ายเงิน", merchant: "ย้ายเข้าบัญชีเก็บ", accountId: cashId, toAccountId: bankId });
    }
  }

  return rows.sort((a, b) => b.date.localeCompare(a.date) || b.id.localeCompare(a.id));
}

function makeInitialState() {
  const now = new Date();
  const transactions = seedTransactions(now);
  const accounts: DemoAccount[] = [
    { id: cashId, name: "กระเป๋าเงิน", kind: "cash", openingSatang: 2500000n },
    { id: bankId, name: "บัญชีธนาคาร", kind: "bank", openingSatang: 10500000n },
  ];
  const pockets: Pocket[] = [
    { id: "emergency", name: "เงินสำรอง", icon: "shield", savedSatang: 4250000n, targetSatang: 8000000n, color: "blue" },
    { id: "travel", name: "ทริปญี่ปุ่น", icon: "plane", savedSatang: 2680000n, targetSatang: 6000000n, color: "mint" },
    { id: "home", name: "ของใช้ในบ้าน", icon: "home", savedSatang: 1340000n, targetSatang: 2500000n, color: "violet" },
  ];

  return {
    mode: "demo" as "demo" | "live",
    displayName: "",
    today: dayKey(now),
    selectedDate: dayKey(now),
    selectedMonth: monthKey(now),
    comparisonMonth: monthKey(new Date(now.getFullYear(), now.getMonth() - 1, 1, 12)),
    transactions,
    accounts,
    recipientRules: [] as RecipientRule[],
    slipDefaults: { incomeCategory: "", expenseCategory: "" },
    slipEngine: "ocr" as "ocr" | "ai",
    resetRevision: 0,
    pockets,
    monthlyBudgetSatang: 3200000n,
    hideBalances: false,
    showDecimals: true,
    theme: "light" as "light" | "dark",
  };
}

export const demo = $state(makeInitialState());

const resetListeners = new Set<() => void>();

export function onDemoReset(listener: () => void): () => void {
  resetListeners.add(listener);
  return () => resetListeners.delete(listener);
}

export function getBalance(accountId: string): bigint {
  const opening = demo.accounts.find((account) => account.id === accountId)?.openingSatang ?? 0n;
  let balance = opening;
  for (const transaction of demo.transactions) {
    if (transaction.direction === "income" && transaction.accountId === accountId) balance += transaction.amountSatang;
    if (transaction.direction === "expense" && transaction.accountId === accountId) balance -= transaction.amountSatang;
    if (transaction.direction === "transfer") {
      if (transaction.accountId === accountId) balance -= transaction.amountSatang;
      if (transaction.toAccountId === accountId) balance += transaction.amountSatang;
    }
  }
  return balance;
}

export function getTotalBalance(): bigint {
  return demo.accounts.reduce((total, account) => total + getBalance(account.id), 0n);
}

export function getDayTransactions(date: string): DemoTransaction[] {
  return demo.transactions.filter((transaction) => transaction.date === date).sort((a, b) => b.id.localeCompare(a.id));
}

export function getDayExpense(date: string): bigint {
  return getDayTransactions(date).reduce((total, transaction) => transaction.direction === "expense" ? total + transaction.amountSatang : total, 0n);
}

export function getMonthTotals(month: string): MonthTotals {
  return demo.transactions.reduce<MonthTotals>((totals, transaction) => {
    if (!transaction.date.startsWith(month)) return totals;
    totals[transaction.direction] += transaction.amountSatang;
    return totals;
  }, { income: 0n, expense: 0n, transfer: 0n });
}

export function getDayOfWeekExpenses(dates: string[]): bigint[] {
  return dates.map(getDayExpense);
}

export function getRecentTransactions(limit: number): DemoTransaction[] {
  return demo.transactions.slice(0, limit);
}

export function addDemoTransaction(transaction: DemoTransaction): void {
  demo.transactions.unshift(transaction);
}

export function addDemoBankAccount(name: string, openingSatang: bigint): DemoAccount {
  const account: DemoAccount = {
    id: `account-bank-${Date.now()}-${Math.random().toString(36).slice(2, 7)}`,
    name,
    kind: "bank",
    openingSatang,
    identity: { aliases: [], bankCode: "", accountSuffix: "" },
  };
  demo.accounts.push(account);
  return account;
}

export function resetDemo(): void {
  const resetRevision = demo.resetRevision + 1;
  Object.assign(demo, makeInitialState(), { resetRevision });
  for (const listener of resetListeners) listener();
}

export function updateDemoTransaction(id: string, patch: TransactionPatch) {
  const result = validateTransactionCorrection(id, patch, demo.transactions, demo.accounts);
  if (result.ok) {
    const index = demo.transactions.findIndex(transaction => transaction.id === id);
    demo.transactions[index] = result.transaction;
  }
  return result;
}
