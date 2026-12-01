import { describe, it, expect } from "vitest";
import {
  formatBahtForDisplay,
  formatSatangAsBaht,
  isSafeSatang,
  isValidBahtInput,
  isValidNonNegativeBahtInput,
  parseBahtToSatang,
} from "./money";

describe("isValidBahtInput", () => {
  it.each(["0.01", "250", "250.5", "250.50", "1000000.99"])("ยอมรับ %s", (input) => {
    expect(isValidBahtInput(input)).toBe(true);
  });

  it.each(["", "abc", "250.505", "-1", "1,250.50", "250.", "0", "1e5"])("ปฏิเสธ %s", (input) => {
    expect(isValidBahtInput(input)).toBe(false);
  });

  it("จำกัดยอดต่อรายการตาม safe satang ที่ backend รองรับ", () => {
    expect(isValidBahtInput("90071992547409.91")).toBe(true);
    expect(isValidBahtInput("90071992547409.92")).toBe(false);
  });
});

describe("การคำนวณและแสดงเงินแบบ satang", () => {
  it("แปลงจำนวนเงินเป็นจำนวนเต็มสตางค์โดยไม่ใช้ floating point", () => {
    expect(parseBahtToSatang("250.50")).toBe(25_050n);
    expect(parseBahtToSatang("-250.5")).toBe(-25_050n);
    expect(parseBahtToSatang("1.234")).toBeNull();
  });

  it("แสดงยอดใหญ่และยอดติดลบจาก string ได้ตรงตัว", () => {
    expect(formatBahtForDisplay("12345678901234567.89")).toBe("12,345,678,901,234,567.89");
    expect(formatBahtForDisplay("-0.50")).toBe("−0.50");
    expect(formatBahtForDisplay("1234.56", false)).toBe("1,234");
  });

  it("รับยอดศูนย์สำหรับมูลค่าบัญชี แต่ไม่เกินขอบเขต safe satang", () => {
    expect(isValidNonNegativeBahtInput("0")).toBe(true);
    expect(isValidNonNegativeBahtInput("90071992547409.92")).toBe(false);
    expect(isSafeSatang(9_007_199_254_740_991n)).toBe(true);
    expect(isSafeSatang(9_007_199_254_740_992n)).toBe(false);
  });

  it("แปลงผลต่าง satang กลับเป็นบาทโดยไม่คูณยอดด้วย 100", () => {
    expect(formatSatangAsBaht(parseBahtToSatang("200.00")! - parseBahtToSatang("100.50")!)).toBe("99.50");
    expect(formatSatangAsBaht(parseBahtToSatang("50.00")! - parseBahtToSatang("100.50")!)).toBe("-50.50");
    expect(formatSatangAsBaht(0n)).toBe("0.00");
  });
});
