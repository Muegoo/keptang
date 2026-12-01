import { act, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { DashboardPage } from "./DashboardPage";
import * as api from "@/lib/api";
import type { Overview } from "@/lib/types";

const mocks = vi.hoisted(() => ({
  getOverview: vi.fn(), getAccounts: vi.fn(), getCategories: vi.fn(), getTransactions: vi.fn(),
}));
vi.mock("@/components/LiffProvider", () => ({ useLiff: () => ({ status: "ready", token: "test-token", error: null }) }));
vi.mock("@/components/AppSettings", () => ({
  MoneyValue: ({ amount }: { amount: string }) => <span>{amount}</span>,
  useAppSettings: () => ({ settings: { hide_balances: false, show_decimals: true, goal: "0.00" }, status: "ready" }),
}));
vi.mock("@/lib/api", async () => {
  const actual = await vi.importActual<typeof api>("@/lib/api");
  return { ...actual, ...mocks };
});

const overview = (netWorth: string): Overview => ({
  assets: netWorth, liabilities: "0.00", net_worth: netWorth, monthly_change: null,
  income: "0.00", expense: "0.00", goal: "0.00", history: [],
  preferences: { hide_balances: false, show_decimals: true },
});

describe("DashboardPage request ordering", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    mocks.getAccounts.mockResolvedValue([]);
    mocks.getCategories.mockResolvedValue([]);
    mocks.getTransactions.mockResolvedValue([]);
  });

  it("keeps the latest selected period when an older overview response arrives later", async () => {
    const requests = new Map<number, (result: Overview) => void>();
    mocks.getOverview.mockImplementation((_token: string, months: number) => new Promise<Overview>((resolve) => requests.set(months, resolve)));
    render(<DashboardPage />);
    await waitFor(() => expect(requests.has(6)).toBe(true));
    await act(async () => { requests.get(6)?.(overview("600.00")); });
    await waitFor(() => expect(screen.getAllByText("600.00").length).toBeGreaterThan(0));

    fireEvent.click(screen.getByRole("button", { name: "3ด." }));
    await waitFor(() => expect(requests.has(3)).toBe(true));
    fireEvent.click(screen.getByRole("button", { name: "1ปี" }));
    await waitFor(() => expect(requests.has(12)).toBe(true));

    await act(async () => { requests.get(12)?.(overview("1200.00")); });
    await waitFor(() => expect(screen.getAllByText("1200.00").length).toBeGreaterThan(0));
    await act(async () => { requests.get(3)?.(overview("300.00")); });

    expect(screen.getByRole("button", { name: "1ปี" })).toHaveAttribute("aria-pressed", "true");
    expect(screen.getAllByText("1200.00").length).toBeGreaterThan(0);
    expect(screen.queryByText("300.00")).not.toBeInTheDocument();
  });
});
