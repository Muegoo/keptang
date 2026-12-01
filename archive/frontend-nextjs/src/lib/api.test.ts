import { describe, it, expect, vi, beforeEach } from "vitest";
import {
  ApiError,
  getCategories,
  createTransaction,
  getTransactions,
  downloadExport,
  createTransactionsBatch,
  getOverview,
} from "./api";

const mockFetch = vi.fn<typeof fetch>();

beforeEach(() => {
  mockFetch.mockReset();
  global.fetch = mockFetch;
});

describe("apiFetch", () => {
  it("แนบ Authorization header เป็น Bearer token เสมอ", async () => {
    mockFetch.mockResolvedValueOnce(
      new Response(JSON.stringify({ categories: [] }), { status: 200 }),
    );

    await getCategories("fake-token");

    const [, init] = mockFetch.mock.calls[0];
    const headers = init?.headers as Record<string, string>;
    expect(headers.Authorization).toBe("Bearer fake-token");
  });

  it("โยน ApiError พร้อม status และข้อความจาก body เมื่อ response ไม่ใช่ 2xx", async () => {
    mockFetch.mockResolvedValueOnce(
      new Response(JSON.stringify({ error: "amount ต้องมากกว่าศูนย์" }), { status: 400 }),
    );

    await expect(
      createTransaction("fake-token", {
        occurred_at: "2026-08-19T00:00:00Z",
        amount: "0",
        direction: "expense",
      }),
    ).rejects.toMatchObject(new ApiError(400, "amount ต้องมากกว่าศูนย์"));
  });

  it("โยน ApiError ทั่วไปเมื่อ fetch ล้มเหลวเพราะเน็ตเวิร์ก ไม่ใช่ HTTP error", async () => {
    mockFetch.mockRejectedValueOnce(new TypeError("Failed to fetch"));

    await expect(getCategories("fake-token")).rejects.toThrow(ApiError);
  });

  it("ส่งรายการชุดเดียวไปยัง endpoint แบบ atomic และแนบ auth", async () => {
    mockFetch.mockResolvedValueOnce(new Response(JSON.stringify({ transactions: [] }), { status: 201 }));
    await createTransactionsBatch("t", []);
    const [url, init] = mockFetch.mock.calls[0];
    expect(url).toBe("http://localhost:8080/api/transactions/batch");
    expect((init?.headers as Record<string, string>).Authorization).toBe("Bearer t");
    expect(JSON.parse(String(init?.body))).toEqual({ transactions: [] });
  });

  it("ขอ overview ด้วยช่วงเดือนที่ระบุ", async () => {
    mockFetch.mockResolvedValueOnce(new Response(JSON.stringify({}), { status: 200 }));
    await getOverview("t", 12);
    expect(String(mockFetch.mock.calls[0][0])).toBe("http://localhost:8080/api/overview?months=12");
  });
});

// เทสต์กลุ่มนี้ตรวจ "URL ที่ถูกสร้างจริง" ไม่ใช่แค่ว่าเรียก fetch หรือเปล่า
// เพราะ URLSearchParams แปลงค่า undefined เป็นสตริง "undefined" ทำให้ backend
// ได้ ?from=undefined แล้วตอบ 400 — เทสต์เดิมที่ดูแค่ว่ามีการเรียก fetch มองไม่เห็นเลย
describe("การสร้าง query string", () => {
  function requestedURL(): string {
    return String(mockFetch.mock.calls[0][0]);
  }

  it("ไม่ส่ง from/to ที่เป็น undefined ไปเป็นสตริง undefined", async () => {
    mockFetch.mockResolvedValueOnce(
      new Response(JSON.stringify({ transactions: [] }), { status: 200 }),
    );

    await getTransactions("fake-token", { from: undefined, to: undefined });

    expect(requestedURL()).not.toContain("undefined");
    expect(requestedURL()).toBe("http://localhost:8080/api/transactions");
  });

  it("ส่งเฉพาะ filter ที่มีค่าจริง", async () => {
    mockFetch.mockResolvedValueOnce(
      new Response(JSON.stringify({ transactions: [] }), { status: 200 }),
    );

    await getTransactions("fake-token", { from: "2026-08-01T00:00:00.000Z", to: undefined });

    expect(requestedURL()).toContain("from=2026-08-01");
    expect(requestedURL()).not.toContain("to=");
  });

  it("export ก็ต้องไม่มี undefined ใน query เช่นกัน", async () => {
    mockFetch.mockResolvedValueOnce(
      new Response("ok", {
        status: 200,
        headers: { "Content-Disposition": 'attachment; filename="keptang-2026-08-19.csv"' },
      }),
    );

    await downloadExport("fake-token", "csv", { from: undefined, to: undefined });

    expect(requestedURL()).not.toContain("undefined");
    expect(requestedURL()).toBe("http://localhost:8080/api/export?format=csv");
  });

  it("อ่านชื่อไฟล์จาก Content-Disposition ได้ และมีค่าสำรองถ้าอ่านไม่ได้", async () => {
    mockFetch.mockResolvedValueOnce(
      new Response("ok", {
        status: 200,
        headers: { "Content-Disposition": 'attachment; filename="keptang-2026-08-19.csv"' },
      }),
    );
    const withHeader = await downloadExport("fake-token", "csv");
    expect(withHeader.filename).toBe("keptang-2026-08-19.csv");

    // เบราว์เซอร์ซ่อน Content-Disposition ถ้า server ไม่ได้ประกาศ Access-Control-Expose-Headers
    // กรณีนั้นต้องได้ชื่อสำรองที่ยังมีนามสกุลถูกต้อง ไม่ใช่ undefined
    mockFetch.mockResolvedValueOnce(new Response("ok", { status: 200 }));
    const withoutHeader = await downloadExport("fake-token", "xlsx");
    expect(withoutHeader.filename).toBe("keptang.xlsx");
  });
});
