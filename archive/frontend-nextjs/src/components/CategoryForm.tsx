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
    <form onSubmit={handleSubmit} className="form-grid category-form">
      <label className="form-field">
        <span>ชื่อหมวดหมู่</span>
        <input
          type="text"
          value={name}
          onChange={(e) => setName(e.target.value)}
          required
          maxLength={80}
        />
      </label>
      <label className="form-field">
        <span>ประเภท</span>
        <select
          value={kind}
          onChange={(e) => setKind(e.target.value as "income" | "expense")}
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
        className="primary-button"
      >
        {saving ? "กำลังบันทึก..." : "เพิ่มหมวดหมู่"}
      </button>
    </form>
  );
}
