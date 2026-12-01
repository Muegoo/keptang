import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, screen, fireEvent, waitFor } from "@testing-library/react";
import { TransactionForm } from "./TransactionForm";
import * as api from "@/lib/api";

vi.mock("@/lib/api", async () => {
  const actual = await vi.importActual<typeof api>("@/lib/api");
  return {
    ...actual,
    createTransaction: vi.fn(),
    updateTransaction: vi.fn(),
    getCategories: vi.fn(),
  };
});

beforeEach(() => {
  // ล้าง call history ระหว่างเทสต์ ไม่งั้น toHaveBeenCalledWith เห็น call จากเทสต์ก่อนหน้า
  // แล้วผ่านทั้งที่ call ของเทสต์ตัวเองผิด
  vi.clearAllMocks();
  vi.mocked(api.getCategories).mockResolvedValue([]);
});

describe("TransactionForm", () => {
  it("ไม่เรียก createTransaction เมื่อจำนวนเงินไม่ถูกรูปแบบ", async () => {
    render(<TransactionForm mode="create" token="t" onSaved={vi.fn()} />);

    fireEvent.change(screen.getByLabelText("จำนวนเงิน"), { target: { value: "abc" } });
    fireEvent.click(screen.getByRole("button", { name: "บันทึก" }));

    await waitFor(() => expect(screen.getByRole("alert")).toHaveTextContent(/จำนวนเงิน/));
    expect(api.createTransaction).not.toHaveBeenCalled();
  });

  it("เรียก createTransaction ด้วยค่าที่กรอกเมื่อฟอร์มถูกต้อง", async () => {
    vi.mocked(api.createTransaction).mockResolvedValue({
      id: "new-id",
      occurred_at: "2026-08-19T00:00:00Z",
      amount: "250.50",
      direction: "expense",
      category_id: null,
      counterparty_name: "",
      note: "",
      source: "manual",
      account_id: null,
      to_account_id: null,
    });
    const onSaved = vi.fn();
    render(<TransactionForm mode="create" token="t" onSaved={onSaved} />);

    fireEvent.change(screen.getByLabelText("จำนวนเงิน"), { target: { value: "250.50" } });
    fireEvent.click(screen.getByRole("button", { name: "บันทึก" }));

    await waitFor(() => expect(onSaved).toHaveBeenCalled());
    expect(api.createTransaction).toHaveBeenCalledWith(
      "t",
      expect.objectContaining({ amount: "250.50" }),
    );
  });

  // ตัวเลือกหมวดหมู่ถูกกรองตาม direction ถ้าผู้ใช้เลือกหมวดหมู่รายจ่ายแล้วสลับไปรายรับ
  // หมวดหมู่เดิมจะหายจาก select แต่ถ้า state ยังค้างไว้ ค่าที่ส่งจริงจะไม่ตรงกับที่เห็นบนจอ
  // และ backend จะปฏิเสธด้วย "ประเภทหมวดหมู่ไม่ตรงกับประเภทของรายการ" แบบงง ๆ
  it("ล้างหมวดหมู่ที่เลือกไว้เมื่อสลับ direction", async () => {
    vi.mocked(api.getCategories).mockResolvedValue([
      { id: "cat-expense", name: "อาหาร", kind: "expense" },
      { id: "cat-income", name: "เงินเดือน", kind: "income" },
    ]);
    vi.mocked(api.createTransaction).mockResolvedValue({
      id: "new-id",
      occurred_at: "2026-08-19T00:00:00Z",
      amount: "100",
      direction: "income",
      category_id: null,
      counterparty_name: "",
      note: "",
      source: "manual",
      account_id: null,
      to_account_id: null,
    });
    const onSaved = vi.fn();
    render(<TransactionForm mode="create" token="t" onSaved={onSaved} />);

    // รอให้หมวดหมู่โหลดเสร็จแล้วเลือกหมวดหมู่ของรายจ่าย
    await waitFor(() => expect(screen.getByRole("option", { name: "อาหาร" })).toBeInTheDocument());
    fireEvent.change(screen.getByLabelText("หมวดหมู่"), { target: { value: "cat-expense" } });

    // สลับไปรายรับ — หมวดหมู่รายจ่ายที่เลือกไว้ต้องไม่ติดไปด้วย
    fireEvent.click(screen.getByLabelText("รายรับ"));
    fireEvent.change(screen.getByLabelText("จำนวนเงิน"), { target: { value: "100" } });
    fireEvent.click(screen.getByRole("button", { name: "บันทึก" }));

    await waitFor(() => expect(onSaved).toHaveBeenCalled());
    expect(api.createTransaction).toHaveBeenCalledWith(
      "t",
      expect.objectContaining({ direction: "income", category_id: null }),
    );
  });
});
