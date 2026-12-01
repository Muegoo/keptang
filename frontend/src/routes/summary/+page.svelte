<script lang="ts">
  import { page } from "$app/state";
  import { parsePickerValue } from "#lib/date-picker-model";
  import { demo, getMonthTotals } from "#lib/demo.svelte";
  import { addMonths, monthLabel } from "#lib/model";
  import AnimatedMoney from "#lib/AnimatedMoney.svelte";
  import Icon from "#lib/Icon.svelte";
  import DatePicker from "#lib/DatePicker.svelte";
  import TransactionList from "#lib/TransactionList.svelte";
  import SummaryCategoryChart from "#lib/SummaryCategoryChart.svelte";
  import { comparisonData } from "#lib/month-comparison";
  import MonthlyComparisonChart from "#lib/MonthlyComparisonChart.svelte";

  let maxMonth = $derived(demo.today.slice(0, 7));
  let canAdvanceMonth = $derived(demo.selectedMonth < maxMonth);
  let queryMonth = $derived(page.url.searchParams.get("month"));
  $effect(() => { if (queryMonth && parsePickerValue(queryMonth, "month")) setMonth(queryMonth); });
  let totals = $derived(getMonthTotals(demo.selectedMonth));
  let comparison = $derived(getMonthTotals(demo.comparisonMonth));
  function setMonth(value: string) {
    if (!/^\d{4}-\d{2}$/.test(value)) return;
    const month = Number(value.slice(5, 7));
    if (month < 1 || month > 12) return;
    const clamped = value > maxMonth ? maxMonth : value;
    demo.selectedMonth = clamped;
    demo.selectedDate = clamped + "-01";
  }

  function changeMonth(offset: number) {
    const next = addMonths(demo.selectedMonth, offset);
    if (offset > 0 && next > maxMonth) return;
    setMonth(next);
  }

  function setComparisonMonth(value: string) {
    if (!/^\d{4}-\d{2}$/.test(value)) return;
    const month = Number(value.slice(5, 7));
    if (month < 1 || month > 12) return;
    demo.comparisonMonth = value;
  }

  let detail = $derived(comparisonData(demo.transactions, demo.selectedMonth, demo.comparisonMonth));

</script>

<div class="summary-page">
<div class="page-topline summary-top">
  <div><h1>สรุปการเงิน</h1><p class="muted page-subtitle">เปรียบเทียบยอดรายการในข้อมูลตัวอย่าง</p></div>
</div>
<div class="sticky-month">
  <div class="month-picker" aria-label="เลือกเดือนที่ต้องการดู">
    <button class="icon-button" type="button" aria-label="เดือนก่อนหน้า" onclick={() => changeMonth(-1)}><Icon name="left" /></button>
    <DatePicker ariaLabel="เดือนที่สรุป" mode="month" value={demo.selectedMonth} onchange={setMonth} />
    <button class="icon-button" type="button" aria-label="เดือนถัดไป" disabled={!canAdvanceMonth} onclick={() => changeMonth(1)}><Icon name="right" /></button>
  </div>
  <div class="compare-select"><span>เดือนเปรียบเทียบ</span><DatePicker ariaLabel="เดือนเปรียบเทียบ" mode="month" value={demo.comparisonMonth} onchange={setComparisonMonth} /></div>
</div>
<section class="summary-grid" aria-label="ยอดรายรับ รายจ่าย และโอนเงิน">
  <SummaryCategoryChart />
  <article class="section net-panel">
    <div class="section-heading"><div><h2>เปรียบเทียบรายเดือน</h2><p class="small muted">{monthLabel(demo.selectedMonth)} เทียบกับ {monthLabel(demo.comparisonMonth)}</p></div></div>
    <MonthlyComparisonChart {totals} {comparison} categories={detail.categories} />
    <div class="support-row"><strong>จำนวนรายการรายจ่าย</strong><span>เดือนที่เลือก {detail.current.count} รายการ<br />เดือนเปรียบเทียบ {detail.previous.count} รายการ</span></div>
    <div class="support-row"><strong>รายจ่ายเฉลี่ยต่อวันทั้งเดือน</strong><span>เดือนที่เลือก <AnimatedMoney amount={detail.current.average} decimals={demo.showDecimals} hidden={demo.hideBalances} /><br />เดือนเปรียบเทียบ <AnimatedMoney amount={detail.previous.average} decimals={demo.showDecimals} hidden={demo.hideBalances} /></span></div>
    <p class="net-caption">ยอดรวมทั้งเดือนหารด้วยจำนวนวันในเดือน รวมเดือนที่ยังไม่สิ้นสุด จึงไม่ใช่การเทียบช่วงวันที่ผ่านไปเท่ากัน</p>

  </article>
</section>

<TransactionList />
</div>

<style>
  .summary-top{align-items:center;margin:3px 0 8px}.page-subtitle{margin-top:6px;font-size:13px}
  .sticky-month{position:sticky;top:0;z-index:20;display:flex;align-items:center;justify-content:flex-end;gap:16px;padding:calc(8px + env(safe-area-inset-top)) 8px 8px;background:var(--ground);border-radius:0 0 8px 8px;margin-bottom:12px}.summary-page :global(:focus-visible){scroll-margin-top:calc(100px + env(safe-area-inset-top))}.summary-page :global(#transactions){scroll-margin-top:calc(96px + env(safe-area-inset-top))}.month-picker{display:flex;align-items:center;gap:7px;min-width:220px}.month-picker .icon-button{width:44px;height:44px}.compare-select{display:flex;align-items:center;gap:8px;color:var(--muted);font-size:12px}.compare-select>span{white-space:nowrap;flex-shrink:0}.compare-select :global(.date-field){min-width:0;width:160px}
  .summary-grid{display:grid;grid-template-columns:minmax(0,1.15fr) minmax(320px,.85fr);gap:16px;align-items:start}.net-panel{padding:20px}.section-heading p{margin-top:4px}.support-row{border-top:1px solid var(--rule);padding:12px 0;display:flex;justify-content:space-between;gap:12px;font-size:12px}.support-row strong{font-size:13px}.support-row span{text-align:right}.net-caption{margin:8px 0 14px;color:var(--muted);font-size:11px}
  @media(max-width:900px){.summary-grid{grid-template-columns:1fr}}
  @media(max-width:560px){.sticky-month{display:grid;gap:8px;justify-content:stretch}.month-picker{width:100%;justify-content:space-between}.compare-select{justify-content:space-between}.compare-select>span{white-space:nowrap;flex-shrink:0}.compare-select :global(.date-field){min-width:0;width:160px}.summary-page :global(:focus-visible){scroll-margin-top:calc(155px + env(safe-area-inset-top))}.summary-page :global(#transactions){scroll-margin-top:calc(136px + env(safe-area-inset-top))}.net-panel{padding:16px}}
</style>
