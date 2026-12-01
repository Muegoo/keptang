import { formatBahtInput, parseBaht, type DemoAccount, type DemoTransaction, type Direction, type Pocket } from "#lib/model";

export type ApiCategory = { id: string; name: string; kind: "income" | "expense" };
export type ApiAccount = { id: string; name: string; kind: string; balance: string };
export type ApiSettings = { hide_balances: boolean; show_decimals: boolean; goal: string; monthly_budget?: string };
export type ApiPocket = { id: string; name: string; icon: string; color: string; saved: string; target: string };
export type ApiTransaction = {
  id: string;
  occurred_at: string;
  amount: string;
  direction: Direction;
  category_id?: string | null;
  counterparty_name?: string;
  note?: string;
  source?: "manual" | "document";
  account_id?: string | null;
  to_account_id?: string | null;
};

export function getApiBaseUrl(): string {
  const raw = (import.meta.env.VITE_API_BASE_URL as string | undefined)?.trim() ?? "";
  return raw.replace(/\/+$/, "");
}

async function apiFetch<T>(path: string, token: string, init: RequestInit = {}): Promise<T> {
  const base = getApiBaseUrl();
  if (!base) throw new Error("ยังไม่ได้ตั้งค่า VITE_API_BASE_URL");
  const headers = new Headers(init.headers);
  headers.set("Authorization", `Bearer ${token}`);
  if (init.body && !(init.body instanceof FormData) && !headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json");
  }
  const response = await fetch(`${base}${path}`, { ...init, headers, cache: "no-store" });
  if (response.status === 204) return undefined as T;
  const payload = await response.json().catch(() => null);
  if (!response.ok) {
    const message = typeof payload === "object" && payload !== null && "error" in payload && typeof (payload as { error?: unknown }).error === "string"
      ? (payload as { error: string }).error
      : `เรียก API ไม่สำเร็จ (${response.status})`;
    throw new Error(message);
  }
  return payload as T;
}

export async function fetchBootstrapData(token: string) {
  const [me, categoriesRes, accountsRes, transactionsRes, settings, pocketsRes] = await Promise.all([
    apiFetch<{ display_name: string; timezone: string }>("/api/me", token),
    apiFetch<{ categories: ApiCategory[] }>("/api/categories", token),
    apiFetch<{ accounts: ApiAccount[] }>("/api/accounts", token),
    apiFetch<{ transactions: ApiTransaction[] }>("/api/transactions", token),
    apiFetch<ApiSettings>("/api/settings", token),
    apiFetch<{ pockets: ApiPocket[] }>("/api/pockets", token),
  ]);

  const categoryById = new Map(categoriesRes.categories.map((c) => [c.id, c.name]));

  const accounts: DemoAccount[] = accountsRes.accounts
    .filter((a) => a.kind === "cash" || a.kind === "bank")
    .map((a) => ({
      id: a.id,
      name: a.name,
      kind: a.kind as "cash" | "bank",
      openingSatang: parseBaht(a.balance) ?? 0n,
    }));

  const transactions: DemoTransaction[] = transactionsRes.transactions.map((t) => ({
    id: t.id,
    date: t.occurred_at.slice(0, 10),
    amountSatang: parseBaht(t.amount) ?? 0n,
    direction: t.direction,
    category: t.direction === "transfer" ? "ย้ายเงิน" : (t.category_id ? categoryById.get(t.category_id) ?? "" : ""),
    merchant: t.counterparty_name || t.note || (t.direction === "transfer" ? "ย้ายเงินระหว่างบัญชี" : ""),
    accountId: t.account_id ?? accounts[0]?.id ?? "",
    ...(t.to_account_id ? { toAccountId: t.to_account_id } : {}),
    source: t.source ?? "manual",
  }));

  // API accounts store current balance; back-compute openingSatang so getBalance() matches server balance.
  for (const acc of accounts) {
    let delta = 0n;
    for (const tx of transactions) {
      if (tx.direction === "income" && tx.accountId === acc.id) delta += tx.amountSatang;
      if (tx.direction === "expense" && tx.accountId === acc.id) delta -= tx.amountSatang;
      if (tx.direction === "transfer") {
        if (tx.accountId === acc.id) delta -= tx.amountSatang;
        if (tx.toAccountId === acc.id) delta += tx.amountSatang;
      }
    }
    acc.openingSatang = acc.openingSatang - delta;
  }

  const pockets: Pocket[] = pocketsRes.pockets.map((p) => ({
    id: p.id,
    name: p.name,
    icon: p.icon,
    color: p.color,
    savedSatang: parseBaht(p.saved) ?? 0n,
    targetSatang: parseBaht(p.target) ?? 100n,
  }));

  return {
    displayName: me.display_name,
    categories: categoriesRes.categories,
    accounts,
    transactions,
    pockets,
    settings: {
      hideBalances: settings.hide_balances,
      showDecimals: settings.show_decimals,
      goalSatang: parseBaht(settings.goal) ?? 0n,
      monthlyBudgetSatang: parseBaht(settings.monthly_budget ?? "0") ?? 0n,
    },
  };
}

export async function apiCreateTransaction(token: string, tx: DemoTransaction, categoryId: string | null) {
  return apiFetch<ApiTransaction>("/api/transactions", token, {
    method: "POST",
    body: JSON.stringify({
      occurred_at: `${tx.date}T12:00:00+07:00`,
      amount: formatBahtInput(tx.amountSatang),
      direction: tx.direction,
      category_id: tx.direction === "transfer" ? null : categoryId,
      counterparty_name: tx.merchant,
      source: tx.source ?? "manual",
      account_id: tx.accountId || null,
      to_account_id: tx.direction === "transfer" ? (tx.toAccountId || null) : null,
    }),
  });
}

export async function apiUpdateTransaction(token: string, tx: DemoTransaction, categoryId: string | null) {
  return apiFetch<ApiTransaction>(`/api/transactions/${encodeURIComponent(tx.id)}`, token, {
    method: "PUT",
    body: JSON.stringify({
      occurred_at: `${tx.date}T12:00:00+07:00`,
      amount: formatBahtInput(tx.amountSatang),
      direction: tx.direction,
      category_id: tx.direction === "transfer" ? null : categoryId,
      counterparty_name: tx.merchant,
      account_id: tx.accountId || null,
      to_account_id: tx.direction === "transfer" ? (tx.toAccountId || null) : null,
    }),
  });
}

export async function apiCreateBankAccount(token: string, name: string, balanceSatang: bigint) {
  return apiFetch<ApiAccount>("/api/accounts", token, {
    method: "POST",
    body: JSON.stringify({ name, kind: "bank", balance: formatBahtInput(balanceSatang) }),
  });
}

export async function apiPutSettings(token: string, settings: { hideBalances: boolean; showDecimals: boolean; goalSatang: bigint; monthlyBudgetSatang: bigint }) {
  return apiFetch<ApiSettings>("/api/settings", token, {
    method: "PUT",
    body: JSON.stringify({
      hide_balances: settings.hideBalances,
      show_decimals: settings.showDecimals,
      goal: formatBahtInput(settings.goalSatang),
      monthly_budget: formatBahtInput(settings.monthlyBudgetSatang),
    }),
  });
}

export async function apiUpdatePocket(token: string, pocket: Pocket) {
  return apiFetch<ApiPocket>(`/api/pockets/${encodeURIComponent(pocket.id)}`, token, {
    method: "PUT",
    body: JSON.stringify({
      name: pocket.name,
      icon: pocket.icon,
      color: pocket.color,
      saved: formatBahtInput(pocket.savedSatang),
      target: formatBahtInput(pocket.targetSatang),
    }),
  });
}
