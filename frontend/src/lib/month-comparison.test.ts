import { describe, expect, it } from "vitest";
import { change, comparisonData } from "./month-comparison";
import type { DemoTransaction } from "./model";

const tx = (date: string, category: string, amountSatang: bigint, direction: DemoTransaction["direction"] = "expense"): DemoTransaction => ({ id: date + category, date, category, amountSatang, direction, merchant: "", accountId: "" });
describe("monthly comparison", () => {
  it("handles zero bases and negative net correctly", () => {
    expect(change(0n, 0n)).toBe("เท่าเดิม");
    expect(change(1n, 0n)).toBe("ไม่มีฐานเปรียบเทียบ");
    expect(change(-50n, -100n)).toBe("เพิ่มขึ้น 50.00%");
  });
  it("compares the union of expense categories and ignores transfers", () => {
    const result = comparisonData([tx("2024-03-01", "a", 100n), tx("2024-02-01", "b", 200n), tx("2024-03-02", "c", 500n, "transfer")], "2024-03", "2024-02");
    expect(result.categories.map(x => [x.name, x.delta])).toEqual([["b", -200n], ["a", 100n]]);
    expect(result.current.count).toBe(1);
    expect(comparisonData([], "2024-03", "2024-02").categories).toEqual([]);
    expect(comparisonData([tx("2024-03-01", "a", 100n), tx("2024-02-01", "a", 100n)], "2024-03", "2024-02").categories).toEqual([]);
  });
  it("uses calendar days including leap years and rounds satang", () => {
    const data = [tx("2024-03-01", "a", 310n), tx("2024-04-01", "a", 300n), tx("2024-02-01", "a", 290n), tx("2023-02-01", "a", 281n)];
    expect(comparisonData(data, "2024-03", "2024-04").current.average).toBe(10n);
    expect(comparisonData(data, "2024-03", "2024-04").previous.average).toBe(10n);
    expect(comparisonData(data, "2024-02", "2023-02").current.average).toBe(10n);
    expect(comparisonData(data, "2024-02", "2023-02").previous.average).toBe(10n);
  });
});
