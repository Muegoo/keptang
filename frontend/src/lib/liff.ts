import liff from "@line/liff";
import { fetchBootstrapData, getApiBaseUrl, type ApiCategory } from "#lib/api";
import { demo } from "#lib/demo.svelte";

let cachedCategories: ApiCategory[] = [];
let initialized = false;

export function getLiffId(): string {
  return ((import.meta.env.VITE_LIFF_ID as string | undefined) ?? "").trim();
}

export function getAuthToken(): string | null {
  if (!initialized) return null;
  try {
    return liff.isLoggedIn() ? liff.getIDToken() : null;
  } catch {
    return null;
  }
}

export function findCategoryId(name: string, direction: "income" | "expense"): string | null {
  return cachedCategories.find((c) => c.name === name && c.kind === direction)?.id ?? null;
}

export async function initLiffAndHydrate(): Promise<void> {
  const liffId = getLiffId();
  if (!liffId || !getApiBaseUrl()) {
    demo.mode = "demo";
    return;
  }

  try {
    await liff.init({ liffId });
    initialized = true;

    if (!liff.isLoggedIn()) {
      if (liff.isInClient()) {
        liff.login();
        return;
      }
      // Outside LINE client and not signed in: stay cleanly in demo fallback mode.
      demo.mode = "demo";
      return;
    }

    const token = liff.getIDToken();
    if (!token) {
      demo.mode = "demo";
      return;
    }

    const data = await fetchBootstrapData(token);
    cachedCategories = data.categories;
    demo.mode = "live";
    demo.displayName = data.displayName;
    demo.accounts = data.accounts;
    demo.transactions = data.transactions;
    demo.pockets = data.pockets;
    demo.hideBalances = data.settings.hideBalances;
    demo.showDecimals = data.settings.showDecimals;
    if (data.settings.monthlyBudgetSatang > 0n) {
      demo.monthlyBudgetSatang = data.settings.monthlyBudgetSatang;
    }
  } catch {
    // Keep app usable in demo fallback mode when LIFF or API is unreachable during dev.
    demo.mode = "demo";
  }
}
