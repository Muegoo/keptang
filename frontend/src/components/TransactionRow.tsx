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
    <li className="flex items-center gap-3 border-b py-2">
      <input
        type="checkbox"
        checked={selected}
        onChange={() => onToggleSelect(transaction.id)}
        aria-label={`เลือกรายการ ${transaction.counterparty_name || occurredAtLocal}`}
      />
      <div className="flex-1 min-w-0">
        <div className="text-sm text-gray-500">
          {occurredAtLocal}
          {categoryName && ` · ${categoryName}`}
        </div>
        <div className="truncate">{transaction.counterparty_name || transaction.note || "-"}</div>
      </div>
      <div className={isIncome ? "text-green-600" : "text-red-600"}>
        {isIncome ? "+" : "-"}
        {formatBahtForDisplay(transaction.amount)}
      </div>
      <Link href={`/transactions/${transaction.id}/edit`} className="text-blue-600 underline">
        แก้
      </Link>
      <button
        type="button"
        onClick={() => {
          if (window.confirm("ลบรายการนี้?")) onDelete(transaction.id);
        }}
        className="text-red-600 underline"
      >
        ลบ
      </button>
    </li>
  );
}
