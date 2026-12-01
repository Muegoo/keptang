"use client";

import { use, useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { useLiff } from "@/components/LiffProvider";
import { getTransaction, ApiError } from "@/lib/api";
import type { Transaction } from "@/lib/types";
import { TransactionForm } from "@/components/TransactionForm";
import { ConnectingToLine, Loading } from "@/components/StatusMessages";
import Link from "next/link";

// Client Component page เข้าถึง params ไม่ได้ตรง ๆ เหมือน Server Component (async/await ไม่ได้
// เพราะ component ต้องไม่ใช่ async) ต้องใช้ React use() อ่าน promise แทน — Next.js 16 บังคับ
// params เป็น Promise เสมอไม่ว่า Server หรือ Client Component
export default function EditTransactionPage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = use(params);
  const { status, token, error: liffError } = useLiff();
  const router = useRouter();
  const [transaction, setTransaction] = useState<Transaction | null | undefined>(undefined);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (status !== "ready") return;
    getTransaction(token, id)
      .then(setTransaction)
      .catch((e) => {
        // 404 คือ "ไม่มีรายการนี้" (เช่นถูกลบไปแล้วจากอีกแท็บ) ไม่ใช่ระบบขัดข้อง
        if (e instanceof ApiError && e.status === 404) {
          setTransaction(null);
          return;
        }
        setError(e instanceof ApiError ? e.message : "โหลดรายการไม่สำเร็จ");
      });
  }, [status, token, id]);

  if (status === "loading") return <ConnectingToLine />;
  if (status === "error") return <section className="page-state"><p role="alert" className="alert error-alert">เชื่อมต่อ LINE ไม่สำเร็จ: {liffError}</p><Link className="secondary-button" href="/transactions">กลับไปรายการ</Link></section>;
  if (error) return <section className="page-state"><p role="alert" className="alert error-alert">{error}</p><Link className="secondary-button" href="/transactions">กลับไปรายการ</Link></section>;
  if (transaction === undefined) return <section className="page-state"><Loading /></section>;
  // ไม่มี id นี้ — เช่นถูกลบไปแล้วจากอีกแท็บ แสดงข้อความแทนที่จะพังเงียบ ๆ
  if (transaction === null) return <section className="page-state"><p className="empty-state">ไม่พบรายการนี้ อาจถูกลบไปแล้ว</p><Link className="secondary-button" href="/transactions">กลับไปรายการ</Link></section>;

  return (
    <div className="screen-stack">
      <section className="screen-intro"><div><h2>แก้รายการ</h2><p>ปรับรายละเอียดของรายการที่บันทึกไว้</p></div><Link className="secondary-button" href="/transactions">กลับไปรายการ</Link></section>
      <TransactionForm
        mode="edit"
        token={token}
        initial={transaction}
        onSaved={() => router.push("/transactions")}
      />
    </div>
  );
}
