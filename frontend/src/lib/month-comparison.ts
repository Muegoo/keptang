import type { DemoTransaction } from "#lib/model";

export function change(current: bigint, previous: bigint): string {
  if (current === previous) return "เท่าเดิม";
  if (previous === 0n) return "ไม่มีฐานเปรียบเทียบ";
  const delta = current - previous;
  const magnitude = delta < 0n ? -delta : delta;
  const base = previous < 0n ? -previous : previous;
  const hundredths = magnitude * 10000n / base;
  return `${delta > 0n ? "เพิ่มขึ้น" : "ลดลง"} ${hundredths / 100n}.${String(hundredths % 100n).padStart(2, "0")}%`;
}

export function comparisonData(transactions: DemoTransaction[], currentMonth: string, previousMonth: string) {
  function monthData(month: string) {
    const expenses = transactions.filter(tx => tx.date.startsWith(`${month}-`) && tx.direction === "expense");
    const total = expenses.reduce((sum, tx) => sum + tx.amountSatang, 0n);
    const [year, number] = month.split("-").map(Number);
    const leap = year % 4 === 0 && (year % 100 !== 0 || year % 400 === 0);
    const days = BigInt([31, leap ? 29 : 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31][number - 1]);
    const categories = new Map<string, bigint>();
    for (const tx of expenses) {
      const name = tx.category.trim() || "ไม่ระบุหมวดหมู่";
      categories.set(name, (categories.get(name) ?? 0n) + tx.amountSatang);
    }
    return { count: expenses.length, average: (total + days / 2n) / days, categories };
  }
  const current = monthData(currentMonth), previous = monthData(previousMonth);
  const categories = [...new Set([...current.categories.keys(), ...previous.categories.keys()])].map(name => {
    const value = current.categories.get(name) ?? 0n, base = previous.categories.get(name) ?? 0n;
    return { name, current: value, previous: base, delta: value - base };
  }).filter(item => item.delta !== 0n).sort((a, b) => {
    const left = a.delta < 0n ? -a.delta : a.delta, right = b.delta < 0n ? -b.delta : b.delta;
    return left > right ? -1 : left < right ? 1 : a.name.localeCompare(b.name);
  }).slice(0, 3);
  return { current, previous, categories };
}
