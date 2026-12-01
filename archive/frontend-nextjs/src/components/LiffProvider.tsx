"use client";

import { createContext, useContext, useEffect, useState, type ReactNode } from "react";
import liff from "@line/liff";

type LiffState =
  | { status: "loading"; token: null; error: null }
  | { status: "ready"; token: string; error: null }
  | { status: "error"; token: null; error: string };

const LiffContext = createContext<LiffState>({ status: "loading", token: null, error: null });

export function useLiff() {
  return useContext(LiffContext);
}

export function LiffProvider({ liffId, children }: { liffId: string; children: ReactNode }) {
  const [state, setState] = useState<LiffState>({ status: "loading", token: null, error: null });

  useEffect(() => {
    let cancelled = false;

    liff
      .init({ liffId })
      .then(() => {
        if (cancelled) return;
        if (!liff.isLoggedIn()) {
          // login() พาออกจากหน้าไปหน้า LINE login แล้วพากลับมาเอง ไม่ต้องรอ promise ที่นี่
          liff.login();
          return;
        }
        const token = liff.getIDToken();
        if (!token) {
          setState({ status: "error", token: null, error: "ไม่ได้รับ token จาก LINE" });
          return;
        }
        setState({ status: "ready", token, error: null });
      })
      .catch((err: unknown) => {
        if (cancelled) return;
        const message = err instanceof Error ? err.message : "เชื่อมต่อ LINE ไม่สำเร็จ";
        setState({ status: "error", token: null, error: message });
      });

    return () => {
      cancelled = true;
    };
  }, [liffId]);

  return <LiffContext.Provider value={state}>{children}</LiffContext.Provider>;
}
