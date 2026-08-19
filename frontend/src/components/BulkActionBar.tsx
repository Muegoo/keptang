"use client";

import { useState } from "react";
import type { Category } from "@/lib/types";

export function BulkActionBar({
  selectedCount,
  categories,
  onApply,
}: {
  selectedCount: number;
  categories: Category[];
  onApply: (categoryId: string) => void;
}) {
  const [categoryId, setCategoryId] = useState("");

  if (selectedCount === 0) return null;

  return (
    <div className="flex items-center gap-2 border rounded p-2 bg-gray-50">
      <span>เลือกไว้ {selectedCount} รายการ</span>
      <select
        value={categoryId}
        onChange={(e) => setCategoryId(e.target.value)}
        className="border rounded px-2 py-1"
      >
        <option value="">เลือกหมวดหมู่...</option>
        {categories.map((c) => (
          <option key={c.id} value={c.id}>
            {c.name}
          </option>
        ))}
      </select>
      <button
        type="button"
        disabled={!categoryId}
        onClick={() => onApply(categoryId)}
        className="bg-black text-white rounded px-3 py-1 disabled:opacity-50"
      >
        ใช้กับ {selectedCount} รายการ
      </button>
    </div>
  );
}
