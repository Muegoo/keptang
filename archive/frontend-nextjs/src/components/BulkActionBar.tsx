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
    <div className="bulk-action-bar">
      <span className="bulk-selected-count">เลือกไว้ {selectedCount} รายการ</span>
      <label className="bulk-category"><span>หมวดหมู่</span>
      <select
        value={categoryId}
        onChange={(e) => setCategoryId(e.target.value)}
      >
        <option value="">เลือกหมวดหมู่...</option>
        {categories.map((c) => (
          <option key={c.id} value={c.id}>
            {c.name}
          </option>
        ))}
      </select>
      </label>
      <button
        type="button"
        disabled={!categoryId}
        onClick={() => onApply(categoryId)}
        className="primary-button"
      >
        ใช้กับ {selectedCount} รายการ
      </button>
    </div>
  );
}
