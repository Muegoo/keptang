import { describe, it, expect } from "vitest";
import { isValidBahtInput } from "./money";

describe("isValidBahtInput", () => {
  it.each(["0.01", "250", "250.5", "250.50", "1000000.99"])("ยอมรับ %s", (input) => {
    expect(isValidBahtInput(input)).toBe(true);
  });

  it.each(["", "abc", "250.505", "-1", "1,250.50", "250.", "0", "1e5"])("ปฏิเสธ %s", (input) => {
    expect(isValidBahtInput(input)).toBe(false);
  });
});
