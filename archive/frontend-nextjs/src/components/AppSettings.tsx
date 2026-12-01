"use client";

import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from "react";
import { useLiff } from "@/components/LiffProvider";
import { getSettings, updateSettings } from "@/lib/api";
import { formatBahtForDisplay } from "@/lib/money";
import type { UserSettings } from "@/lib/types";

type SettingsState = {
  settings: UserSettings;
  status: "loading" | "ready" | "error";
  saving: boolean;
  error: string | null;
  reload: () => Promise<void>;
  save: (next: UserSettings) => Promise<boolean>;
};

const SettingsContext = createContext<SettingsState | null>(null);
const defaults: UserSettings = { hide_balances: false, show_decimals: true, goal: "0.00" };

export function AppSettingsProvider({ children }: { children: ReactNode }) {
  const { status: liffStatus, token } = useLiff();
  const [settings, setSettings] = useState(defaults);
  const [status, setStatus] = useState<SettingsState["status"]>("loading");
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const reload = useCallback(async () => {
    if (liffStatus !== "ready" || !token) return;
    setStatus("loading");
    try {
      setSettings(await getSettings(token));
      setError(null);
      setStatus("ready");
    } catch (e) {
      setError(e instanceof Error ? e.message : "โหลดการตั้งค่าไม่สำเร็จ");
      setStatus("error");
    }
  }, [liffStatus, token]);

  useEffect(() => {
    if (liffStatus === "ready") void Promise.resolve().then(reload);
    else if (liffStatus === "error") void Promise.resolve().then(() => setStatus("error"));
  }, [liffStatus, reload]);

  const save = useCallback(async (next: UserSettings) => {
    if (!token) return false;
    setSaving(true);
    setError(null);
    try {
      setSettings(await updateSettings(token, next));
      setStatus("ready");
      return true;
    } catch (e) {
      setError(e instanceof Error ? e.message : "บันทึกการตั้งค่าไม่สำเร็จ");
      return false;
    } finally {
      setSaving(false);
    }
  }, [token]);

  const value = useMemo(() => ({ settings, status, saving, error, reload, save }), [settings, status, saving, error, reload, save]);
  return <SettingsContext.Provider value={value}>{children}</SettingsContext.Provider>;
}

export function useAppSettings() {
  const value = useContext(SettingsContext);
  if (!value) throw new Error("useAppSettings ต้องอยู่ภายใน AppSettingsProvider");
  return value;
}

export function MoneyValue({ amount, className = "" }: { amount: string; className?: string }) {
  const { settings, status } = useAppSettings();
  if (settings.hide_balances || status !== "ready") {
    return <span className={className} aria-label="ซ่อนยอดเงิน">••••••</span>;
  }
  return <span className={className}>{formatBahtForDisplay(amount, settings.show_decimals)}</span>;
}
