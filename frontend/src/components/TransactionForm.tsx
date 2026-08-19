"use client";

import { useEffect, useState, type FormEvent } from "react";
import { createTransaction, updateTransaction, getCategories, ApiError } from "@/lib/api";
import { isValidBahtInput } from "@/lib/money";
import type { Category, Transaction, TransactionInput } from "@/lib/types";

type Props = {
  mode: "create" | "edit";
  token: string;
  initial?: Transaction;
  onSaved: (transaction: Transaction) => void;
};

// <input type="datetime-local"> ต้องการรูปแบบ "YYYY-MM-DDTHH:mm" ตามเวลาท้องถิ่น
// (ไม่ใช่ RFC3339/UTC ที่ backend ใช้) จึงต้องแปลงไปกลับที่ขอบของฟอร์มนี้
function toLocalDateTimeInputValue(iso: string): string {
  const d = new Date(iso);
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

export function TransactionForm({ mode, token, initial, onSaved }: Props) {
  const [categories, setCategories] = useState<Category[]>([]);
  const [occurredAt, setOccurredAt] = useState(
    toLocalDateTimeInputValue(initial?.occurred_at ?? new Date().toISOString()),
  );
  const [amount, setAmount] = useState(initial?.amount ?? "");
  const [direction, setDirection] = useState<"income" | "expense">(
    initial?.direction ?? "expense",
  );
  const [categoryId, setCategoryId] = useState(initial?.category_id ?? "");
  const [counterparty, setCounterparty] = useState(initial?.counterparty_name ?? "");
  const [note, setNote] = useState(initial?.note ?? "");
  const [error, setError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    // ถ้าโหลดหมวดหมู่ไม่สำเร็จ ยังบันทึกรายการแบบไม่มีหมวดหมู่ได้ ไม่ต้องบล็อกทั้งฟอร์ม
    getCategories(token)
      .then(setCategories)
      .catch(() => {});
  }, [token]);

  // ตัวเลือกหมวดหมู่ถูกกรองตาม direction — พอสลับ direction หมวดหมู่ที่เลือกไว้จะหายจาก
  // select แต่ถ้าไม่ล้าง state ค่าเดิมจะยังถูกส่งไปทั้งที่ผู้ใช้มองไม่เห็นแล้ว
  // (backend ปฏิเสธด้วย ErrCategoryKindMismatch แต่ผู้ใช้จะงงว่าทำไม)
  function changeDirection(next: "income" | "expense") {
    setDirection(next);
    setCategoryId("");
  }

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    setError(null);

    if (!isValidBahtInput(amount)) {
      setError("จำนวนเงินต้องเป็นเลขบาททศนิยมไม่เกินสองตำแหน่งและมากกว่าศูนย์");
      return;
    }

    const input: TransactionInput = {
      occurred_at: new Date(occurredAt).toISOString(),
      amount,
      direction,
      category_id: categoryId || null,
      counterparty_name: counterparty,
      note,
    };

    setSaving(true);
    try {
      const saved =
        mode === "create"
          ? await createTransaction(token, input)
          : await updateTransaction(token, initial!.id, input);
      onSaved(saved);
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "บันทึกไม่สำเร็จ");
    } finally {
      setSaving(false);
    }
  }

  // kind ของหมวดหมู่ต้องตรงกับ direction ของรายการ ไม่งั้น backend ปฏิเสธด้วย error ที่ไม่ตรงจุด
  const filteredCategories = categories.filter((c) => c.kind === direction);

  return (
    <form onSubmit={handleSubmit} className="flex flex-col gap-3 max-w-sm">
      <label className="flex flex-col gap-1">
        <span>วันที่และเวลา</span>
        <input
          type="datetime-local"
          value={occurredAt}
          onChange={(e) => setOccurredAt(e.target.value)}
          required
          className="border rounded px-3 py-2"
        />
      </label>

      <label className="flex flex-col gap-1">
        <span>จำนวนเงิน</span>
        <input
          type="text"
          inputMode="decimal"
          value={amount}
          onChange={(e) => setAmount(e.target.value)}
          className="border rounded px-3 py-2"
        />
      </label>

      <fieldset className="flex gap-4">
        <legend className="text-sm text-gray-500">ประเภท</legend>
        <label className="flex items-center gap-1">
          <input
            type="radio"
            name="direction"
            checked={direction === "expense"}
            onChange={() => changeDirection("expense")}
          />
          รายจ่าย
        </label>
        <label className="flex items-center gap-1">
          <input
            type="radio"
            name="direction"
            checked={direction === "income"}
            onChange={() => changeDirection("income")}
          />
          รายรับ
        </label>
      </fieldset>

      <label className="flex flex-col gap-1">
        <span>หมวดหมู่</span>
        <select
          value={categoryId ?? ""}
          onChange={(e) => setCategoryId(e.target.value)}
          className="border rounded px-3 py-2"
        >
          <option value="">ไม่ระบุ</option>
          {filteredCategories.map((c) => (
            <option key={c.id} value={c.id}>
              {c.name}
            </option>
          ))}
        </select>
      </label>

      <label className="flex flex-col gap-1">
        <span>คู่ค้า</span>
        <input
          type="text"
          value={counterparty}
          onChange={(e) => setCounterparty(e.target.value)}
          className="border rounded px-3 py-2"
        />
      </label>

      <label className="flex flex-col gap-1">
        <span>บันทึก</span>
        <textarea
          value={note}
          onChange={(e) => setNote(e.target.value)}
          className="border rounded px-3 py-2"
        />
      </label>

      {error && (
        <p role="alert" className="text-red-600">
          {error}
        </p>
      )}

      <button
        type="submit"
        disabled={saving}
        className="bg-black text-white rounded px-4 py-2 disabled:opacity-50"
      >
        {saving ? "กำลังบันทึก..." : "บันทึก"}
      </button>
    </form>
  );
}
