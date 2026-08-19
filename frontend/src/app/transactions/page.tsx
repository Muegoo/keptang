"use client";

import { useCallback, useEffect, useMemo, useState } from "react";
import Link from "next/link";
import { useLiff } from "@/components/LiffProvider";
import {
  getCategories,
  getTransactions,
  deleteTransaction,
  bulkUpdateTransactions,
  ApiError,
} from "@/lib/api";
import type { Category, Transaction } from "@/lib/types";
import { TransactionRow } from "@/components/TransactionRow";
import { BulkActionBar } from "@/components/BulkActionBar";
import { ExportButtons } from "@/components/ExportButtons";
import { ConnectingToLine, Loading } from "@/components/StatusMessages";

// แปลงวันที่จาก <input type="date"> (เช่น "2026-08-19") เป็น RFC3339 ของเที่ยงคืนตาม
// เวลาท้องถิ่นของเบราว์เซอร์ ไม่ใช่เที่ยงคืน UTC — ไม่งั้นรายการของ "วันนี้" ตกไปอยู่ในผลลัพธ์
// ของ "เมื่อวาน"/"พรุ่งนี้" สำหรับ timezone ที่ต่างจาก UTC (เช่น Asia/Bangkok เป็น UTC+7)
function startOfLocalDay(dateStr: string): string {
  return new Date(`${dateStr}T00:00:00`).toISOString();
}
function endOfLocalDay(dateStr: string): string {
  return new Date(`${dateStr}T23:59:59.999`).toISOString();
}

export default function TransactionsPage() {
  const { status, token, error: liffError } = useLiff();
  const [categories, setCategories] = useState<Category[] | null>(null);
  const [transactions, setTransactions] = useState<Transaction[] | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [from, setFrom] = useState("");
  const [to, setTo] = useState("");
  const [selected, setSelected] = useState<Set<string>>(new Set());

  const load = useCallback(
    (t: string) => {
      const filter = {
        from: from ? startOfLocalDay(from) : undefined,
        to: to ? endOfLocalDay(to) : undefined,
      };
      return Promise.all([getCategories(t), getTransactions(t, filter)]).then(
        ([cats, txs]) => {
          setCategories(cats);
          setTransactions(txs);
        },
      );
    },
    [from, to],
  );

  useEffect(() => {
    if (status !== "ready") return;
    load(token)
      .then(() => setError(null))
      .catch((e) => setError(e instanceof ApiError ? e.message : "โหลดข้อมูลไม่สำเร็จ"));
  }, [status, token, load]);

  const categoryById = useMemo(() => {
    const map: Record<string, Category> = {};
    for (const c of categories ?? []) map[c.id] = c;
    return map;
  }, [categories]);

  function toggleSelect(id: string) {
    setSelected((prev) => {
      const next = new Set(prev);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  }

  function handleDelete(id: string) {
    // แถวที่เรียก handleDelete ได้ render ได้ก็ต่อเมื่อผ่าน early return ด้านล่างที่ยืนยันว่า
    // status === "ready" (token เป็น string) ไปแล้วเท่านั้น เช็คซ้ำที่นี่ให้ TypeScript เห็นด้วย
    if (status !== "ready") return;

    // ตัดออกจาก state ทันที (optimistic) ไม่ต้อง fetch list ใหม่ทั้งก้อนสำหรับรายการเดียว
    setTransactions((prev) => prev?.filter((t) => t.id !== id) ?? prev);
    setSelected((prev) => {
      const next = new Set(prev);
      next.delete(id);
      return next;
    });
    deleteTransaction(token, id).catch((e) => {
      // ลบไม่สำเร็จจริง (เช่นถูกลบไปแล้วจากแท็บอื่น) — sync state กลับให้ตรงกับ backend
      setError(e instanceof ApiError ? e.message : "ลบรายการไม่สำเร็จ");
      load(token).catch(() => {});
    });
  }

  function handleBulkApply(categoryId: string) {
    if (status !== "ready") return;

    // ต่างจาก delete รายการเดียว — bulk แก้หลายแถวพร้อมกัน fetch list ใหม่ทั้งก้อนหลังสำเร็จ
    // ตรงไปตรงมากว่าและผิดพลาดยากกว่าการพยายาม optimistic update หลายแถวพร้อมกัน
    bulkUpdateTransactions(token, [...selected], { category_id: categoryId })
      .then(() => {
        setSelected(new Set());
        return load(token);
      })
      .then(() => setError(null))
      .catch((e) => {
        // all-or-nothing ฝั่ง backend — ถ้าพัง ไม่มีรายการไหนถูกแก้เลยสักรายการ
        setError(e instanceof ApiError ? e.message : "แก้หลายรายการไม่สำเร็จ ไม่มีรายการไหนถูกแก้เลย");
      });
  }

  if (status === "loading") return <ConnectingToLine />;
  if (status === "error") return <p role="alert">เชื่อมต่อ LINE ไม่สำเร็จ: {liffError}</p>;
  // ถ้ายังไม่เคยโหลดสำเร็จเลย (transactions เป็น null) แสดง error เต็มหน้าเพราะไม่มีอะไรให้ดูอยู่ดี
  // แต่ถ้าโหลดสำเร็จไปแล้วครั้งหนึ่ง (เช่น ลบรายการไม่สำเร็จทีหลัง) ให้แสดงเป็น banner
  // เหนือรายการเดิมแทน ไม่ใช่แทนที่ทั้งหน้าจนผู้ใช้เห็นรายการของตัวเองหายไปเฉย ๆ
  if (error && !transactions) return <p role="alert">{error}</p>;
  if (!transactions) return <Loading />;

  return (
    <main className="flex flex-col gap-4 p-4">
      <h1 className="text-xl font-bold">รายการ</h1>
      {error && <p role="alert" className="text-red-600">{error}</p>}

      <div className="flex gap-2 items-end">
        <label className="flex flex-col gap-1 text-sm">
          <span>จาก</span>
          <input
            type="date"
            value={from}
            onChange={(e) => setFrom(e.target.value)}
            className="border rounded px-2 py-1"
          />
        </label>
        <label className="flex flex-col gap-1 text-sm">
          <span>ถึง</span>
          <input
            type="date"
            value={to}
            onChange={(e) => setTo(e.target.value)}
            className="border rounded px-2 py-1"
          />
        </label>
      </div>

      <ExportButtons
        token={token}
        from={from ? startOfLocalDay(from) : undefined}
        to={to ? endOfLocalDay(to) : undefined}
      />

      <BulkActionBar
        selectedCount={selected.size}
        categories={categories ?? []}
        onApply={handleBulkApply}
      />

      {transactions.length === 0 ? (
        <p>ยังไม่มีรายการ — กดปุ่มด้านล่างเพื่อบันทึกรายการแรก</p>
      ) : (
        <ul className="flex flex-col">
          {transactions.map((t) => (
            <TransactionRow
              key={t.id}
              transaction={t}
              categoryById={categoryById}
              selected={selected.has(t.id)}
              onToggleSelect={toggleSelect}
              onDelete={handleDelete}
            />
          ))}
        </ul>
      )}

      <Link
        href="/transactions/new"
        className="bg-black text-white rounded px-4 py-2 text-center"
      >
        บันทึกรายการใหม่
      </Link>
    </main>
  );
}
