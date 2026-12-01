<script lang="ts">
  import { demo, getDayExpense } from "#lib/demo.svelte";
  import { addMonths, dateFromKey, dayKey, formatMoney, monthGrid, monthKey, monthLabel } from "#lib/model";
  let cells = $derived(monthGrid(demo.selectedMonth));
  let startPoint: { x: number; y: number } | null = null;
  let ignoreClick = false;
  function startGesture(event: PointerEvent) { if (event.pointerType === "touch") startPoint = { x: event.clientX, y: event.clientY }; }
  function endGesture(event: PointerEvent) { if (!startPoint || event.pointerType !== "touch") return; const dx = event.clientX - startPoint.x, dy = event.clientY - startPoint.y; startPoint = null; if (Math.abs(dx) > 50 && Math.abs(dx) > 1.5 * Math.abs(dy)) { ignoreClick = true; change(dx < 0 ? 1 : -1); window.setTimeout(() => ignoreClick = false, 400); } }
  const weekdays = ["จ", "อ", "พ", "พฤ", "ศ", "ส", "อา"];
  function select(key: string) { if (ignoreClick) return; demo.selectedDate = key; demo.selectedMonth = key.slice(0, 7); }
  function change(offset: number) { const next = addMonths(demo.selectedMonth, offset); const day = Math.min(dateFromKey(demo.selectedDate).getDate(), new Date(Number(next.slice(0, 4)), Number(next.slice(5)), 0).getDate()); select(next + "-" + String(day).padStart(2, "0")); }
</script>
<section class="hm-calendar" aria-labelledby="hm-calendar-title"><div class="hm-section-head"><div><h2 id="hm-calendar-title">ปฏิทินรายจ่าย</h2><p>เลือกวันเพื่อดูรายการ</p></div><div class="hm-month-controls"><button type="button" aria-label="เดือนก่อน" onclick={() => change(-1)}>ก่อน</button><strong>{monthLabel(demo.selectedMonth)}</strong><button type="button" onclick={() => select(demo.today)}>วันนี้</button><button type="button" aria-label="เดือนถัดไป" onclick={() => change(1)}>ถัดไป</button></div></div>
<div class="hm-calendar-grid" role="group" aria-label="ปฏิทินรายจ่าย" onpointerdown={startGesture} onpointerup={endGesture} onpointercancel={() => startPoint = null}>{#each weekdays as weekday}<span class="hm-weekday">{weekday}</span>{/each}{#each cells as cell}{@const key = dayKey(cell)}{@const expense = getDayExpense(key)}<button class:hm-adjacent={monthKey(cell) !== demo.selectedMonth} class:hm-selected={key === demo.selectedDate} class="hm-day" type="button" aria-pressed={key === demo.selectedDate} aria-current={key === demo.today ? "date" : undefined} aria-label={new Intl.DateTimeFormat("th-TH", { day: "numeric", month: "long", year: "numeric" }).format(cell) + " รายจ่าย " + (demo.hideBalances ? "ซ่อนยอดเงิน" : formatMoney(expense, demo.showDecimals))} onclick={() => select(key)}><span>{cell.getDate()}</span><small>{expense > 0n ? (demo.hideBalances ? "•••" : formatMoney(expense, false)) : ""}</small></button>{/each}</div></section>
