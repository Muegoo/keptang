import { describe, expect, it } from "vitest";
import { categoryComposition, categoryColorIndex, selectedCategory } from "./summary-category-chart";
const rows = [
 {date:"2026-09-01",direction:"income" as const,category:"เงินเดือน",amountSatang:100n},
 {date:"2026-09-02",direction:"income" as const,category:"งานเสริม",amountSatang:100n},
 {date:"2026-09-03",direction:"income" as const,category:"ของขวัญ",amountSatang:100n},
 {date:"2026-09-04",direction:"income" as const,category:"อื่น",amountSatang:100n},
 {date:"2026-09-05",direction:"expense" as const,category:"อาหาร",amountSatang:70n},
 {date:"2026-09-06",direction:"transfer" as const,category:"โอน",amountSatang:900n},
 {date:"2026-10-01",direction:"expense" as const,category:"บ้าน",amountSatang:10n},
];
describe("category composition", () => {
 it("groups only the selected month and direction and excludes transfers", () => { const income = categoryComposition(rows,"2026-09","income"); expect(income.total).toBe(400n); expect(income.slices).toHaveLength(4); expect(categoryComposition(rows,"2026-09","expense").slices.map(s => s.category)).toEqual(["อาหาร"]); });
 it("allocates exactly 100 percent despite rounding and huge amounts", () => { const items = [1n,1n,1n].map((amountSatang,i) => ({date:"2026-09-01",direction:"income" as const,category:String(i),amountSatang:amountSatang * 10n ** 30n})); const result = categoryComposition(items,"2026-09","income"); expect(result.slices.reduce((sum,s) => sum + Math.round(s.percent * 100),0)).toBe(10000); });
 it("assigns stable distinct colors to known categories", () => { expect(new Set(["เงินเดือน","งานเสริม","ของขวัญ","อาหาร","เดินทาง","บ้าน","สุขภาพ","ความสุข"].map(categoryColorIndex)).size).toBe(8); expect(categoryColorIndex("อื่น" )).toBe(categoryColorIndex("อื่น")); });
 it("handles empty months and retains available selection", () => { const empty = categoryComposition(rows,"2025-01","expense"); expect(empty.slices).toEqual([]); expect(selectedCategory(empty.slices,"อาหาร")).toBeNull(); const october = categoryComposition(rows,"2026-10","expense"); expect(selectedCategory(october.slices,"อาหาร")).toBe("บ้าน"); expect(selectedCategory(october.slices,"บ้าน")).toBe("บ้าน"); });
});
