"use client";

import { useEffect, useState } from "react";
import { useLiff } from "@/components/LiffProvider";
import { getCategories, ApiError } from "@/lib/api";
import type { Category } from "@/lib/types";
import { CategoryForm } from "@/components/CategoryForm";
import { ConnectingToLine, Loading } from "@/components/StatusMessages";
import Link from "next/link";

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
  if (error && !categories) return <section className="page-state"><p className="alert error-alert" role="alert">{error}</p><button className="secondary-button" onClick={() => getCategories(token).then(setCategories).catch(() => {})}>ลองโหลดอีกครั้ง</button></section>;
  if (!categories) return <Loading />;

  return <div className="screen-stack">
    <section className="screen-intro"><div><h2>จัดการหมวดหมู่</h2><p>หมวดหมู่ที่เลือกได้ในรายการรายรับและรายจ่าย</p></div><Link className="secondary-button" href="/settings">กลับไปตั้งค่า</Link></section>
    {error && <p className="alert error-alert" role="alert">{error}</p>}
    <section className="panel settings-panel">
      {categories.length === 0 ? <p className="empty-state">ยังไม่มีหมวดหมู่ เพิ่มหมวดหมู่แรกได้จากแบบฟอร์มด้านล่าง</p> : <ul className="category-list">{categories.map((category) => <li className="setting-row" key={category.id}><span className="setting-label"><strong>{category.name}</strong><span>{category.kind === "income" ? "รายรับ" : "รายจ่าย"}</span></span></li>)}</ul>}
    </section>
    <section className="panel settings-panel"><div className="memory-head"><div><h3>เพิ่มหมวดหมู่</h3><p>เลือกประเภทให้ตรงกับการใช้งาน</p></div></div><CategoryForm token={token} onCreated={(category) => setCategories((previous) => [...(previous ?? []), category])} /></section>
  </div>;
}
