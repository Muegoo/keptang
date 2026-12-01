"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import type { ReactNode } from "react";
import { Icon, type IconName } from "@/components/Icon";
import { useAppSettings } from "@/components/AppSettings";

const links: { href: string; label: string; icon: IconName }[] = [
  { href: "/", label: "ภาพรวม", icon: "overview" },
  { href: "/transactions", label: "รายการ", icon: "transactions" },
  { href: "/savings", label: "เงินเก็บ", icon: "savings" },
  { href: "/settings", label: "ตั้งค่า", icon: "settings" },
];

function activePath(pathname: string, href: string) {
  if (href === "/") return pathname === "/";
  if (href === "/settings") return pathname.startsWith("/settings") || pathname === "/categories";
  return pathname === href || pathname.startsWith(`${href}/`);
}

function pageTitle(pathname: string) {
  if (pathname === "/") return "ภาพรวม";
  if (pathname === "/transactions/new") return "เพิ่มรายการ";
  if (pathname.includes("/edit")) return "แก้ไขรายการ";
  if (pathname === "/transactions") return "รายการ";
  if (pathname === "/savings") return "เงินเก็บและสินทรัพย์";
  if (pathname === "/categories") return "หมวดหมู่";
  return "ตั้งค่า";
}

export function NavBar({ children }: { children: ReactNode }) {
  const pathname = usePathname();
  const { settings, status, saving, error, reload, save } = useAppSettings();
  const title = pageTitle(pathname);
  const date = new Intl.DateTimeFormat("th-TH", {
    day: "numeric",
    month: "short",
    year: "2-digit",
  }).format(new Date());

  async function toggleBalances() {
    if (status !== "ready" || saving) return;
    await save({ ...settings, hide_balances: !settings.hide_balances });
  }

  const navigation = links.map((link) => (
    <Link
      key={link.href}
      href={link.href}
      aria-current={activePath(pathname, link.href) ? "page" : undefined}
      className="nav-link"
    >
      <Icon name={link.icon} />
      <span>{link.label}</span>
    </Link>
  ));

  return (
    <div className="app-shell">
      <aside className="side-rail" aria-label="เมนูหลัก">
        <Link className="brand" href="/" aria-label="keptang ภาพรวม">
          keptang<span className="brand-dot">.</span>
        </Link>
        <nav className="side-nav">{navigation}</nav>
        <Link className="rail-add primary-button" href="/transactions/new">
          <Icon name="plus" size={19} /> เพิ่มสลิป
        </Link>
        <div className="rail-foot">บันทึกตามรายการจริง</div>
      </aside>

      <div className="workspace">
        <header className="mobile-head">
          <Link className="brand brand-mobile" href="/" aria-label="keptang ภาพรวม">
            keptang<span className="brand-dot">.</span>
          </Link>
          <button
            className="icon-button visibility-toggle"
            type="button"
            onClick={toggleBalances}
            disabled={status !== "ready" || saving}
            aria-label={settings.hide_balances ? "แสดงยอดเงิน" : "ซ่อนยอดเงิน"}
            title={settings.hide_balances ? "แสดงยอดเงิน" : "ซ่อนยอดเงิน"}
          >
            <Icon name={settings.hide_balances ? "eye" : "eye-off"} />
          </button>
        </header>

        <header className="topbar">
          <div className="page-heading">
            <h1 id="page-title">{title}</h1>
            <time className="page-date" dateTime={new Date().toISOString().slice(0, 10)}>{date}</time>
          </div>
          <div className="top-actions">
            <button
              className="icon-button desktop-visibility"
              type="button"
              onClick={toggleBalances}
              disabled={status !== "ready" || saving}
              aria-label={settings.hide_balances ? "แสดงยอดเงิน" : "ซ่อนยอดเงิน"}
              title={settings.hide_balances ? "แสดงยอดเงิน" : "ซ่อนยอดเงิน"}
            >
              <Icon name={settings.hide_balances ? "eye" : "eye-off"} />
            </button>
            <Link className="primary-button desktop-add" href="/transactions/new">
              <Icon name="plus" size={19} /> เพิ่มสลิป
            </Link>
          </div>
        </header>

        {status === "error" && error && (
          <div className="settings-alert" role="alert">
            <span>โหลดการตั้งค่าความเป็นส่วนตัวไม่สำเร็จ: {error}</span>
            <button type="button" className="text-button" onClick={() => void reload()}>ลองใหม่</button>
          </div>
        )}
        <main id="view" tabIndex={-1} aria-labelledby="page-title">{children}</main>
      </div>

      <nav className="mobile-nav" aria-label="เมนูหลักบนมือถือ">
        <Link href="/" aria-current={activePath(pathname, "/") ? "page" : undefined}>
          <Icon name="overview" /><span>ภาพรวม</span>
        </Link>
        <Link href="/transactions" aria-current={activePath(pathname, "/transactions") ? "page" : undefined}>
          <Icon name="transactions" /><span>รายการ</span>
        </Link>
        <Link className="mobile-add" href="/transactions/new" aria-label="เพิ่มสลิป">
          <span className="mobile-add-mark"><Icon name="plus" size={23} /></span><span>เพิ่มสลิป</span>
        </Link>
        <Link href="/savings" aria-current={activePath(pathname, "/savings") ? "page" : undefined}>
          <Icon name="savings" /><span>เงินเก็บ</span>
        </Link>
        <Link href="/settings" aria-current={activePath(pathname, "/settings") ? "page" : undefined}>
          <Icon name="settings" /><span>ตั้งค่า</span>
        </Link>
      </nav>
    </div>
  );
}
