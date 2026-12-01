import { describe, expect, it } from "vitest";
import { validationMessage } from "./form-validation";
const valid = { valueMissing:false, typeMismatch:false, patternMismatch:false, rangeUnderflow:false, rangeOverflow:false, stepMismatch:false, tooLong:false, tooShort:false, badInput:false, customError:false };
describe("validation messages", () => {
  it("explains required fields and the account suffix pattern", () => { expect(validationMessage({...valid,valueMissing:true}, "text")).toBe("กรอกข้อมูลในช่องนี้"); expect(validationMessage({...valid,patternMismatch:true}, "text", "กรอกเลขท้ายบัญชี 4 หลัก")).toBe("กรอกเลขท้ายบัญชี 4 หลัก"); });
  it("explains type and numeric range errors", () => { expect(validationMessage({...valid,typeMismatch:true}, "email")).toBe("กรอกอีเมลให้ถูกต้อง"); expect(validationMessage({...valid,rangeOverflow:true}, "number")).toBe("กรอกค่าไม่เกินค่าสูงสุดที่กำหนด"); });
});
