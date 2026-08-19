"use client";

import { use, useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { useLiff } from "@/components/LiffProvider";
import { getTransactions, ApiError } from "@/lib/api";
import type { Transaction } from "@/lib/types";
import { TransactionForm } from "@/components/TransactionForm";
import { ConnectingToLine, Loading } from "@/components/StatusMessages";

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
    getTransactions(token)
      .then((list) => setTransaction(list.find((t) => t.id === id) ?? null))
      .catch((e) => setError(e instanceof ApiError ? e.message : "โหลดรายการไม่สำเร็จ"));
  }, [status, token, id]);

  if (status === "loading") return <ConnectingToLine />;
  if (status === "error") return <p role="alert">เชื่อมต่อ LINE ไม่สำเร็จ: {liffError}</p>;
  if (error) return <p role="alert">{error}</p>;
  if (transaction === undefined) return <Loading />;
  // ไม่มี id นี้ — เช่นถูกลบไปแล้วจากอีกแท็บ แสดงข้อความแทนที่จะพังเงียบ ๆ
  if (transaction === null) return <p>ไม่พบรายการนี้</p>;

  return (
    <main className="flex flex-col gap-4 p-4">
      <h1 className="text-xl font-bold">แก้รายการ</h1>
      <TransactionForm
        mode="edit"
        token={token}
        initial={transaction}
        onSaved={() => router.push("/transactions")}
      />
    </main>
  );
}
