<script lang="ts">
  import { demo, getMonthTotals } from "#lib/demo.svelte";
  import { addMonths, formatMoney, monthLabel, percent } from "#lib/model";
  import AnimatedMoney from "#lib/AnimatedMoney.svelte";
  import Icon from "#lib/Icon.svelte";

  type Segment = "income" | "expense" | "transfer";
  let selectedSegment = $state<Segment>("expense");
  let totals = $derived(getMonthTotals(demo.selectedMonth));
  let comparison = $derived(getMonthTotals(demo.comparisonMonth));
  let combined = $derived(totals.income + totals.expense + totals.transfer);
  let incomePct = $derived(percent(totals.income, combined));
  let expensePct = $derived(percent(totals.expense, combined));
  let transferPct = $derived(percent(totals.transfer, combined));
  let donutSlices = $derived.by(() => {
    const amounts = [totals.income, totals.expense, totals.transfer];
    let lastNonzero = -1;
    for (let index = 0; index < amounts.length; index++) {
      if (amounts[index] > 0n) lastNonzero = index;
    }

    let consumed = 0;
    return amounts.map((amount, index) => {
      if (amount === 0n) return 0;
      const share = index === lastNonzero ? 100 - consumed : percent(amount, combined);
      consumed += share;
      return share;
    });
  });
  let [incomeArcPct, expenseArcPct, transferArcPct] = $derived(donutSlices);
  let selectedAmount = $derived(totals[selectedSegment]);
  let categoryTotals = $derived.by(() => {
    const values = new Map<string, bigint>();
    for (const transaction of demo.transactions) {
      if (transaction.date.startsWith(demo.selectedMonth) && transaction.direction === "expense") {
        values.set(transaction.category, (values.get(transaction.category) ?? 0n) + transaction.amountSatang);
      }
    }
    return [...values.entries()].sort((a, b) => a[1] > b[1] ? -1 : a[1] < b[1] ? 1 : a[0].localeCompare(b[0]));
  });

  function setMonth(value: string) {
    if (!/^\d{4}-\d{2}$/.test(value)) return;
    const month = Number(value.slice(5, 7));
    if (month < 1 || month > 12) return;
    demo.selectedMonth = value;
    demo.selectedDate = value + "-01";
  }

  function changeMonth(offset: number) {
    setMonth(addMonths(demo.selectedMonth, offset));
  }

  function setComparisonMonth(value: string) {
    if (!/^\d{4}-\d{2}$/.test(value)) return;
    const month = Number(value.slice(5, 7));
    if (month < 1 || month > 12) return;
    demo.comparisonMonth = value;
  }

  function change(whole: bigint, previous: bigint): string {
    if (previous === 0n) return "ไม่มีฐานเปรียบเทียบ";
    const difference = whole - previous;
    if (difference === 0n) return "เท่าเดิม";
    const magnitude = difference < 0n ? -difference : difference;
    const hundredths = (magnitude * 10000n) / previous;
    const pct = (hundredths / 100n).toString() + "." + String(hundredths % 100n).padStart(2, "0");
    return (difference > 0n ? "เพิ่ม " : "ลด ") + pct + "%";
  }

  const labels: Record<Segment, string> = { income: "รายรับ", expense: "รายจ่าย", transfer: "โอนเงิน" };
</script>
<div class="hm-page hm-summary"><div class="hm-page-title"><div><h1>สรุปการเงิน</h1></div><span>ข้อมูลตัวอย่าง</span></div><div class="hm-summary-controls"><button type="button" aria-label="เดือนก่อนหน้า" onclick={() => changeMonth(-1)}>ก่อน</button><label>เดือนที่สรุป<input class="field" type="month" aria-label="เดือนที่สรุป" value={demo.selectedMonth} onchange={(event) => setMonth(event.currentTarget.value)} /></label><button type="button" aria-label="เดือนถัดไป" onclick={() => changeMonth(1)}>ถัดไป</button><label>เดือนเปรียบเทียบ<input class="field" type="month" value={demo.comparisonMonth} onchange={(event) => setComparisonMonth(event.currentTarget.value)} /></label></div><div class="hm-summary-filter" role="group" aria-label="ประเภทรายการ">{#each (["income", "expense", "transfer"] as Segment[]) as kind}<button type="button" aria-pressed={selectedSegment === kind} onclick={() => selectedSegment = kind}>{labels[kind]}</button>{/each}</div><section class="hm-summary-totals"><h2 class="hm-month-heading">ยอดประจำเดือน</h2><p>{monthLabel(demo.selectedMonth)}</p>{#each (["income", "expense", "transfer"] as Segment[]) as kind}<div class="hm-summary-row"><span>{labels[kind]}</span><strong>{demo.hideBalances ? "••••••" : formatMoney(totals[kind], demo.showDecimals)}</strong><small>{change(totals[kind], comparison[kind])}</small></div>{/each}<div class="hm-summary-row"><span>สุทธิจากรายรับ − รายจ่าย</span><strong>{demo.hideBalances ? "••••••" : formatMoney(totals.income - totals.expense, demo.showDecimals)}</strong></div></section><section class="hm-category-list"><h2>รายจ่ายตามหมวดหมู่</h2>{#each categoryTotals as [category, amount]}<div class="hm-summary-row"><span>{category}</span><strong>{demo.hideBalances ? "••••••" : formatMoney(amount, demo.showDecimals)}</strong></div>{:else}<p>ไม่มีรายจ่ายในเดือนนี้</p>{/each}</section><section class="hm-summary-ledger"><h2>รายการของเดือน</h2>{#each demo.transactions.filter(tx => tx.date.startsWith(demo.selectedMonth) && tx.direction === selectedSegment) as tx (tx.id)}<div class="hm-ledger-row"><div><strong>{tx.merchant}</strong><span>{tx.date} {tx.direction === "transfer" ? "โอนเงิน" : tx.category}</span></div><strong>{tx.direction === "income" ? "+" : tx.direction === "expense" ? "−" : "โอน "}{demo.hideBalances ? "••••••" : formatMoney(tx.amountSatang, demo.showDecimals)}</strong></div>{:else}<p>ไม่มีรายการในเดือนนี้</p>{/each}</section></div>