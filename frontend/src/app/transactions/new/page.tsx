"use client";

import { useRouter } from "next/navigation";
import { useLiff } from "@/components/LiffProvider";
import { TransactionForm } from "@/components/TransactionForm";
import { ConnectingToLine } from "@/components/StatusMessages";

export default function NewTransactionPage() {
  const { status, token, error } = useLiff();
  const router = useRouter();

  if (status === "loading") return <ConnectingToLine />;
  if (status === "error") return <p role="alert">เชื่อมต่อ LINE ไม่สำเร็จ: {error}</p>;

  return (
    <main className="flex flex-col gap-4 p-4">
      <h1 className="text-xl font-bold">บันทึกรายการใหม่</h1>
      <TransactionForm
        mode="create"
        token={token}
        onSaved={() => router.push("/transactions")}
      />
    </main>
  );
}
