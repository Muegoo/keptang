import type {
  Account,
  AccountKind,
  Category,
  CategoryRule,
  Overview,
  Transaction,
  TransactionInput,
  UserSettings,
} from "./types";

const BASE_URL = process.env.NEXT_PUBLIC_API_BASE_URL ?? "http://localhost:8080";

export class ApiError extends Error {
  status: number;
  constructor(status: number, message: string) {
    super(message);
    this.status = status;
  }
}

// buildQuery ตัดค่าที่เป็น undefined ทิ้งก่อนสร้าง query string
//
// ห้ามส่ง object เข้า URLSearchParams ตรง ๆ เด็ดขาด เพราะมันแปลง undefined เป็น
// สตริง "undefined" (ไม่ใช่ข้ามคีย์นั้นไป) ทำให้ได้ ?from=undefined ซึ่ง backend
// พยายาม parse เป็น RFC3339 แล้วตอบ 400 กลับมา — เคยทำให้หน้ารายการพังทั้งหน้า
function buildQuery(params: Record<string, string | undefined>): string {
  const search = new URLSearchParams();
  for (const [key, value] of Object.entries(params)) {
    if (value !== undefined && value !== "") search.set(key, value);
  }
  const query = search.toString();
  return query ? `?${query}` : "";
}

async function apiFetch<T>(token: string, path: string, init: RequestInit = {}): Promise<T> {
  let res: Response;
  try {
    res = await fetch(`${BASE_URL}${path}`, {
      ...init,
      headers: {
        ...init.headers,
        Authorization: `Bearer ${token}`,
        ...(init.body ? { "Content-Type": "application/json" } : {}),
      },
    });
  } catch {
    // fetch โยน TypeError ตอนเน็ตเวิร์กล้มเหลว ไม่ใช่ HTTP error — ห่อเป็น ApiError
    // เดียวกันเพื่อให้ทุกจุดที่เรียก api.ts จับ error แบบเดียวกันได้หมด ไม่ต้องแยกสองเคส
    throw new ApiError(0, "เชื่อมต่อเซิร์ฟเวอร์ไม่ได้ ตรวจสอบอินเทอร์เน็ตแล้วลองใหม่");
  }

  if (!res.ok) {
    const body = await res.json().catch(() => ({ error: "ระบบขัดข้อง" }));
    throw new ApiError(res.status, body.error ?? "ระบบขัดข้อง");
  }
  if (res.status === 204) return undefined as T;
  return res.json() as Promise<T>;
}

export function getCategories(token: string) {
  return apiFetch<{ categories: Category[] }>(token, "/api/categories").then((r) => r.categories);
}

export function createCategory(token: string, input: { name: string; kind: "income" | "expense" }) {
  return apiFetch<Category>(token, "/api/categories", {
    method: "POST",
    body: JSON.stringify(input),
  });
}

export function getAccounts(token: string) {
  return apiFetch<{ accounts: Account[] }>(token, "/api/accounts").then((r) => r.accounts);
}

export function createAccount(
  token: string,
  input: { name: string; kind: AccountKind; balance: string },
) {
  return apiFetch<Account>(token, "/api/accounts", {
    method: "POST",
    body: JSON.stringify(input),
  });
}

export function updateAccount(
  token: string,
  id: string,
  input: { name: string; kind: AccountKind; balance: string },
) {
  return apiFetch<Account>(token, `/api/accounts/${id}`, {
    method: "PUT",
    body: JSON.stringify(input),
  });
}

export function deleteAccount(token: string, id: string) {
  return apiFetch<void>(token, `/api/accounts/${id}`, { method: "DELETE" });
}

export function getOverview(token: string, months: 3 | 6 | 12 = 6) {
  return apiFetch<Overview>(token, `/api/overview${buildQuery({ months: String(months) })}`);
}

export function getSettings(token: string) {
  return apiFetch<UserSettings>(token, "/api/settings");
}

export function updateSettings(token: string, settings: UserSettings) {
  return apiFetch<UserSettings>(token, "/api/settings", {
    method: "PUT",
    body: JSON.stringify(settings),
  });
}

export function getCategoryRules(token: string) {
  return apiFetch<{ rules: CategoryRule[] }>(token, "/api/category-rules").then((r) => r.rules);
}

export function createCategoryRule(
  token: string,
  input: Omit<CategoryRule, "id">,
) {
  return apiFetch<CategoryRule>(token, "/api/category-rules", {
    method: "POST",
    body: JSON.stringify(input),
  });
}

export function updateCategoryRule(
  token: string,
  id: string,
  input: Omit<CategoryRule, "id">,
) {
  return apiFetch<CategoryRule>(token, `/api/category-rules/${id}`, {
    method: "PUT",
    body: JSON.stringify(input),
  });
}

export function deleteCategoryRule(token: string, id: string) {
  return apiFetch<void>(token, `/api/category-rules/${id}`, { method: "DELETE" });
}

export function getTransactions(token: string, params: { from?: string; to?: string } = {}) {
  return apiFetch<{ transactions: Transaction[] }>(
    token,
    `/api/transactions${buildQuery(params)}`,
  ).then((r) => r.transactions);
}

// ดึงรายการเดียวจาก id โดยตรง — ห้ามใช้ getTransactions() แล้วมา find() เอา
// เพราะ list ถูกจำกัดจำนวนแถวไว้ รายการเก่าจะหาไม่เจอทั้งที่มีอยู่จริง
export function getTransaction(token: string, id: string) {
  return apiFetch<Transaction>(token, `/api/transactions/${id}`);
}

export function createTransaction(token: string, input: TransactionInput) {
  return apiFetch<Transaction>(token, "/api/transactions", {
    method: "POST",
    body: JSON.stringify(input),
  });
}

export function createTransactionsBatch(token: string, transactions: TransactionInput[]) {
  return apiFetch<{ transactions: Transaction[] }>(token, "/api/transactions/batch", {
    method: "POST",
    body: JSON.stringify({ transactions }),
  }).then((r) => r.transactions);
}

export function updateTransaction(token: string, id: string, input: TransactionInput) {
  return apiFetch<Transaction>(token, `/api/transactions/${id}`, {
    method: "PUT",
    body: JSON.stringify(input),
  });
}

export function deleteTransaction(token: string, id: string) {
  return apiFetch<void>(token, `/api/transactions/${id}`, { method: "DELETE" });
}

export function bulkUpdateTransactions(
  token: string,
  ids: string[],
  set: { category_id?: string | null; note?: string },
) {
  return apiFetch<{ updated: number }>(token, "/api/transactions/bulk", {
    method: "PATCH",
    body: JSON.stringify({ ids, set }),
  });
}

// export ไม่ผ่าน apiFetch เพราะมันไม่ใช่ JSON — คืน URL ที่ผูก token ผ่าน query string ไม่ได้
// (token ไม่ควรอยู่ใน URL ที่โผล่ใน browser history/log) จึงต้องดาวน์โหลดผ่าน fetch+blob แทน
export async function downloadExport(
  token: string,
  format: "csv" | "xlsx",
  params: { from?: string; to?: string } = {},
): Promise<{ blob: Blob; filename: string }> {
  const res = await fetch(`${BASE_URL}/api/export${buildQuery({ format, ...params })}`, {
    headers: { Authorization: `Bearer ${token}` },
  });
  if (!res.ok) {
    const body = await res.json().catch(() => ({ error: "ระบบขัดข้อง" }));
    throw new ApiError(res.status, body.error ?? "ระบบขัดข้อง");
  }
  const disposition = res.headers.get("Content-Disposition") ?? "";
  const filename = /filename="?([^"]+)"?/.exec(disposition)?.[1] ?? `keptang.${format}`;
  return { blob: await res.blob(), filename };
}
