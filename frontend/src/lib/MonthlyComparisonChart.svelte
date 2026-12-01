<script lang="ts">
  import { demo } from "#lib/demo.svelte";
  import type { MonthTotals } from "#lib/model";
  import { monthLabel, formatMoney } from "#lib/model";
  import { change } from "#lib/month-comparison";
  import { comparisonGeometry } from "#lib/comparison-geometry";
  import AnimatedMoney from "#lib/AnimatedMoney.svelte";
  import AnimatedValue from "#lib/AnimatedValue.svelte";

  let { totals, comparison, categories }: { totals: MonthTotals; comparison: MonthTotals; categories: { name: string; current: bigint; previous: bigint; delta: bigint }[] } = $props();
  const metrics = [{ key: "income", label: "รายรับ" }, { key: "expense", label: "รายจ่าย" }, { key: "transfer", label: "โอนเงิน" }, { key: "net", label: "สุทธิ" }] as const;
  type Metric = typeof metrics[number]["key"];
  let selected = $state<Metric>("expense");
  let current = $derived(selected === "net" ? totals.income - totals.expense : totals[selected]);
  let previous = $derived(selected === "net" ? comparison.income - comparison.expense : comparison[selected]);
  let geometry = $derived(comparisonGeometry([current, previous]));
  let categoryGeometry = $derived(comparisonGeometry(categories.flatMap(category => [category.current, category.previous])));
  let delta = $derived(current - previous);
  let currentLabel = $derived(monthLabel(demo.selectedMonth));
  let previousLabel = $derived(monthLabel(demo.comparisonMonth));

  function onTabKey(event: KeyboardEvent, index: number) {
    let next = index;
    if (event.key === "ArrowRight" || event.key === "ArrowDown") next = (index + 1) % metrics.length;
    else if (event.key === "ArrowLeft" || event.key === "ArrowUp") next = (index + metrics.length - 1) % metrics.length;
    else if (event.key === "Home") next = 0;
    else if (event.key === "End") next = metrics.length - 1;
    else return;
    event.preventDefault();
    selected = metrics[next].key;
    (event.currentTarget as HTMLElement).parentElement?.querySelectorAll<HTMLButtonElement>('[role="tab"]')[next]?.focus();
  }
</script>

<div class="metric-tabs" role="tablist" aria-label="ประเภทที่เปรียบเทียบ">
  {#each metrics as metric, index}
    <button type="button" role="tab" id={`comparison-tab-${metric.key}`} aria-controls="comparison-chart" aria-selected={selected === metric.key} tabindex={selected === metric.key ? 0 : -1} onclick={() => selected = metric.key} onkeydown={(event) => onTabKey(event, index)}>{metric.label}</button>
  {/each}
</div>
<div role="tabpanel" id="comparison-chart" aria-labelledby={`comparison-tab-${selected}`} tabindex="0">
  {#if demo.hideBalances}
    <p class="chart-empty">ซ่อนยอดเงิน</p>
  {:else if current === 0n && previous === 0n}
    <p class="chart-empty">ไม่มียอดทั้งสองเดือน</p>
  {:else}
    {#key `${selected}-${demo.selectedMonth}-${demo.comparisonMonth}`}
      <div class="chart-pair">
        {#each [{ label: currentLabel, value: current, kind: "current" }, { label: previousLabel, value: previous, kind: "reference" }] as item}
          {@const bar = geometry.bar(item.value)}
          <div class="bar-row"><div class="bar-heading"><span>{item.label}</span><strong><AnimatedMoney amount={item.value} decimals={demo.showDecimals} /></strong></div>
            <div class="plot" aria-hidden="true"><span class="zero" style:left={`${geometry.zero * 100}%`}></span><AnimatedValue value={bar.size}>{#snippet children(displayed)}<span class={`bar ${item.kind}`} style:left={`${bar.start * 100}%`} style:width={`${bar.size * 100}%`} style:transform={`scaleX(${bar.size ? Math.max(0, displayed) / bar.size : 0})`} style:transform-origin={item.value < 0n ? "right" : "left"}></span>{/snippet}</AnimatedValue></div>
          </div>
        {/each}
      </div>
    {/key}
    <div class="axis" aria-label="ขอบเขตแกน โดยเส้นตั้งแสดงตำแหน่งศูนย์"><span>{formatMoney(geometry.min, demo.showDecimals)}</span>{#if geometry.min < 0n && geometry.max > 0n && geometry.zero >= 0.15 && geometry.zero <= 0.85}<span class="axis-zero" style:left={`${geometry.zero * 100}%`}>฿0</span>{/if}<span>{formatMoney(geometry.max, demo.showDecimals)}</span></div>
    <p class="delta">ผลต่าง {delta > 0n ? "+" : ""}<AnimatedMoney amount={delta} decimals={demo.showDecimals} /> · {change(current, previous)}</p>
  {/if}
  {#if selected === "net"}<p class="caption">สุทธิไม่รวมการโอนระหว่างบัญชี</p>{/if}
</div>

<div class="category-changes"><h3>หมวดรายจ่ายที่เปลี่ยนแปลงมากที่สุด</h3>
  {#if demo.hideBalances}<p class="chart-empty">ซ่อนยอดเงิน</p>
  {:else if categories.length === 0}<p class="caption">ไม่มีความเปลี่ยนแปลงของรายจ่ายตามหมวดหมู่</p>
  {:else}
    <div class="legend"><span><i class="current"></i>{currentLabel}</span><span><i class="reference"></i>{previousLabel}</span></div>
    {#key `${demo.selectedMonth}-${demo.comparisonMonth}`}
    {#each categories as category (category.name)}
      <div class="category"><div class="category-heading"><strong>{category.name}</strong><span>ผลต่าง {category.delta > 0n ? "+" : ""}<AnimatedMoney amount={category.delta} decimals={demo.showDecimals} /></span></div>
        {#each [{ label: currentLabel, value: category.current, kind: "current" }, { label: previousLabel, value: category.previous, kind: "reference" }] as item}
          {@const bar = categoryGeometry.bar(item.value)}
          <div class="category-bar"><span class="sr-only">{item.label}</span><div class="plot" aria-hidden="true"><AnimatedValue value={bar.size}>{#snippet children(displayed)}<span class={`bar ${item.kind}`} style:width={`${bar.size * 100}%`} style:transform={`scaleX(${bar.size ? Math.max(0, displayed) / bar.size : 0})`}></span>{/snippet}</AnimatedValue></div><strong><AnimatedMoney amount={item.value} decimals={demo.showDecimals} /></strong></div>
        {/each}
      </div>
    {/each}
    {/key}
    <div class="axis category-axis"><span>฿0</span><span>{formatMoney(categoryGeometry.max, demo.showDecimals)}</span></div>
  {/if}
</div>
<style>
  .metric-tabs{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:4px;margin:16px 0}.metric-tabs button{min-height:44px;padding:8px 4px;border:1px solid var(--rule);border-radius:6px;background:var(--surface);color:var(--ink);font-weight:600}.metric-tabs button[aria-selected="true"]{background:var(--blue-fill);border-color:var(--blue-fill);color:var(--on-primary)}.metric-tabs button:hover:not([aria-selected="true"]){background:var(--blue-soft)}.metric-tabs button:focus-visible{outline:3px solid var(--focus);outline-offset:2px}.metric-tabs button:active{opacity:.85}.metric-tabs button:disabled{opacity:.5}
  .bar-row{margin:16px 0}.bar-heading,.category-heading{display:flex;justify-content:space-between;gap:8px;align-items:baseline;font-size:12px}.bar-heading strong,.category-bar strong{color:var(--ink);font-variant-numeric:tabular-nums}.plot{position:relative;height:18px;margin-top:4px;background:var(--ground)}.zero{position:absolute;top:0;bottom:0;width:1px;background:var(--muted);z-index:1}.bar{position:absolute;inset-block:0;left:0;border-radius:2px;transform-origin:left}.current{background:var(--chart-current)}.reference{background:var(--chart-reference)}.axis{position:relative;display:flex;justify-content:space-between;gap:8px;color:var(--muted);font-size:11px}.axis-zero{position:absolute;transform:translateX(-50%)}.delta{margin:16px 0;font-size:12px}.caption{margin:8px 0 16px;color:var(--muted);font-size:11px}.chart-empty{padding:24px 0;color:var(--muted);text-align:center;font-size:13px}.category-changes h3{font-size:14px;margin:20px 0 8px}.legend{display:flex;flex-wrap:wrap;gap:8px 16px;color:var(--muted);font-size:11px}.legend span{display:flex;align-items:center;gap:8px}.legend i{width:10px;height:10px;border-radius:2px}.category{padding:12px 0;border-top:1px solid var(--rule)}.category:first-of-type{margin-top:8px}.category-heading span{font-size:11px;color:var(--muted)}.category-bar{display:grid;grid-template-columns:minmax(0,1fr) max(70px,35%);gap:8px;align-items:center;font-size:11px}.category-axis{margin-right:calc(max(70px,35%) + 8px)}.category-bar .plot{height:10px}.category-bar strong{text-align:right;overflow-wrap:anywhere}
  @media(max-width:380px){.metric-tabs{grid-template-columns:repeat(2,minmax(0,1fr))}}
</style>
