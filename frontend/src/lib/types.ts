export type Category = {
  id: string;
  name: string;
  kind: "income" | "expense";
};

export type Transaction = {
  id: string;
  occurred_at: string; // RFC3339
  amount: string; // เช่น "250.50" — ห้ามแปลงเป็น number ก่อนแสดงผล
  direction: "income" | "expense";
  category_id: string | null;
  counterparty_name: string;
  note: string;
  source: "manual" | "document";
};

export type TransactionInput = {
  occurred_at: string;
  amount: string;
  direction: "income" | "expense";
  category_id?: string | null;
  counterparty_name?: string;
  note?: string;
};
