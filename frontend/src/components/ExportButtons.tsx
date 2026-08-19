"use client";

import { useState } from "react";
import { downloadExport, ApiError } from "@/lib/api";

export function ExportButtons({
  token,
  from,
  to,
}: {
  token: string;
  from?: string;
  to?: string;
}) {
  const [error, setError] = useState<string | null>(null);

  async function handle(format: "csv" | "xlsx") {
    try {
      const { blob, filename } = await downloadExport(token, format, { from, to });
      // ดาวน์โหลด blob จาก fetch ผ่าน <a> ชั่วคราว — ใช้ <a href="/api/export?..."> ตรง ๆ
      // ไม่ได้เพราะต้องแนบ Authorization header ซึ่ง <a> ทำเองไม่ได้
      const url = URL.createObjectURL(blob);
      const a = document.createElement("a");
      a.href = url;
      a.download = filename;
      // ต้องต่อเข้า DOM ก่อนคลิก บางเบราว์เซอร์ไม่ยิง event ให้ element ที่ลอยอยู่นอก document
      document.body.appendChild(a);
      a.click();
      a.remove();
      // การดาวน์โหลดเริ่มแบบ asynchronous — ถ้า revoke ทันทีในจังหวะเดียวกัน
      // บางเบราว์เซอร์จะยกเลิกไฟล์ที่กำลังโหลดทิ้ง จึงต้องรอให้พ้น task ปัจจุบันก่อน
      setTimeout(() => URL.revokeObjectURL(url), 0);
      setError(null);
    } catch (e) {
      setError(e instanceof ApiError ? e.message : "ดาวน์โหลดไม่สำเร็จ");
    }
  }

  return (
    <div className="flex flex-col gap-2">
      <div className="flex gap-2">
        <button
          type="button"
          onClick={() => handle("csv")}
          className="border rounded px-3 py-1"
        >
          ดาวน์โหลด CSV
        </button>
        <button
          type="button"
          onClick={() => handle("xlsx")}
          className="border rounded px-3 py-1"
        >
          ดาวน์โหลด Excel
        </button>
      </div>
      {error && (
        <p role="alert" className="text-red-600">
          {error}
        </p>
      )}
    </div>
  );
}
