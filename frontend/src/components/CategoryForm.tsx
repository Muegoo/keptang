"use client";

import { useState, type FormEvent } from "react";
import { createCategory, ApiError } from "@/lib/api";
import type { Category } from "@/lib/types";

export function CategoryForm({
  token,
  onCreated,
}: {
  token: string;
  onCreated: (category: Category) => void;
}) {
  const [name, setName] = useState("");
  const [kind, setKind] = useState<"income" | "expense">("expense");
  const [error, setError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    setError(null);
    setSaving(true);
    try {
      const created = await createCategory(token, { name, kind });
      onCreated(created);
      setName("");
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "สร้างหมวดหมู่ไม่สำเร็จ");
    } finally {
      setSaving(false);
    }
  }

  return (
    <form onSubmit={handleSubmit} className="flex flex-col gap-2 max-w-sm">
      <label className="flex flex-col gap-1">
        <span>ชื่อหมวดหมู่</span>
        <input
          type="text"
          value={name}
          onChange={(e) => setName(e.target.value)}
          required
          className="border rounded px-3 py-2"
        />
      </label>
      <label className="flex flex-col gap-1">
        <span>ประเภท</span>
        <select
          value={kind}
          onChange={(e) => setKind(e.target.value as "income" | "expense")}
          className="border rounded px-3 py-2"
        >
          <option value="expense">รายจ่าย</option>
          <option value="income">รายรับ</option>
        </select>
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
        {saving ? "กำลังบันทึก..." : "เพิ่มหมวดหมู่"}
      </button>
    </form>
  );
}
