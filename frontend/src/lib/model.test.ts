import { beforeEach, describe, expect, it } from "vitest";
import { addDemoTransaction, demo, getBalance, getDayExpense, getMonthTotals, updateDemoTransaction, getTotalBalance, resetDemo } from "#lib/demo.svelte";
import { addMonths, calendarMonthDate, canSelectCalendarDate, dayKey, formatBahtInput, formatMoney, monthGrid, parseBaht, percent } from "#lib/model";

describe("financial demo calculations", () => {
  beforeEach(() => resetDemo());

  it("uses satang values as-is when formatting and aggregating daily expenses", () => {
    expect(formatMoney(24500n)).toBe("฿245.00");
    const todayExpenses = demo.transactions.filter((tx) => tx.date === demo.today && tx.direction === "expense");
    const expected = todayExpenses.reduce((sum, tx) => sum + tx.amountSatang, 0n);
    expect(getMonthTotals(demo.selectedMonth).expense).toBeGreaterThanOrEqual(expected);
    expect(expected).toBeGreaterThan(0n);
  });

  it("counts seeded transactions once from true opening balances", () => {
    const seeded = demo.transactions.reduce((sum, tx) => {
      if (tx.direction === "income") return sum + tx.amountSatang;
      if (tx.direction === "expense") return sum - tx.amountSatang;
      return sum;
    }, 0n);
    expect(getTotalBalance()).toBe(13000000n + seeded);
  });

  it("keeps transfers out of combined balance and net income", () => {
    const before = getTotalBalance();
    const beforeTotals = getMonthTotals(demo.selectedMonth);
    addDemoTransaction({ id: "test-transfer", date: demo.today, amountSatang: 50000n, direction: "transfer", category: "ย้ายเงิน", merchant: "โอน", accountId: "account-cash", toAccountId: "account-bank" });
    expect(getTotalBalance()).toBe(before);
    expect(getMonthTotals(demo.selectedMonth).income - getMonthTotals(demo.selectedMonth).expense).toBe(beforeTotals.income - beforeTotals.expense);
    expect(getBalance("account-cash") + getBalance("account-bank")).toBe(before);
  });

  it("applies income and expense once to the selected account", () => {
    const before = getTotalBalance();
    addDemoTransaction({ id: "test-income", date: demo.today, amountSatang: 12345n, direction: "income", category: "งานเสริม", merchant: "งาน", accountId: "account-bank" });
    expect(getTotalBalance()).toBe(before + 12345n);
    addDemoTransaction({ id: "test-expense", date: demo.today, amountSatang: 2345n, direction: "expense", category: "อาหาร", merchant: "ร้าน", accountId: "account-cash" });
    expect(getTotalBalance()).toBe(before + 10000n);
  });

  it("recalculates day, month and balances after a correction", () => {
    const row = { id: "correction", date: "2026-01-02", amountSatang: 1000n, direction: "expense" as const, category: "อาหาร", merchant: "ร้าน", accountId: "account-cash", source: "manual" as const };
    addDemoTransaction(row);
    const before = getBalance(row.accountId);
    const january = getMonthTotals("2026-01").expense;
    const february = getMonthTotals("2026-02").expense;
    const day = getDayExpense(row.date);
    const nextDay = getDayExpense("2026-02-03");
    const result = updateDemoTransaction(row.id, { ...row, date: "2026-02-03", amountSatang: 1500n });
    expect(result.ok).toBe(true);
    expect(getBalance(row.accountId)).toBe(before - 500n);
    expect(getDayExpense(row.date)).toBe(day - 1000n);
    expect(getDayExpense("2026-02-03")).toBe(nextDay + 1500n);
    expect(getMonthTotals("2026-01").expense).toBe(january - 1000n);
    expect(getMonthTotals("2026-02").expense).toBe(february + 1500n);
  });

  it("rejects invalid precision and values above the safe satang bound", () => {
    expect(parseBaht("1.234")).toBeNull();
    expect(parseBaht("1,000")).toBeNull();
    expect(parseBaht("90071992547409.92")).toBeNull();
    expect(parseBaht("0.05")).toBe(5n);
    expect(parseBaht("245.00")).toBe(24500n);
  });

  it("round-trips pocket values without dropping satang", () => {
    expect(formatBahtInput(4250012n)).toBe("42500.12");
    expect(parseBaht(formatBahtInput(4250012n))).toBe(4250012n);
  });

  it("keeps percentages and calendar month boundaries defined", () => {
    expect(percent(1n, 0n)).toBe(0);
    expect(addMonths("2026-12", 1)).toBe("2027-01");
    expect(monthGrid("2024-02").filter((date) => date.getMonth() === 1).map((date) => date.getDate())).toEqual(Array.from({ length: 29 }, (_, index) => index + 1));
    expect(monthGrid("2021-02")).toHaveLength(28);
    expect(monthGrid("2026-10")).toHaveLength(35);
    expect(monthGrid("2026-08")).toHaveLength(42);
    expect(dayKey(new Date(2027, 0, 1, 12))).toBe("2027-01-01");
  });
});

describe("calendar date constraints", () => {
  it("allows today and earlier dates across month and year boundaries", () => {
    expect(canSelectCalendarDate("2024-02-29", "2024-02-29")).toBe(true);
    expect(canSelectCalendarDate("2024-02-28", "2024-02-29")).toBe(true);
    expect(canSelectCalendarDate("2024-03-01", "2024-02-29")).toBe(false);
    expect(canSelectCalendarDate("2025-01-01", "2024-12-31")).toBe(false);
  });

  it("clamps month changes to the month end and today", () => {
    expect(calendarMonthDate("2024-02", "2024-01-31", "2024-03-01")).toBe("2024-02-29");
    expect(calendarMonthDate("2024-11", "2024-10-27", "2024-11-06")).toBe("2024-11-06");
    expect(calendarMonthDate("2024-11", "2024-10-05", "2024-11-06")).toBe("2024-11-05");
  });
});
