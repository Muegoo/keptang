<script lang="ts">
  import { goto } from "$app/navigation";
  import { getContext, onMount } from "svelte";
  import { demo, getDayTransactions, getDayOfWeekExpenses, getDayExpense, getMonthTotals, getTotalBalance, getBalance, getRecentTransactions } from "#lib/demo.svelte";
  import { canSelectCalendarDate, dayKey, dateFromKey, formatMoney, monthLabel, percent, weekDays } from "#lib/model";
  import AnimatedMoney from "#lib/AnimatedMoney.svelte";
  import AnimatedValue from "#lib/AnimatedValue.svelte";
  import Icon from "#lib/Icon.svelte";
  import CalendarPanel from "#lib/CalendarPanel.svelte";

  const shell = getContext<{ openComposer: (direction?: "income" | "expense" | "transfer") => void; href: (path: string) => string }>("shell");
  const motion = getContext<{ readonly replay: number }>("motion");
  let dayDialog: HTMLDialogElement;
  let dayTrigger: HTMLElement | null = null;
  function openDay() { dayTrigger = document.activeElement instanceof HTMLElement ? document.activeElement : null; dayDialog.showModal(); }
  function viewDay(id: string) { dayDialog.close(); void goto(shell.href(`/transactions/${encodeURIComponent(id)}`)); }
  function accountName(id: string | undefined) { return demo.accounts.find(a => a.id === id)?.name ?? "ไม่พบบัญชี"; }
  function dayTotal(direction: "income" | "expense" | "transfer") { return daily.reduce((sum, row) => sum + (row.direction === direction ? row.amountSatang : 0n), 0n); }
  let totals = $derived(getMonthTotals(demo.selectedMonth));
  let reducedMotion = $state(false);

  onMount(() => {
    const query = window.matchMedia("(prefers-reduced-motion: reduce)");
    const update = () => reducedMotion = query.matches;
    update();
    query.addEventListener("change", update);
    return () => query.removeEventListener("change", update);
  });
  let budgetLeft = $derived(demo.monthlyBudgetSatang - totals.expense);
  let budgetUsed = $derived(percent(totals.expense, demo.monthlyBudgetSatang));
  let daily = $derived(getDayTransactions(demo.selectedDate));
  let recent = $derived(getRecentTransactions(7));
  let dailyExpense = $derived(getDayExpense(demo.selectedDate));
  let selectedWeek = $derived(weekDays(dateFromKey(demo.selectedDate)));
  let weekKeys = $derived(selectedWeek.map((day) => day.getFullYear() + "-" + String(day.getMonth() + 1).padStart(2, "0") + "-" + String(day.getDate()).padStart(2, "0")));
  let weeklyExpense = $derived(getDayOfWeekExpenses(weekKeys));
  let weekMax = $derived(weeklyExpense.reduce((max, value) => value > max ? value : max, 1n));
  let weekday = $derived(new Intl.DateTimeFormat("th-TH", { weekday: "long", day: "numeric", month: "long" }).format(dateFromKey(demo.selectedDate)));
  const labels = ["จ", "อ", "พ", "พฤ", "ศ", "ส", "อา"];
  const pocketTotal = $derived(demo.pockets.reduce((total, pocket) => total + pocket.savedSatang, 0n));
  const pocketTarget = $derived(demo.pockets.reduce((total, pocket) => total + pocket.targetSatang, 0n));
  const pocketPercent = $derived(percent(pocketTotal, pocketTarget));

  function selectWeekDay(day: Date) {
    const key = day.getFullYear() + "-" + String(day.getMonth() + 1).padStart(2, "0") + "-" + String(day.getDate()).padStart(2, "0");
    if (!canSelectCalendarDate(key, demo.today)) return;
    demo.selectedDate = key;
    demo.selectedMonth = key.slice(0, 7);
    openDay();
  }

  function amountLabel(direction: string, amount: bigint) {
    if (direction === "income") return "+" + formatMoney(amount, demo.showDecimals);
    if (direction === "expense") return "−" + formatMoney(amount, demo.showDecimals);
    return formatMoney(amount, demo.showDecimals);
  }

  function recentDateLabel(key: string) {
    const today = dateFromKey(demo.today);
    const yesterday = dayKey(new Date(today.getFullYear(), today.getMonth(), today.getDate() - 1, 12));
    if (key === demo.today) return "วันนี้";
    if (key === yesterday) return "เมื่อวาน";
    return new Intl.DateTimeFormat("th-TH", { day: "numeric", month: "long", year: "numeric" }).format(dateFromKey(key));
  }
</script>

<div class="overview-page">
<section class="b-overview-first" aria-label="งบและปฏิทินรายจ่าย">
  <div class="b-statement-summary"><div class="b-statement-heading"><h1>ภาพรวม</h1><span>{monthLabel(demo.selectedMonth)}</span></div>
  <div class="b-metrics"><div><span>งบคงเหลือ</span><strong><AnimatedMoney amount={budgetLeft} decimals={demo.showDecimals} hidden={demo.hideBalances} /></strong></div><div><span>รายจ่าย</span><strong><AnimatedMoney amount={totals.expense} decimals={demo.showDecimals} hidden={demo.hideBalances} /></strong></div></div>
  <AnimatedValue value={budgetUsed}>{#snippet children(displayed)}<div class="b-budget"><div><span>ใช้ไปจากงบ <AnimatedMoney amount={demo.monthlyBudgetSatang} decimals={demo.showDecimals} hidden={demo.hideBalances} /></span><span>{demo.hideBalances ? "ซ่อนยอด" : `${Math.min(100, Math.round(displayed))}%`}</span></div><div class="b-budget-track"><span style:transform={`scaleX(${Math.max(0, Math.min(100, displayed)) / 100})`}></span></div></div>{/snippet}</AnimatedValue>
  </div>
  <div class="b-statement-calendar"><CalendarPanel onSelect={openDay} /></div>
  <div class="b-statement-accounts">    <section class="balance-hero" aria-labelledby="balance-title">
      <div class="hero-top"><div><h2 class="hero-label" id="balance-title">ยอดเงินรวมตอนนี้</h2><span class="hero-help">เงินสดและเงินฝาก ข้อมูลตัวอย่าง</span></div></div>
      <div class="hero-balance"><AnimatedMoney amount={getTotalBalance()} decimals={demo.showDecimals} hidden={demo.hideBalances} /></div>
      <div class="hero-account-row">{#each demo.accounts as account}<span>{account.name}</span><strong><AnimatedMoney amount={getBalance(account.id)} decimals={demo.showDecimals} hidden={demo.hideBalances} /></strong>{/each}</div>
      <div class="hero-actions"><button class="hero-action" type="button" onclick={() => shell.openComposer("expense")}><Icon name="expense" size={20} strokeWidth={2.1} /><span>รายจ่าย</span></button><button class="hero-action" type="button" onclick={() => shell.openComposer("transfer")}><Icon name="transfer" size={20} strokeWidth={2.1} /><span>โอนเงิน</span></button><a class="hero-action" href={shell.href("/summary")}><Icon name="chart" size={20} strokeWidth={2.1} /><span>สรุป</span></a></div>
    </section>
</div>
</section>
<dialog class="b-day-sheet" bind:this={dayDialog} onclose={() => dayTrigger?.focus()} aria-labelledby="b-day-title"><div class="b-sheet-head"><h2 id="b-day-title">{weekday}</h2><button type="button" class="icon-button" aria-label="ปิด" onclick={() => dayDialog.close()}><Icon name="close" /></button></div><div class="b-day-totals">{#each ([['income','รายรับ'],['expense','รายจ่าย'],['transfer','โอนเงิน']] as const) as [kind,label]}<div><span>{label}</span><strong>{demo.hideBalances ? "••••••" : formatMoney(dayTotal(kind), demo.showDecimals)}</strong></div>{/each}</div>{#each daily as tx (tx.id)}<button type="button" class="b-day-row" onclick={() => viewDay(tx.id)}><span class="b-day-icon"><Icon name={tx.direction === "income" ? "income" : tx.direction === "transfer" ? "transfer" : "expense"} size={22} strokeWidth={2.1} /></span><span><strong>{tx.merchant}</strong><small>{tx.direction === "transfer" ? `โอนจาก ${accountName(tx.accountId)} ไป ${accountName(tx.toAccountId)}` : `${tx.category} ${accountName(tx.accountId)}`}</small><small>{tx.source === "document" ? "จากสลิป" : tx.source === "manual" ? "กรอกเอง" : "ข้อมูลตัวอย่าง"}</small></span><strong>{demo.hideBalances ? "••••••" : amountLabel(tx.direction, tx.amountSatang)}</strong><Icon name="right" /></button>{:else}<p>ไม่มีรายการในวันนี้</p><button type="button" class="action-button" onclick={() => { dayDialog.close(); shell.openComposer("expense"); }}>เพิ่มรายการ</button>{/each}</dialog>
<section class="home-grid" aria-label="ภาพรวมการเงิน">
  <div class="calendar-column">
    <section class="section week-section" aria-labelledby="week-title">
      <div class="section-heading"><div><h2 id="week-title">รายจ่ายประจำสัปดาห์</h2><p class="small muted" style="margin-top:4px">เลือกแท่งเพื่อเปิดดูวันนั้น</p></div><span class="week-total numeric"><AnimatedMoney amount={weeklyExpense.reduce((a, b) => a + b, 0n)} decimals={demo.showDecimals} hidden={demo.hideBalances} /></span></div>
      <div class="week-chart" role="group" aria-label="กราฟรายจ่ายรายวันของสัปดาห์">
        {#each selectedWeek as day, i}
          {@const key = weekKeys[i]}
          {@const value = weeklyExpense[i]}
          {@const height = value > 0n ? Math.max(8, Number(value * 100n / weekMax)) : 0}
          <AnimatedValue value={height}>{#snippet children(displayed)}
          <button class:active={key === demo.selectedDate && canSelectCalendarDate(key, demo.today)} class="bar-item" type="button" disabled={!canSelectCalendarDate(key, demo.today)} aria-label={labels[i] + " " + day.getDate() + " มีรายจ่าย " + (demo.hideBalances ? "ซ่อนยอดเงิน" : formatMoney(value, demo.showDecimals))} title={demo.hideBalances ? labels[i] + " · ซ่อนยอดเงิน" : labels[i] + " · " + formatMoney(value, demo.showDecimals)} aria-pressed={key === demo.selectedDate && canSelectCalendarDate(key, demo.today)} onclick={() => selectWeekDay(day)}>
            <span class="bar-value numeric">{#if demo.hideBalances}•••{:else if value > 0n}<AnimatedMoney amount={value} />{:else}0{/if}</span><span class="bar-track" class:bar-zero={value === 0n}><span class="bar-fill" style={"--bar-scale:" + Math.max(0, Math.min(100, displayed)) / 100}></span></span><span class="bar-label">{labels[i]}</span>
          </button>
          {/snippet}</AnimatedValue>
        {/each}
      </div>
    </section>
  </div>

  <aside class="overview-column">

    <a class="section goal-preview" href={shell.href("/pockets")} aria-label="ดูเป้าหมายเงินเก็บทั้งหมด">
      <div class="goal-copy"><span class="goal-kicker">เป้าหมายเงินเก็บ</span><strong>{demo.pockets.length} กระเป๋า</strong><span class="muted small">เก็บแล้ว <AnimatedMoney amount={pocketTotal} decimals={demo.showDecimals} hidden={demo.hideBalances} /> จาก <AnimatedMoney amount={pocketTarget} decimals={demo.showDecimals} hidden={demo.hideBalances} /></span><AnimatedValue value={pocketPercent}>{#snippet children(displayed)}<span class="goal-meter"><span style={"--progress:" + Math.max(0, Math.min(100, displayed)) / 100}></span></span>{/snippet}</AnimatedValue></div>
      <img src="/pocket-icon.webp" width="92" height="92" alt="" aria-hidden="true" />
      <span class="goal-arrow" aria-hidden="true"><Icon name="right" size={17} /></span>
    </a>
  </aside>
</section>

<section class="section recent-section" aria-labelledby="recent-title">
  <div class="section-heading"><div><h2 id="recent-title">รายการล่าสุด</h2><p class="small muted" style="margin-top:4px">รายรับ รายจ่าย และโอนเงิน</p></div><a class="text-link" href={shell.href("/summary#transactions")}>ดูรายการทั้งหมด</a></div>
  {#if recent.length === 0}
    <div class="empty-state">ยังไม่มีรายการในข้อมูลตัวอย่าง</div>
  {:else}
    <div class="transaction-list recent-list">
      {#each recent as tx, i (tx.id)}
        {#if i === 0 || recent[i - 1].date !== tx.date}<h3 class="recent-date">{recentDateLabel(tx.date)}</h3>{/if}
        <a class="transaction-row" href={shell.href(`/transactions/${encodeURIComponent(tx.id)}`)}>
          <span class:income-mark={tx.direction === "income"} class:transfer-mark={tx.direction === "transfer"} class="transaction-mark"><Icon name={tx.direction === "income" ? "income" : tx.direction === "transfer" ? "transfer" : "expense"} size={22} strokeWidth={2.1} /></span>
          <span class="transaction-copy"><strong>{tx.merchant}</strong><small>{tx.direction === "transfer" ? "โอนเงินระหว่างบัญชี" : `${tx.direction === "income" ? "รายรับ" : "รายจ่าย"} ${tx.category}`}</small></span>
          <strong class:income-amount={tx.direction === "income"} class:transfer-amount={tx.direction === "transfer"} class="transaction-amount numeric">{demo.hideBalances ? "••••" : amountLabel(tx.direction, tx.amountSatang)}</strong><Icon name="right" size={20} />
        </a>
      {/each}
    </div>
  {/if}
</section>



</div>

<style>
  .bar-item:disabled { opacity: .35; cursor: not-allowed; }
</style>
