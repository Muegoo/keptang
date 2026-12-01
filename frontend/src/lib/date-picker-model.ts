export function parsePickerValue(value: string, mode: "date" | "month"): Date | null {
  const match = (mode === "date" ? /^(\d{4})-(\d{2})-(\d{2})$/ : /^(\d{4})-(\d{2})$/).exec(value);
  if (!match) return null;
  const year = Number(match[1]), month = Number(match[2]), day = Number(match[3] ?? 1);
  if (year < 1 || month < 1 || month > 12 || day < 1) return null;
  const result = new Date(0); result.setHours(12, 0, 0, 0); result.setFullYear(year, month - 1, day);
  return result.getFullYear() === year && result.getMonth() === month - 1 && result.getDate() === day ? result : null;
}
export function pickerKey(date: Date, mode: "date" | "month"): string {
  const month = `${String(date.getFullYear()).padStart(4, "0")}-${String(date.getMonth() + 1).padStart(2, "0")}`;
  return mode === "month" ? month : `${month}-${String(date.getDate()).padStart(2, "0")}`;
}
export function shiftPickerMonth(date: Date, offset: number): Date {
  if (!Number.isFinite(date.getTime()) || !Number.isInteger(offset)) return new Date(NaN);
  const monthIndex = date.getFullYear() * 12 + date.getMonth() + offset;
  if (monthIndex < 12 || monthIndex > 9999 * 12 + 11) return new Date(date);
  const result = new Date(date); result.setDate(1); result.setMonth(result.getMonth() + offset); return result;
}
export function monthGrid(date: Date): Date[] {
  const first = new Date(date); first.setDate(1); first.setDate(1 - first.getDay());
  return Array.from({length: 42}, (_, i) => { const day = new Date(first); day.setDate(first.getDate() + i); return day; });
}
