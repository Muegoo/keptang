import { describe, it, expect, vi, beforeEach } from "vitest";
import { ApiError, getCategories, createTransaction } from "./api";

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
});
