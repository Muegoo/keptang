export type Direction = "income" | "expense" | "transfer";

export type Category = {
  id: string;
  name: string;
  kind: "income" | "expense";
};

export type AccountKind = "cash" | "bank" | "stocks" | "funds" | "gold" | "other" | "debt";

export type Account = {
  id: string;
  name: string;
  kind: AccountKind;
  balance: string;
};

export type Transaction = {
  id: string;
  occurred_at: string;
  amount: string;
  direction: Direction;
  category_id: string | null;
  counterparty_name: string;
  note: string;
  source: "manual" | "document";
  account_id: string | null;
  to_account_id: string | null;
};

export type TransactionInput = {
  occurred_at: string;
  amount: string;
  direction: Direction;
  category_id?: string | null;
  counterparty_name?: string;
  note?: string;
  account_id?: string | null;
  to_account_id?: string | null;
  source?: "manual" | "document";
  remember_category?: boolean;
};

export type CategoryRule = {
  id: string;
  counterparty_name: string;
  direction: "income" | "expense";
  category_id: string;
};

export type UserSettings = {
  hide_balances: boolean;
  show_decimals: boolean;
  goal: string;
};

export type Overview = {
  assets: string;
  liabilities: string;
  net_worth: string;
  monthly_change: string | null;
  income: string;
  expense: string;
  goal: string;
  history: { month: string; net_worth: string }[];
  preferences: Pick<UserSettings, "hide_balances" | "show_decimals">;
};
