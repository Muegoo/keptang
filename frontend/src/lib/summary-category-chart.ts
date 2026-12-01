import { transactionCategories, type DemoTransaction } from "#lib/model";
const knownCategories: readonly string[] = [...transactionCategories.income, ...transactionCategories.expense];
export function categoryColorIndex(category: string): number {
  const known = knownCategories.indexOf(category);
  if (known >= 0) return known + 1;
  let hash = 0; for (const character of category) hash = (Math.imul(hash, 31) + character.codePointAt(0)!) >>> 0;
  return hash % 8 + 1;
}
export type ChartDirection = "income" | "expense";
export type CategorySlice = { category: string; amount: bigint; percent: number; start: number };
export function categoryComposition(transactions: Pick<DemoTransaction, "date" | "direction" | "category" | "amountSatang">[], month: string, direction: ChartDirection): { total: bigint; slices: CategorySlice[] } {
  const categories = new Map<string, bigint>();
  for (const transaction of transactions) {
    if (!transaction.date.startsWith(`${month}-`) || transaction.direction !== direction || transaction.amountSatang <= 0n) continue;
    const category = transaction.category.trim() || "ไม่ระบุหมวดหมู่";
    categories.set(category, (categories.get(category) ?? 0n) + transaction.amountSatang);
  }
  const entries = [...categories].sort((a,b) => a[1] > b[1] ? -1 : a[1] < b[1] ? 1 : a[0].localeCompare(b[0]));
  const total = entries.reduce((sum, [, amount]) => sum + amount, 0n);
  if (!total) return { total, slices: [] };
  const shares = entries.map(([, amount], index) => ({index, units: Number(amount * 10000n / total), remainder: amount * 10000n % total}));
  let remaining = 10000 - shares.reduce((sum, item) => sum + item.units, 0);
  const ranked = [...shares].sort((a,b) => a.remainder > b.remainder ? -1 : a.remainder < b.remainder ? 1 : a.index - b.index);
  for (let i = 0; i < remaining; i++) ranked[i].units++;
  let start = 0;
  const slices = entries.map(([category, amount], index) => { const percent = shares[index].units / 100; const slice = {category, amount, percent, start}; start += percent; return slice; });
  return { total, slices };
}
export function selectedCategory(slices: CategorySlice[], selected: string | null): string | null { return slices.some(slice => slice.category === selected) ? selected : slices[0]?.category ?? null; }
