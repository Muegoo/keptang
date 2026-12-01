import { act, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import TransactionsPage from "./page";
import * as api from "@/lib/api";
import type { Transaction } from "@/lib/types";

const mocks = vi.hoisted(() => ({ getCategories: vi.fn(), getAccounts: vi.fn(), getTransactions: vi.fn() }));
vi.mock("next/link", () => ({ default: ({ href, children, ...props }: React.AnchorHTMLAttributes<HTMLAnchorElement> & { href: string }) => <a href={href} {...props}>{children}</a> }));
vi.mock("@/components/LiffProvider", () => ({ useLiff: () => ({ status: "ready", token: "test-token", error: null }) }));
vi.mock("@/components/AppSettings", () => ({ MoneyValue: ({ amount }: { amount: string }) => <span>{amount}</span>, useAppSettings: () => ({ settings: { hide_balances: false, show_decimals: true, goal: "0.00" }, status: "ready" }) }));
vi.mock("@/lib/api", async () => {
  const actual = await vi.importActual<typeof api>("@/lib/api");
  return { ...actual, ...mocks, deleteTransaction: vi.fn(), bulkUpdateTransactions: vi.fn() };
});

function transaction(id: string, counterparty_name: string): Transaction {
  return { id, occurred_at: "2026-10-10T10:00:00Z", amount: "50.00", direction: "expense", category_id: null, counterparty_name, note: "", source: "manual", account_id: null, to_account_id: null };
}

describe("TransactionsPage request ordering", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    mocks.getCategories.mockResolvedValue([]);
    mocks.getAccounts.mockResolvedValue([]);
  });

  it("keeps transactions from the latest date filter when an older response arrives later", async () => {
    const requests: { from?: string; resolve: (result: Transaction[]) => void }[] = [];
    mocks.getTransactions.mockImplementation((_token: string, options?: { from?: string }) => new Promise<Transaction[]>((resolve) => requests.push({ from: options?.from, resolve })));
    render(<TransactionsPage />);
    await waitFor(() => expect(requests).toHaveLength(1));
    await act(async () => { requests[0].resolve([transaction("initial", "รายการเริ่มต้น")]); });

    fireEvent.change(screen.getByLabelText("จากวันที่"), { target: { value: "2026-10-01" } });
    await waitFor(() => expect(requests).toHaveLength(2));
    fireEvent.change(screen.getByLabelText("จากวันที่"), { target: { value: "2026-10-15" } });
    await waitFor(() => expect(requests).toHaveLength(3));

    await act(async () => { requests[2].resolve([transaction("latest", "รายการล่าสุด")]); });
    await waitFor(() => expect(screen.getByText("รายการล่าสุด")).toBeInTheDocument());
    await act(async () => { requests[1].resolve([transaction("stale", "รายการเก่า")]); });

    expect(screen.getByText("รายการล่าสุด")).toBeInTheDocument();
    expect(screen.queryByText("รายการเก่า")).not.toBeInTheDocument();
  });
});
