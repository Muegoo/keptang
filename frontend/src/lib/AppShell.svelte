<script lang="ts">
  import { validateForm } from "#lib/form-validation";
  import { page } from "$app/state";
  import { afterNavigate, goto } from "$app/navigation";
  import { onDestroy, onMount, setContext } from "svelte";
  import { fade } from "svelte/transition";
  import Icon from "#lib/Icon.svelte";
  import CustomSelect from "#lib/CustomSelect.svelte";
  import DatePicker from "#lib/DatePicker.svelte";
  import { addDemoTransaction, demo, getBalance } from "#lib/demo.svelte";
  import { apiCreateTransaction } from "#lib/api";
  import { findCategoryId, getAuthToken } from "#lib/liff";
  import SlipComposer from "#lib/SlipComposer.svelte";
  import { slipImports } from "#lib/slip-imports.svelte";
  import { dayKey, formatMoney, monthKey, parseBaht, transactionCategories, type DemoTransaction, type Direction } from "#lib/model";

  let { children } = $props();
  let dialog: HTMLDialogElement;
  let trigger = $state<HTMLButtonElement>();
  let slipTabButton: HTMLButtonElement;
  let manualTabButton: HTMLButtonElement;
  let direction = $state<Direction>("expense");
  let amount = $state("");
  let merchant = $state("");
  let category = $state<string>(transactionCategories.expense[0]);
  let date = $state(demo.today);
  let accountId = $state(demo.accounts[0]?.id ?? "");
  let toAccountId = $state(demo.accounts[1]?.id ?? demo.accounts[0]?.id ?? "");
  let composerTab = $state<"slip" | "manual">("manual");
  let error = $state("");
  let notice = $state("");
  let noticeTimer: ReturnType<typeof setTimeout> | undefined;
  let noticeId = $state(0);
  let noticeRemaining = 4500;
  let noticeStarted = 0;
  let noticeHovered = false;
  let noticeFocused = false;
  let noticeOrigin: HTMLElement | null = null;
  let pendingSlipCount = $derived(slipImports.state.items.filter((item) => ["queued", "reading", "needs_review", "error"].includes(item.status)).length);
  let currentPath = $derived(page.url.pathname);
  function href(path: string) {
    return path;
  }
  let replay = $state(0);
  afterNavigate(({ from, to }) => { if (!from?.url || from.url.pathname !== to?.url?.pathname) replay += 1; });
  function replayActive(path: string) { if (currentPath === path) replay += 1; }
  setContext("motion", { get replay() { return replay; } });
  let title = $derived(currentPath === "/" ? "ภาพรวม" : currentPath.startsWith("/pockets") ? "เงินเก็บ" : currentPath.startsWith("/summary") ? "สรุปการเงิน" : "ตั้งค่า");

  const navItems = [
    { href: "/", label: "ภาพรวม", icon: "home" },
    { href: "/summary", label: "สรุป", icon: "chart" },
    { href: "/pockets", label: "เป้าหมาย", icon: "wallet" },
    { href: "/settings", label: "ตั้งค่า", icon: "settings" },
  ];

  onMount(() => {
    document.documentElement.dataset.theme = demo.theme;
    document.querySelector('meta[name="theme-color"]')?.setAttribute("content", demo.theme === "dark" ? "#191f2b" : "#e6edf5");
  });

  function setTheme(theme: "light" | "dark") {
    demo.theme = theme;
    document.documentElement.dataset.theme = theme;
    document.querySelector('meta[name="theme-color"]')?.setAttribute("content", theme === "dark" ? "#191f2b" : "#e6edf5");
    try { localStorage.setItem("keptang-pocket-theme", theme); } catch { }
  }

  function composerClosed() {
    trigger?.focus();
  }

  function openComposer(kind: Direction = "expense") {
    composerTab = "manual";
    direction = kind;
    amount = "";
    merchant = "";
    category = kind === "income" ? transactionCategories.income[0] : transactionCategories.expense[0];
    date = demo.today;
    accountId = demo.accounts[0]?.id ?? "";
    toAccountId = demo.accounts[1]?.id ?? demo.accounts[0]?.id ?? "";
    error = "";
    trigger = document.activeElement instanceof HTMLButtonElement ? document.activeElement : trigger;
    dialog.showModal();
  }

  function closeComposer() {
    dialog.close();
  }

  function handleComposerTabKey(event: KeyboardEvent) {
    if (!["ArrowLeft", "ArrowRight", "Home", "End"].includes(event.key)) return;
    event.preventDefault();
    composerTab = event.key === "Home" ? "slip" : event.key === "End" ? "manual" : composerTab === "slip" ? "manual" : "slip";
    (composerTab === "slip" ? slipTabButton : manualTabButton).focus();
  }

  function submitted(event: SubmitEvent) {
    event.preventDefault();
    error = "";
    const amountSatang = parseBaht(amount);
    if (amountSatang === null || amountSatang <= 0n) {
      error = "ใส่จำนวนเงินมากกว่า 0 และใช้ทศนิยมได้ไม่เกิน 2 ตำแหน่ง";
      return;
    }
    const parsedDate = new Date(`${date}T12:00:00`);
    if (!date || Number.isNaN(parsedDate.getTime()) || dayKey(parsedDate) !== date) {
      error = "เลือกวันที่ที่ถูกต้อง";
      return;
    }
    if (direction !== "transfer" && merchant.trim() === "") {
      error = "ใส่ชื่อรายการหรือร้านค้า";
      return;
    }
    if (direction === "transfer" && accountId === toAccountId) {
      error = "เลือกบัญชีต้นทางและปลายทางคนละบัญชี";
      return;
    }
    if ((direction === "expense" || direction === "transfer") && getBalance(accountId) < amountSatang) {
      error = "ยอดเงินในบัญชีต้นทางไม่พอ";
      return;
    }

    const item: DemoTransaction = {
      id: `demo-${Date.now()}-${Math.random().toString(36).slice(2, 7)}`,
      date,
      amountSatang,
      direction,
      category: direction === "transfer" ? "ย้ายเงิน" : category,
      merchant: merchant.trim() || "ย้ายเงินระหว่างบัญชี",
      accountId,
      source: "manual",
      ...(direction === "transfer" ? { toAccountId } : {}),
    };
    addDemoTransaction(item);
    if (demo.mode === "live") {
      const token = getAuthToken();
      if (token) {
        const catId = direction === "transfer" ? null : findCategoryId(category, direction);
        void apiCreateTransaction(token, item, catId).then((created) => {
          const target = demo.transactions.find((t) => t.id === item.id);
          if (target) target.id = created.id;
        }).catch(() => {
          showNotice("บันทึกขึ้นเซิร์ฟเวอร์ไม่สำเร็จ (เก็บไว้ในหน้านี้ชั่วคราว)");
        });
      }
    }
    demo.selectedDate = date;
    demo.selectedMonth = monthKey(parsedDate);
    closeComposer();
    showNotice(demo.mode === "live"
      ? (direction === "transfer" ? "บันทึกการโอนแล้ว" : "บันทึกรายการแล้ว")
      : (direction === "transfer" ? "บันทึกการโอนในข้อมูลตัวอย่างแล้ว" : "เพิ่มรายการในข้อมูลตัวอย่างแล้ว"));
    if (currentPath === "/summary") void goto(href(`/summary?month=${demo.selectedMonth}`));
  }

  function scheduleNotice() {
    clearTimeout(noticeTimer);
    noticeTimer = undefined;
    if (!notice || noticeHovered || noticeFocused) return;
    noticeStarted = Date.now();
    noticeTimer = setTimeout(() => { notice = ""; noticeTimer = undefined; }, noticeRemaining);
  }

  function pauseNotice() {
    if (!noticeTimer) return;
    clearTimeout(noticeTimer);
    noticeRemaining = Math.max(0, noticeRemaining - (Date.now() - noticeStarted));
    noticeTimer = undefined;
  }

  function showNotice(message: string) {
    if (document.activeElement instanceof HTMLElement && !document.activeElement.closest(".shell-toast")) noticeOrigin = document.activeElement;
    clearTimeout(noticeTimer);
    notice = message;
    noticeId += 1;
    noticeRemaining = 4500;
    scheduleNotice();
  }

  function dismissNotice() {
    const returnFocus = noticeFocused ? (noticeOrigin?.isConnected ? noticeOrigin : document.querySelector<HTMLElement>(".recipient-add")) : null;
    clearTimeout(noticeTimer);
    notice = "";
    noticeTimer = undefined;
    noticeHovered = false;
    noticeFocused = false;
    returnFocus?.focus();
  }

  onDestroy(() => { clearTimeout(noticeTimer); slipImports.destroy(); });

  setContext("shell", { openComposer, closeComposer, setTheme, showNotice, href });
</script>

<div class="app-shell unslop-theme">
  <header class="app-header">
    <a class="brand-name" href={href("/")}>Keptang</a>
    <div class="header-center">{#if demo.mode === "demo"}<span class="sample-badge">ข้อมูลตัวอย่าง</span>{:else if demo.displayName}<span class="sample-badge">{demo.displayName}</span>{/if}<button class="icon-button" type="button" aria-label={demo.theme === "light" ? "เปลี่ยนเป็นธีมมืด" : "เปลี่ยนเป็นธีมสว่าง"} onclick={() => setTheme(demo.theme === "light" ? "dark" : "light")}><Icon name={demo.theme === "light" ? "moon" : "sun"} /></button></div>
  </header>
  <nav class="floating-nav" aria-label="เมนูหลัก">
    {#each navItems as item, index}{#if index === 2}<button class="nav-add" type="button" bind:this={trigger} aria-label={pendingSlipCount ? `เพิ่มรายการ (${pendingSlipCount} รายการรอตรวจ)` : "เพิ่มรายการ"} onclick={() => openComposer("expense")}><Icon name="plus" size={24} strokeWidth={2.1} />{#if pendingSlipCount > 0}<span class="nav-queue-count" aria-hidden="true">{pendingSlipCount}</span>{/if}</button>{/if}<a class="nav-link" href={href(item.href)} onclick={() => replayActive(item.href)} aria-current={(item.href === "/" ? currentPath === "/" : item.href === "/summary" ? currentPath.startsWith("/summary") || currentPath.startsWith("/transactions") : currentPath.startsWith(item.href)) ? "page" : undefined}><Icon name={item.icon} /><span>{item.label}</span></a>{/each}
  </nav>

  <main class="main-content">
    {@render children()}
  </main>

  <dialog class="sheet" class:wide={composerTab === "slip"} bind:this={dialog} onclose={composerClosed} aria-labelledby="composer-title">
    <div class="dialog-head">
      <div><h2 id="composer-title">เพิ่มรายการ</h2><p class="small muted" style="margin-top:4px">รายการการเงินทั้งหมดเป็นข้อมูลตัวอย่างในหน้านี้</p></div>
      <button class="icon-button" type="button" aria-label="ปิด" onclick={closeComposer}><Icon name="close" /></button>
    </div>
    <div class="composer-tabs" role="tablist" aria-label="วิธีเพิ่มรายการ">
      <button bind:this={slipTabButton} id="tab-slip" role="tab" type="button" tabindex={composerTab === "slip" ? 0 : -1} aria-selected={composerTab === "slip"} aria-controls="panel-slip" onclick={() => composerTab = "slip"} onkeydown={handleComposerTabKey}>จากสลิป</button>
      <button bind:this={manualTabButton} id="tab-manual" role="tab" type="button" tabindex={composerTab === "manual" ? 0 : -1} aria-selected={composerTab === "manual"} aria-controls="panel-manual" onclick={() => composerTab = "manual"} onkeydown={handleComposerTabKey}>กรอกเอง</button>
    </div>
    <div id="panel-slip" role="tabpanel" aria-labelledby="tab-slip" hidden={composerTab !== "slip"}><SlipComposer /></div>
    <div id="panel-manual" role="tabpanel" aria-labelledby="tab-manual" hidden={composerTab !== "manual"}>
      <form use:validateForm onsubmit={submitted}>
        <div class="direction-switch" role="group" aria-label="ประเภทรายการ">
          <button type="button" aria-pressed={direction === "expense"} onclick={() => { direction = "expense"; category = "อาหาร"; }}>รายจ่าย</button>
          <button type="button" aria-pressed={direction === "income"} onclick={() => { direction = "income"; category = "เงินเดือน"; }}>รายรับ</button>
          <button type="button" aria-pressed={direction === "transfer"} onclick={() => { direction = "transfer"; category = "ย้ายเงิน"; }}>โอนเงิน</button>
        </div>
        <div class="form-grid" style="margin-top:16px">
          <label class="field-label wide">จำนวนเงิน (บาท)<input class="field numeric" inputmode="decimal" autocomplete="off" placeholder="0.00" bind:value={amount} required aria-describedby={error ? "composer-error" : undefined} /></label>
          {#if direction !== "transfer"}
            <label class="field-label">{direction === "income" ? "ที่มาของรายรับ" : "ร้านค้าหรือรายการ"}<input class="field" bind:value={merchant} maxlength="80" placeholder="เช่น เงินเดือน" required /></label>
            <div class="field-label">หมวดหมู่<CustomSelect ariaLabel="หมวดหมู่" bind:value={category} options={(direction === "income" ? transactionCategories.income : transactionCategories.expense).map(value => ({value, label:value}))} /></div>
          {:else}
            <div class="field-label">จาก<CustomSelect ariaLabel="จาก" bind:value={accountId} options={demo.accounts.map(account => ({value:account.id, label:account.name + (demo.hideBalances ? " · ซ่อนยอดเงิน" : " · " + formatMoney(getBalance(account.id), demo.showDecimals))}))} /></div>
            <div class="field-label">ไปยัง<CustomSelect ariaLabel="ไปยัง" bind:value={toAccountId} options={demo.accounts.map(account => ({value:account.id, label:account.name}))} /></div>
          {/if}
          {#if direction !== "transfer"}
            <div class="field-label">บัญชี<CustomSelect ariaLabel="บัญชี" bind:value={accountId} options={demo.accounts.map(account => ({value:account.id, label:account.name}))} /></div>
            <div class="field-label">วันที่<DatePicker ariaLabel="วันที่" bind:value={date} /></div>
          {:else}
            <div class="field-label wide">วันที่<DatePicker ariaLabel="วันที่" bind:value={date} /></div>
          {/if}
          {#if error}<p id="composer-error" class="field-error wide" role="alert">{error}</p>{/if}
          <div class="wide manual-actions"><button class="action-button" type="button" onclick={closeComposer}>ยกเลิก</button><button class="action-button primary" type="submit"><Icon name="check" size={17} />บันทึกตัวอย่าง</button></div>
        </div>
      </form>
    </div>
  </dialog>
  <div class="sr-only" role="status" aria-live="polite" aria-atomic="true">{#key noticeId}{notice}{/key}</div>
  {#if notice}<div class="shell-toast" role="group" aria-label="การแจ้งเตือน" transition:fade={{ duration: 180 }} onmouseenter={() => { noticeHovered = true; pauseNotice(); }} onmouseleave={() => { noticeHovered = false; scheduleNotice(); }} onfocusin={() => { noticeFocused = true; pauseNotice(); }} onfocusout={(event) => { if (!event.currentTarget.contains(event.relatedTarget as Node | null)) { noticeFocused = false; scheduleNotice(); } }}><Icon name="check" size={20} /><span>{notice}</span><button type="button" aria-label="ปิดการแจ้งเตือน" onclick={dismissNotice}><Icon name="close" size={18} /></button></div>{/if}
</div>

<style>
  .shell-toast{position:fixed;z-index:60;top:24px;right:24px;width:min(420px,calc(100% - 24px));display:flex;align-items:center;gap:10px;padding:8px 8px 8px 16px;border:1px solid var(--rule);border-radius:16px;background:var(--surface);color:var(--ink);box-shadow:0 8px 24px rgb(15 23 42 / 18%);font-size:14px;line-height:1.5;animation:notice-enter 180ms ease-out}.shell-toast>span{flex:1;min-width:0;overflow-wrap:anywhere}.shell-toast :global(> svg){flex:none;color:var(--blue-strong)}.shell-toast button{width:44px;height:44px;display:grid;place-items:center;flex:none;border:0;border-radius:12px;background:transparent;color:inherit}.shell-toast button:hover{background:var(--ground)}
  @keyframes notice-enter{from{translate:0 -8px}to{translate:0 0}}
  @media(max-width:560px){.shell-toast{top:calc(12px + env(safe-area-inset-top));left:12px;right:12px;width:auto;max-width:420px;margin-inline:auto}}
  @media(prefers-reduced-motion:reduce){.shell-toast{animation:none}}
  .composer-tabs{display:grid;grid-template-columns:1fr 1fr;gap:5px;margin:0 0 16px;padding:4px;border:1px solid var(--rule);border-radius:14px;background:var(--ground)}
  .composer-tabs button{min-height:44px;border:0;border-radius:10px;background:transparent;color:var(--muted);font-size:12px;font-weight:720;transition:background-color var(--motion-control) var(--motion-ease-standard),color var(--motion-control) var(--motion-ease-standard),box-shadow var(--motion-control) var(--motion-ease-standard)}
  .composer-tabs button[aria-selected="true"]{background:var(--surface);color:var(--blue-strong);box-shadow:0 2px 8px rgb(15 23 42 / 8%)}
  .manual-actions{display:flex;justify-content:flex-end;gap:9px;margin-top:3px}
</style>
