import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { TransactionComposer } from "./TransactionComposer";
import * as api from "@/lib/api";

const { push } = vi.hoisted(() => ({ push: vi.fn() }));
vi.mock("next/navigation", () => ({ useRouter: () => ({ push }) }));
vi.mock("@/components/LiffProvider", () => ({ useLiff: () => ({ status: "ready", token: "test-token", error: null }) }));
vi.mock("@/lib/api", async () => {
  const actual = await vi.importActual<typeof api>("@/lib/api");
  return { ...actual, getAccounts: vi.fn(), getCategories: vi.fn(), getCategoryRules: vi.fn(), createTransactionsBatch: vi.fn() };
});

const accounts = [
  { id: "bank", name: "ธนาคาร", kind: "bank" as const, balance: "500.00" },
  { id: "cash", name: "เงินสด", kind: "cash" as const, balance: "100.00" },
];
const categories = [
  { id: "food", name: "อาหาร", kind: "expense" as const },
  { id: "travel", name: "เดินทาง", kind: "expense" as const },
];

beforeEach(() => {
  vi.clearAllMocks();
  vi.mocked(api.getAccounts).mockResolvedValue(accounts);
  vi.mocked(api.getCategories).mockResolvedValue(categories);
  vi.mocked(api.getCategoryRules).mockResolvedValue([
    { id: "rule-food", counterparty_name: "ร้านอาหาร", direction: "expense", category_id: "food" },
    { id: "rule-travel", counterparty_name: "แท็กซี่", direction: "expense", category_id: "travel" },
  ]);
  vi.mocked(api.createTransactionsBatch).mockResolvedValue([]);
  URL.createObjectURL = vi.fn(() => "blob:receipt-preview");
  URL.revokeObjectURL = vi.fn();
});

afterEach(cleanup);

async function readyComposer() {
  const result = render(<TransactionComposer />);
  await screen.findByRole("heading", { name: "คิวตรวจสอบ" });
  return result;
}

describe("TransactionComposer queue behavior", () => {
  it("replaces only the untouched first manual placeholder when a receipt is selected", async () => {
    const { container } = await readyComposer();
    const file = new File(["receipt"], "receipt.png", { type: "image/png", lastModified: 10 });
    fireEvent.change(screen.getByLabelText("เลือกภาพสลิปหลายรายการ"), { target: { files: [file] } });
    expect(await screen.findAllByText("receipt.png")).not.toHaveLength(0);
    expect(container.querySelectorAll(".slip-queue-item")).toHaveLength(1);
    expect(screen.getByText("1/30")).toBeInTheDocument();
  });

  it("keeps a manually edited initial draft and reports duplicate file selection", async () => {
    const { container } = await readyComposer();
    fireEvent.change(screen.getByLabelText("จำนวนเงิน (บาท)"), { target: { value: "25.00" } });
    fireEvent.change(screen.getByLabelText("ชื่อคู่ค้า"), { target: { value: "ร้านอาหาร" } });
    expect(screen.getByLabelText("หมวดหมู่")).toHaveValue("food");
    fireEvent.change(screen.getByLabelText("ชื่อคู่ค้า"), { target: { value: "แท็กซี่" } });
    expect(screen.getByLabelText("หมวดหมู่")).toHaveValue("travel");

    const file = new File(["receipt"], "receipt.png", { type: "image/png", lastModified: 10 });
    const picker = screen.getByLabelText("เลือกภาพสลิปหลายรายการ");
    fireEvent.change(picker, { target: { files: [file] } });
    expect(await screen.findByText("2 รายการจะบันทึกพร้อมกัน")).toBeInTheDocument();
    expect(container.querySelectorAll(".slip-queue-item")).toHaveLength(2);
    fireEvent.click(container.querySelectorAll<HTMLButtonElement>(".slip-queue-select")[0]);
    expect(screen.getByLabelText("จำนวนเงิน (บาท)")).toHaveValue("25.00");
    expect(screen.getByLabelText("ชื่อคู่ค้า")).toHaveValue("แท็กซี่");
    expect(screen.getByLabelText("หมวดหมู่")).toHaveValue("travel");
    fireEvent.change(picker, { target: { files: [file] } });
    expect(await screen.findByRole("alert")).toHaveTextContent("ไฟล์นี้อยู่ในคิวแล้ว");
    expect(screen.getByText("2/30")).toBeInTheDocument();
  });

  it("locks queue edits while the atomic batch request is pending", async () => {
    let finish!: () => void;
    vi.mocked(api.createTransactionsBatch).mockImplementation(() => new Promise((resolve) => { finish = () => resolve([]); }));
    await readyComposer();
    fireEvent.change(screen.getByLabelText("จำนวนเงิน (บาท)"), { target: { value: "25.00" } });
    fireEvent.change(screen.getByLabelText("ชื่อคู่ค้า"), { target: { value: "ร้านอาหาร" } });
    fireEvent.click(screen.getByRole("button", { name: "บันทึก 1 รายการ" }));
    await waitFor(() => expect(api.createTransactionsBatch).toHaveBeenCalledOnce());
    expect(screen.getByLabelText("จำนวนเงิน (บาท)")).toBeDisabled();
    expect(screen.getByRole("button", { name: "เลือกภาพจากคลัง" })).toBeDisabled();
    finish();
    await waitFor(() => expect(push).toHaveBeenCalledWith("/transactions"));
  });
});
