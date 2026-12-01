<script lang="ts">
  import { getContext } from "svelte";
  const shell = getContext<{ href: (path: string) => string }>("shell");
  import Icon from "#lib/Icon.svelte";
  import { demo, getDayExpense } from "#lib/demo.svelte";
  import { addMonths, calendarMonthDate, canSelectCalendarDate, dateFromKey, formatCompact, formatMoney, monthGrid, monthKey } from "#lib/model";

  let { onSelect }: { onSelect?: () => void } = $props();
  let startPoint: { x: number; y: number } | null = null;
  let ignoreNextClick = false;
  const weekdays = ["จ", "อ", "พ", "พฤ", "ศ", "ส", "อา"];
  let cells = $derived(monthGrid(demo.selectedMonth));
  let title = $derived(new Intl.DateTimeFormat("th-TH", { month: "long", year: "numeric" }).format(dateFromKey(demo.selectedMonth + "-01")));

  function changeMonth(offset: number) {
    const next = addMonths(demo.selectedMonth, offset);
    if (offset > 0 && next > demo.today.slice(0, 7)) return;
    demo.selectedMonth = next;
    demo.selectedDate = calendarMonthDate(next, demo.selectedDate, demo.today);
  }

  function startGesture(event: PointerEvent) {
    if (event.pointerType !== "touch") return;
    const target = event.target;
    if (!(target instanceof Element) || !target.closest(".calendar-day")) return;
    startPoint = { x: event.clientX, y: event.clientY };
  }

  function endGesture(event: PointerEvent) {
    if (!startPoint || event.pointerType !== "touch") return;
    const dx = event.clientX - startPoint.x;
    const dy = event.clientY - startPoint.y;
    startPoint = null;
    if (Math.abs(dx) > 50 && Math.abs(dx) > 1.5 * Math.abs(dy)) {
      ignoreNextClick = true;
      changeMonth(dx < 0 ? 1 : -1);
      window.setTimeout(() => ignoreNextClick = false, 400);
    }
  }

  function selectDate(key: string) {
    if (ignoreNextClick || !canSelectCalendarDate(key, demo.today)) return;
    demo.selectedDate = key;
    demo.selectedMonth = key.slice(0, 7);
    onSelect?.();
  }

  function keyFor(date: Date) {
    return date.getFullYear() + "-" + String(date.getMonth() + 1).padStart(2, "0") + "-" + String(date.getDate()).padStart(2, "0");
  }
</script>

<section class="section calendar-card" aria-labelledby="calendar-title">
  <div class="calendar-head"><div><h2 id="calendar-title">ปฏิทินรายจ่าย</h2><p class="muted small">รายจ่ายต่อวัน (บาท)</p></div><a class="action-button soft summary-link" href={shell.href("/summary")}>ดูสรุป <Icon name="right" size={16} /></a></div>
  <div class="calendar-controls">
    <button class="icon-button month-arrow" type="button" aria-label="เดือนก่อนหน้า" onclick={() => changeMonth(-1)}><Icon name="left" /></button>
    <div class="month-name" aria-live="polite">{title}</div>
    <button class="icon-button month-arrow" type="button" aria-label="เดือนถัดไป" disabled={addMonths(demo.selectedMonth, 1) > demo.today.slice(0, 7)} onclick={() => changeMonth(1)}><Icon name="right" /></button>
    <button class="today-button" type="button" onclick={() => { demo.selectedMonth = monthKey(dateFromKey(demo.today)); demo.selectedDate = demo.today; }}>วันนี้</button>
  </div>
  <div class="calendar-grid" role="group" aria-label={"ปฏิทินรายจ่าย " + title} onpointerdown={startGesture} onpointerup={endGesture} onpointercancel={() => startPoint = null}>
    {#each weekdays as weekday}<div class="weekday">{weekday}</div>{/each}
    {#each cells as cell (keyFor(cell))}
      {@const key = keyFor(cell)}
      {@const expense = getDayExpense(key)}
      {@const isCurrent = key === demo.today}
      {@const isSelected = key === demo.selectedDate && canSelectCalendarDate(key, demo.today)}
      <button class:adjacent={monthKey(cell) !== demo.selectedMonth} class:today={isCurrent} class:selected={isSelected} class="calendar-day" type="button" disabled={!canSelectCalendarDate(key, demo.today)} aria-current={isCurrent ? "date" : undefined} aria-label={new Intl.DateTimeFormat("th-TH", { weekday: "long", day: "numeric", month: "long", year: "numeric" }).format(cell) + " มีรายจ่าย " + (demo.hideBalances ? "ซ่อนยอดเงิน" : formatMoney(expense, demo.showDecimals))} aria-pressed={isSelected} onclick={() => selectDate(key)}>
        <span class="day-number">{cell.getDate()}</span>
        <span class:zero-expense={expense === 0n} class="day-expense numeric">{expense === 0n ? "" : demo.hideBalances ? "••••" : formatMoney(expense, false).replace("฿", "")}</span>
        {#if isCurrent}<span class="today-dot" aria-hidden="true"></span>{/if}
      </button>
    {/each}
  </div>
  <div class="calendar-note"><span class="legend-dot"></span><span>รายจ่าย</span><span class="muted">·</span><span class="muted">แตะวันที่เพื่อดูรายการ</span><span class="muted swipe-hint">ปัดเพื่อเปลี่ยนเดือน</span></div>
</section>

<style>
  .calendar-card{padding:20px 20px 15px}.calendar-head{display:flex;justify-content:space-between;align-items:flex-start;gap:12px}.calendar-head p{margin-top:5px}.summary-link{min-height:44px;padding-inline:11px;font-size:11px;white-space:nowrap}.calendar-controls{display:grid;grid-template-columns:44px 1fr 44px auto;gap:8px;align-items:center;margin:18px 0 12px}.month-arrow{width:44px;height:44px;border-radius:12px}.month-name{text-align:center;font-size:16px;font-weight:760;letter-spacing:-.02em}.today-button{min-height:44px;padding:0 12px;border:1px solid var(--rule);border-radius:12px;color:var(--blue-strong);background:var(--blue-soft);font-size:12px;font-weight:720}.calendar-grid{display:grid;grid-template-columns:repeat(7,minmax(0,1fr));touch-action:pan-y;user-select:none}.weekday{min-height:30px;display:grid;place-items:center;color:var(--muted);font-size:10px;font-weight:730}.calendar-day{position:relative;min-width:0;min-height:61px;padding:4px 0;display:flex;flex-direction:column;align-items:center;gap:3px;border:1px solid transparent;border-radius:12px;background:transparent;transition:background-color var(--motion-control) var(--motion-ease-standard),border-color var(--motion-control) var(--motion-ease-standard)}.calendar-day:hover:not(:disabled){background:var(--blue-soft)}.calendar-day:disabled{opacity:.35;cursor:not-allowed}.calendar-day.adjacent{color:var(--muted);opacity:.48}.calendar-day.today:not(.selected){border-color:color-mix(in srgb,var(--blue) 45%,transparent)}.calendar-day.selected{border-color:var(--blue);background:var(--blue-soft)}.day-number{width:25px;height:25px;display:grid;place-items:center;border-radius:50%;font-size:12px;font-weight:680}.calendar-day.today .day-number{background:var(--blue-fill);color:white}.day-expense{max-width:100%;overflow:hidden;text-overflow:clip;white-space:nowrap;color:var(--expense-strong);font-size:9px;font-weight:760;line-height:1.2}.day-expense.zero-expense{color:var(--muted);font-weight:500}.today-dot{position:absolute;top:3px;right:4px;width:4px;height:4px;border-radius:50%;background:var(--blue)}.calendar-day.today .today-dot{display:none}.calendar-note{min-height:28px;display:flex;align-items:center;gap:7px;margin-top:5px;color:var(--muted-strong);font-size:10px}.legend-dot{width:8px;height:8px;border-radius:50%;background:var(--expense)}.swipe-hint{margin-left:auto}
  .calendar-day:focus-visible{z-index:1;outline-offset:1px}
  @media(max-width:420px){.calendar-card{padding:16px 12px 12px}.calendar-day{min-height:55px;border-radius:9px}.day-expense{font-size:10px}.calendar-note{font-size:9px;gap:5px}.swipe-hint{display:none}.month-name{font-size:14px}.calendar-controls{grid-template-columns:44px 1fr 44px auto;gap:5px}}
</style>
