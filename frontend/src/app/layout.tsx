import type { Metadata } from "next";
import { Geist, Geist_Mono } from "next/font/google";
import { LiffProvider } from "@/components/LiffProvider";
import { NavBar } from "@/components/NavBar";
import "./globals.css";

const geistSans = Geist({
  variable: "--font-geist-sans",
  subsets: ["latin"],
});

const geistMono = Geist_Mono({
  variable: "--font-geist-mono",
  subsets: ["latin"],
});

export const metadata: Metadata = {
  title: "slipjot",
  description: "บันทึกรายรับรายจ่าย",
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  const liffId = process.env.NEXT_PUBLIC_LIFF_ID;
  if (!liffId) {
    // fail loudly ตั้งแต่ build/runtime แรก ดีกว่าปล่อยให้ liff.init(undefined) พังแบบงง ๆ ทีหลัง
    throw new Error("ต้องตั้งค่า NEXT_PUBLIC_LIFF_ID ใน .env.local");
  }
  return (
    <html
      lang="th"
      className={`${geistSans.variable} ${geistMono.variable} h-full antialiased`}
    >
      <body className="min-h-full flex flex-col">
        <LiffProvider liffId={liffId}>
          <NavBar />
          {children}
        </LiffProvider>
      </body>
    </html>
  );
}
