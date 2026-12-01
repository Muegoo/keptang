import { describe, expect, it } from "vitest";
import { parsePickerValue, pickerKey, shiftPickerMonth, monthGrid } from "./date-picker-model";
describe("picker dates", () => {
  it("validates leap days and empty or invalid values", () => { expect(parsePickerValue("2024-02-29", "date")).not.toBeNull(); expect(parsePickerValue("2023-02-29", "date")).toBeNull(); expect(parsePickerValue("", "month")).toBeNull(); expect(parsePickerValue("2024-13", "month")).toBeNull(); });
  it("crosses year boundaries and includes adjacent month days", () => { const date = parsePickerValue("2024-12", "month")!; expect(pickerKey(shiftPickerMonth(date, 1), "month")).toBe("2025-01"); const grid = monthGrid(parsePickerValue("2024-02", "month")!); expect(grid.map(d => pickerKey(d, "date"))).toContain("2024-02-29"); expect(pickerKey(grid[0], "date")).toBe("2024-01-28"); });
  it("keeps navigation within supported years and rejects invalid dates", () => { expect(pickerKey(shiftPickerMonth(parsePickerValue("0001-01", "month")!, -1), "month")).toBe("0001-01"); expect(pickerKey(shiftPickerMonth(parsePickerValue("9999-12", "month")!, 1), "month")).toBe("9999-12"); expect(Number.isNaN(shiftPickerMonth(new Date(NaN), 1).getTime())).toBe(true); });
});
