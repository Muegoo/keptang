<script lang="ts">
  import { onMount, type Snippet } from "svelte";
  import AppShell from "#lib/AppShell.svelte";
  import "#lib/app.css";
  import "#lib/keptang.css";
  import "#lib/unslop.css";
  import { demo } from "#lib/demo.svelte";
  import { initLiffAndHydrate } from "#lib/liff";

  let { children }: { children: Snippet } = $props();

  onMount(() => {
    try {
      const stored = localStorage.getItem("keptang-pocket-theme");
      if (stored === "dark") demo.theme = "dark";
      const storedEngine = localStorage.getItem("keptang-slip-engine");
      if (storedEngine === "ai" || storedEngine === "ocr") demo.slipEngine = storedEngine;
    } catch {}
    document.documentElement.dataset.theme = demo.theme;
    document.querySelector('meta[name="theme-color"]')?.setAttribute("content", demo.theme === "dark" ? "#191f2b" : "#e6edf5");
    void initLiffAndHydrate();
  });
</script>

<svelte:head>
  <title>Keptang — Pocket Calendar</title>
  <meta name="description" content="ปฏิทินรายจ่ายและเป้าหมายเงินเก็บ ข้อมูลตัวอย่าง" />
</svelte:head>

<AppShell>
  {@render children()}
</AppShell>
