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
});
