"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";

const links = [
  { href: "/transactions", label: "รายการ" },
  { href: "/categories", label: "หมวดหมู่" },
];

export function NavBar() {
  const pathname = usePathname();

  return (
    <nav className="flex border-b">
      {links.map((link) => {
        const active = pathname.startsWith(link.href);
        return (
          <Link
            key={link.href}
            href={link.href}
            // padding แนวตั้งหนาพอให้กดง่ายด้วยนิ้วบนมือถือ (ขั้นต่ำ ~44px ตามหลัก touch target)
            className={`flex-1 text-center py-3 ${
              active ? "font-bold border-b-2 border-black" : "text-gray-500"
            }`}
          >
            {link.label}
          </Link>
        );
      })}
    </nav>
  );
}
