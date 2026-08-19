import Link from "next/link";
import { formatBahtForDisplay } from "@/lib/money";
import type { Category, Transaction } from "@/lib/types";

export function TransactionRow({
  transaction,
  categoryById,
  selected,
  onToggleSelect,
  onDelete,
}: {
  transaction: Transaction;
  categoryById: Record<string, Category>;
  selected: boolean;
  onToggleSelect: (id: string) => void;
  onDelete: (id: string) => void;
}) {
  const categoryName = transaction.category_id
    ? (categoryById[transaction.category_id]?.name ?? "")
    : "";
  const occurredAtLocal = new Intl.DateTimeFormat("th-TH", {
    dateStyle: "short",
    timeStyle: "short",
  }).format(new Date(transaction.occurred_at));
  const isIncome = transaction.direction === "income";

  return (
    // เรียงเป็นการ์ดแนวตั้งแทนแถวเดียวแนวนอน — วันที่+หมวดหมู่+ยอดเงิน+คู่ค้า+ปุ่มแก้/ลบ
    // ยัดในแถวเดียวจะแน่นเกินไปบนจอมือถือแคบ ๆ (LIFF เปิดในแอป LINE เป็นหลัก)
    <li className="flex gap-3 border-b py-3">
      <input
        type="checkbox"
        checked={selected}
        onChange={() => onToggleSelect(transaction.id)}
        aria-label={`เลือกรายการ ${transaction.counterparty_name || occurredAtLocal}`}
        className="mt-1 h-5 w-5 shrink-0"
      />
      <div className="flex-1 min-w-0 flex flex-col gap-1">
        <div className="flex justify-between items-baseline gap-2">
          <span className="text-sm text-gray-500 truncate">
            {occurredAtLocal}
            {categoryName && ` · ${categoryName}`}
          </span>
          <span className={`shrink-0 ${isIncome ? "text-green-600" : "text-red-600"}`}>
            {isIncome ? "+" : "-"}
            {formatBahtForDisplay(transaction.amount)}
          </span>
        </div>
        <div className="truncate">{transaction.counterparty_name || transaction.note || "-"}</div>
        <div className="flex gap-4 text-sm">
          <Link href={`/transactions/${transaction.id}/edit`} className="text-blue-600 underline py-1">
            แก้
          </Link>
          <button
            type="button"
            onClick={() => {
              if (window.confirm("ลบรายการนี้?")) onDelete(transaction.id);
            }}
            className="text-red-600 underline py-1"
          >
            ลบ
          </button>
        </div>
      </div>
    </li>
  );
}
