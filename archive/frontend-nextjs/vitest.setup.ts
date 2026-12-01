import "@testing-library/jest-dom/vitest";
import { afterEach } from "vitest";
import { cleanup } from "@testing-library/react";

// RTL ไม่ cleanup DOM ให้อัตโนมัติกับ Vitest (ต่างจาก Jest ที่ผูก afterEach ให้เอง)
// ถ้าไม่เรียกเอง DOM จากเทสต์ก่อนหน้าจะค้างข้ามไปเทสต์ถัดไปในไฟล์เดียวกัน
afterEach(() => {
  cleanup();
});
