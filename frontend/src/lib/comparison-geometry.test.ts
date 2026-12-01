import { describe, expect, it } from "vitest";
import { comparisonGeometry } from "./comparison-geometry";

describe("comparison chart geometry", () => {
  it("uses a shared zero baseline for mixed and negative values", () => {
    const mixed = comparisonGeometry([-50n, 100n]);
    expect(mixed.zero).toBeCloseTo(1 / 3, 5);
    expect(mixed.bar(-50n)).toEqual({ start: 0, size: mixed.zero });
    expect(mixed.bar(100n).size).toBeCloseTo(2 / 3, 5);
    const negative = comparisonGeometry([-10n, -20n]);
    expect(negative.zero).toBe(1);
    expect(negative.bar(-10n)).toEqual({ start: 0.5, size: 0.5 });
  });
  it("handles zero and huge integer amounts without overflow", () => {
    expect(comparisonGeometry([0n, 0n]).bar(0n)).toEqual({ start: 0, size: 0 });
    const huge = 10n ** 400n;
    const geometry = comparisonGeometry([huge, huge / 2n]);
    expect(geometry.bar(huge / 2n)).toEqual({ start: 0, size: 0.5 });
  });
});
