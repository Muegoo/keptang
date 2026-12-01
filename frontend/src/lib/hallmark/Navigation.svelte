<script lang="ts">
  import Icon from "#lib/Icon.svelte";
  let { href, currentPath, theme, onTheme, onAdd, pendingSlipCount, onNavigate }: { href: (path: string) => string; currentPath: string; theme: "light" | "dark"; onTheme: (theme: "light" | "dark") => void; onAdd: () => void; pendingSlipCount: number; onNavigate: (path: string) => void } = $props();
  const links = [{ path: "/", label: "ภาพรวม" }, { path: "/pockets", label: "เงินเก็บ" }, { path: "/summary", label: "สรุป" }, { path: "/settings", label: "ตั้งค่า" }];
</script>
<header class="hm-header"><div class="hm-header-inner">
  <a class="hm-brand" href={href("/")} aria-label="Keptang หน้าหลัก"><svg width="28" height="28" viewBox="0 0 24 24" fill="none" aria-hidden="true"><path d="M5 5v14M5.5 12.5 17 5M10 9.5 19 19" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"/><circle cx="18.2" cy="5.8" r="2.3" fill="currentColor"/></svg><span>keptang</span></a>
  <nav class="hm-nav" aria-label="เมนูหลัก">{#each links as link}<a href={href(link.path)} onclick={() => onNavigate(link.path)} aria-current={currentPath === link.path ? "page" : undefined}>{link.label}</a>{/each}</nav>
  <span class="hm-sample">ข้อมูลตัวอย่าง</span><button class="hm-theme-toggle" type="button" aria-label={theme === "light" ? "เปลี่ยนเป็นธีมมืด" : "เปลี่ยนเป็นธีมสว่าง"} onclick={() => onTheme(theme === "light" ? "dark" : "light")}><Icon name={theme === "light" ? "moon" : "sun"} /></button>
  <button class="hm-add" type="button" onclick={() => onAdd()}>บันทึกรายการ{#if pendingSlipCount} ({pendingSlipCount}){/if}</button>
</div></header>
<nav class="hm-mobile-nav" aria-label="เมนูหลักบนมือถือ">{#each links as link}<a href={href(link.path)} onclick={() => onNavigate(link.path)} aria-current={currentPath === link.path ? "page" : undefined}>{link.label}</a>{/each}<button class="hm-add" type="button" onclick={() => onAdd()}>เพิ่มรายการ</button></nav>
