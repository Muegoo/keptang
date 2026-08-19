import type { Category, Transaction, TransactionInput } from "./types";

const BASE_URL = process.env.NEXT_PUBLIC_API_BASE_URL ?? "http://localhost:8080";

export class ApiError extends Error {
  status: number;
  constructor(status: number, message: string) {
    super(message);
    this.status = status;
  }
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

export function getTransactions(token: string, params: { from?: string; to?: string } = {}) {
  const query = new URLSearchParams(params as Record<string, string>).toString();
  return apiFetch<{ transactions: Transaction[] }>(
    token,
    `/api/transactions${query ? `?${query}` : ""}`,
  ).then((r) => r.transactions);
}

export function createTransaction(token: string, input: TransactionInput) {
  return apiFetch<Transaction>(token, "/api/transactions", {
    method: "POST",
    body: JSON.stringify(input),
  });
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
  const query = new URLSearchParams({ format, ...params }).toString();
  const res = await fetch(`${BASE_URL}/api/export?${query}`, {
    headers: { Authorization: `Bearer ${token}` },
  });
  if (!res.ok) {
    const body = await res.json().catch(() => ({ error: "ระบบขัดข้อง" }));
    throw new ApiError(res.status, body.error ?? "ระบบขัดข้อง");
  }
  const disposition = res.headers.get("Content-Disposition") ?? "";
  const filename = /filename="?([^"]+)"?/.exec(disposition)?.[1] ?? `slipjot.${format}`;
  return { blob: await res.blob(), filename };
}
