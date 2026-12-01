"use client";

import Link from "next/link";
import { formatBahtForDisplay } from "@/lib/money";
import { Icon } from "@/components/Icon";
import { useAppSettings } from "@/components/AppSettings";
import type { Account, Category, Transaction } from "@/lib/types";

export function TransactionRow({
  transaction,
  categoryById,
  accountById,
  selected,
  onToggleSelect,
  onDelete,
}: {
  transaction: Transaction;
  categoryById: Record<string, Category>;
  accountById: Record<string, Account>;
  selected?: boolean;
  onToggleSelect?: (id: string) => void;
  onDelete?: (id: string) => void;
}) {
  const { settings, status } = useAppSettings();
  const category = transaction.category_id ? categoryById[transaction.category_id]?.name : undefined;
  const date = new Intl.DateTimeFormat("th-TH", { day: "numeric", month: "short", year: "2-digit", hour: "2-digit", minute: "2-digit" }).format(new Date(transaction.occurred_at));
  const fromAccount = transaction.account_id ? accountById[transaction.account_id]?.name : "บัญชีเดิม";
  const toAccount = transaction.to_account_id ? accountById[transaction.to_account_id]?.name : undefined;
  const title = transaction.direction === "transfer"
    ? `${fromAccount ?? "บัญชี"} → ${toAccount ?? "บัญชีปลายทาง"}`
    : transaction.counterparty_name || transaction.note || "รายการไม่ระบุชื่อ";
  const directionLabel = transaction.direction === "income" ? "รายรับ" : transaction.direction === "expense" ? "รายจ่าย" : "โอนเงิน";
  const signed = transaction.direction === "income" ? "+" : transaction.direction === "expense" ? "−" : "";
  const amount = settings.hide_balances || status !== "ready"
    ? "••••••"
    : formatBahtForDisplay(transaction.amount, settings.show_decimals);

  return (
    <li className="transaction-row">
      {selected !== undefined && onToggleSelect && transaction.direction !== "transfer" && (
        <input
          type="checkbox"
          checked={selected}
          onChange={() => onToggleSelect(transaction.id)}
          aria-label={`เลือกรายการ ${title}`}
          className="transaction-select"
        />
      )}
      <span className={`row-icon ${transaction.direction}`} aria-hidden="true">
        <Icon name={transaction.direction === "transfer" ? "transfer" : transaction.direction === "income" ? "asset" : "receipt"} />
      </span>
      <div className="row-main">
        <Link className="row-title" href={`/transactions/${transaction.id}/edit`}>{title}</Link>
        <span className="row-subtitle">
          {date} · {directionLabel}{category ? ` · ${category}` : ""}{transaction.direction !== "transfer" && fromAccount ? ` · ${fromAccount}` : ""}
        </span>
      </div>
      <span className={`row-amount ${transaction.direction === "income" ? "positive" : transaction.direction === "expense" ? "negative" : "neutral"}`}>
        {signed}฿{amount}
      </span>
      {onDelete && (
        <button
          type="button"
          className="icon-button row-delete"
          aria-label={`ลบรายการ ${title}`}
          onClick={() => {
            if (window.confirm(`ลบรายการ “${title}” หรือไม่?`)) onDelete(transaction.id);
          }}
        >
          ลบ
        </button>
      )}
    </li>
  );
}
