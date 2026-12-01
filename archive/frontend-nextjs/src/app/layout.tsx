import type { Metadata } from "next";
import type { ReactNode } from "react";
import { AppSettingsProvider } from "@/components/AppSettings";
import { LiffProvider } from "@/components/LiffProvider";
import { NavBar } from "@/components/NavBar";
import "./globals.css";

export const metadata: Metadata = {
  title: "keptang",
  description: "บันทึกรายรับรายจ่าย",
};

export default function RootLayout({ children }: { children: ReactNode }) {
  const liffId = process.env.NEXT_PUBLIC_LIFF_ID;
  if (!liffId) {
    // fail loudly ตั้งแต่ build/runtime แรก ดีกว่าปล่อยให้ liff.init(undefined) พังแบบงง ๆ ทีหลัง
    throw new Error("ต้องตั้งค่า NEXT_PUBLIC_LIFF_ID ใน .env.local");
  }
  return (
    <html lang="th" className="h-full antialiased">
      <body className="min-h-full flex flex-col">
        <LiffProvider liffId={liffId}>
          <AppSettingsProvider>
            <NavBar>{children}</NavBar>
          </AppSettingsProvider>
        </LiffProvider>
      </body>
    </html>
  );
}
