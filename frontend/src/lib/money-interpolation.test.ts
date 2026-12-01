import { describe, expect, it } from "vitest";
import { interpolateMoney } from "#lib/money-interpolation";

describe("interpolateMoney", () => {
  it("interpolates positive and negative deltas with exact endpoints", () => {
    expect(interpolateMoney(100n, 200n, 0)).toBe(100n);
    expect(interpolateMoney(100n, 200n, 0.5)).toBe(150n);
    expect(interpolateMoney(100n, 200n, 1)).toBe(200n);
    expect(interpolateMoney(100n, -100n, 0.25)).toBe(50n);
  });

  it("preserves bigint precision for large financial values", () => {
    const amount = 900719925474099312345n;
    expect(interpolateMoney(0n, amount, 0.5)).toBe(450359962737049656172n);
  });
});
