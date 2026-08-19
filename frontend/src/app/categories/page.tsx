"use client";

import { useEffect, useState } from "react";
import { useLiff } from "@/components/LiffProvider";
import { getCategories, ApiError } from "@/lib/api";
import type { Category } from "@/lib/types";
import { CategoryForm } from "@/components/CategoryForm";
import { ConnectingToLine, Loading } from "@/components/StatusMessages";

export default function CategoriesPage() {
  const { status, token, error: liffError } = useLiff();
  const [categories, setCategories] = useState<Category[] | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (status !== "ready") return;
    getCategories(token)
      .then(setCategories)
      .catch((e) => setError(e instanceof ApiError ? e.message : "โหลดหมวดหมู่ไม่สำเร็จ"));
  }, [status, token]);

  if (status === "loading") return <ConnectingToLine />;
  if (status === "error") return <p role="alert">เชื่อมต่อ LINE ไม่สำเร็จ: {liffError}</p>;
  if (error) return <p role="alert">{error}</p>;
  if (!categories) return <Loading />;

  return (
    <main className="flex flex-col gap-6 p-4">
      <h1 className="text-xl font-bold">หมวดหมู่</h1>

      {categories.length === 0 ? (
        <p>ยังไม่มีหมวดหมู่ — เพิ่มหมวดหมู่แรกด้านล่างนี้ได้เลย</p>
      ) : (
        <ul className="flex flex-col gap-2">
          {categories.map((c) => (
            <li key={c.id} className="flex justify-between border-b py-2">
              <span>{c.name}</span>
              <span className="text-gray-500">
                {c.kind === "income" ? "รายรับ" : "รายจ่าย"}
              </span>
            </li>
          ))}
        </ul>
      )}

      <CategoryForm
        token={token}
        onCreated={(c) => setCategories((prev) => [...(prev ?? []), c])}
      />
    </main>
  );
}
