<script lang="ts">
  import { getContext, tick } from "svelte";
  import AnimatedMoney from "#lib/AnimatedMoney.svelte";
  import AnimatedPercent from "#lib/AnimatedPercent.svelte";
  import { demo } from "#lib/demo.svelte";
  import { formatMoney, monthLabel } from "#lib/model";
  import { categoryComposition, categoryColorIndex, selectedCategory, type ChartDirection } from "#lib/summary-category-chart";
  const motion = getContext<{ readonly replay: number }>("motion");
  const maskId = $props.id();
  let direction = $state<ChartDirection>("expense");
  let selected = $state<string | null>(null);
  let composition = $derived(categoryComposition(demo.transactions, demo.selectedMonth, direction));
  let current = $derived(selectedCategory(composition.slices, selected));
  $effect(() => { if (selected !== current) selected = current; });
  let paintOrder = $derived([...composition.slices.filter(slice => slice.category !== current), ...composition.slices.filter(slice => slice.category === current)]);
  let chosen = $derived(composition.slices.find(slice => slice.category === current));
  let revealKey = $derived(`${motion?.replay}-${demo.selectedMonth}-${direction}-${composition.slices.map(slice => `${slice.category}:${slice.amount}`).join("|")}`);
  let heading = $derived(direction === "income" ? "ที่มาของรายรับ" : "รายจ่ายตามหมวดหมู่");
  function setDirection(value: ChartDirection) { direction = value; }
  function tabKeys(event: KeyboardEvent) { if (!["ArrowLeft", "ArrowRight", "Home", "End"].includes(event.key)) return; event.preventDefault(); direction = event.key === "Home" ? "income" : event.key === "End" ? "expense" : direction === "income" ? "expense" : "income"; document.getElementById(`composition-tab-${direction}`)?.focus(); }
  function selectSlice(category: string) { const focused = document.activeElement instanceof SVGElement && document.activeElement.matches(".slice circle") ? document.activeElement : null; selected = category; if (focused) void tick().then(() => { if (focused.isConnected && (document.activeElement === document.body || document.activeElement === focused)) focused.focus(); }); }
  function sliceKeys(event: KeyboardEvent, category: string) { if (event.key === "Enter" || event.key === " ") { event.preventDefault(); selectSlice(category); } }
</script>
<article class="section composition-panel" aria-labelledby="composition-title">
  <div class="section-heading"><div><h2 id="composition-title">{heading}</h2><p class="small muted" style="margin-top:4px">{monthLabel(demo.selectedMonth)}</p></div><span class="sample-mini">ข้อมูลตัวอย่าง</span></div>
  <div class="composition-tabs" role="tablist" aria-label="เลือกประเภทรายการ">
    <button id="composition-tab-income" type="button" role="tab" onkeydown={tabKeys} aria-selected={direction === "income"} aria-controls="composition-chart" tabindex={direction === "income" ? 0 : -1} onclick={() => setDirection("income")}>รายรับ</button>
    <button id="composition-tab-expense" type="button" role="tab" onkeydown={tabKeys} aria-selected={direction === "expense"} aria-controls="composition-chart" tabindex={direction === "expense" ? 0 : -1} onclick={() => setDirection("expense")}>รายจ่าย</button>
  </div>
  <div id="composition-chart" role="tabpanel" aria-labelledby={`composition-tab-${direction}`}>
    <div class="direction-total"><span>{direction === "income" ? "รายรับรวม" : "รายจ่ายรวม"}</span><strong><AnimatedMoney amount={composition.total} decimals={demo.showDecimals} hidden={demo.hideBalances} /></strong></div>
    <div class="chart-wrap">
      <svg viewBox="0 0 50 50" role="group" aria-label={`${heading} รวม ${demo.hideBalances ? "ซ่อนยอดเงิน" : formatMoney(composition.total, demo.showDecimals)}`}>
        <circle class="track" cx="25" cy="25" r="15.915" />
        {#key revealKey}<defs><mask id={maskId} maskUnits="userSpaceOnUse" x="0" y="0" width="50" height="50"><circle class="reveal" cx="25" cy="25" r="15.915" pathLength="100" transform="rotate(-90 25 25)" /></mask></defs>{/key}
        <g mask={`url(#${maskId})`}>
        {#each paintOrder as slice (slice.category)}
          <g class="slice" class:chosen={slice.category === current} style={`--slice-color:var(--chart-${categoryColorIndex(slice.category)})`}>
            <circle class="focus-rim" cx="25" cy="25" r="15.915" pathLength="100" transform="rotate(-90 25 25)" stroke-dasharray={`${slice.percent} ${100 - slice.percent}`} stroke-dashoffset={-slice.start} aria-hidden="true" />
            <circle class="slice-hit" cx="25" cy="25" r="15.915" pathLength="100" transform="rotate(-90 25 25)" stroke-dasharray={`${slice.percent} ${100 - slice.percent}`} stroke-dashoffset={-slice.start} role="button" tabindex="0" aria-pressed={slice.category === current} aria-label={`${slice.category} ${demo.hideBalances ? "ซ่อนยอดเงิน" : formatMoney(slice.amount, demo.showDecimals)} ${slice.percent.toFixed(2)}%`} onclick={() => selectSlice(slice.category)} onkeydown={(event) => sliceKeys(event, slice.category)} />
          </g>
        {/each}
        </g>
      </svg>
      <div class="chart-center">{#if chosen}<span>{chosen.category}</span><strong><AnimatedMoney amount={chosen.amount} decimals={demo.showDecimals} hidden={demo.hideBalances} /></strong><small><AnimatedPercent value={chosen.percent} decimals={2} /></small>{:else}<span>ไม่มีรายการ</span>{/if}</div>
    </div>
    {#if composition.slices.length}
      <div class="legend" aria-label="หมวดหมู่">
        {#each composition.slices as slice (slice.category)}<button type="button" class:active={slice.category === current} aria-pressed={slice.category === current} onclick={() => selected = slice.category}><span class="legend-name"><i style={`--slice-color:var(--chart-${categoryColorIndex(slice.category)})`}></i>{slice.category}</span><strong><AnimatedMoney amount={slice.amount} decimals={demo.showDecimals} hidden={demo.hideBalances} /></strong><span class="share"><AnimatedPercent value={slice.percent} decimals={2} /></span></button>{/each}
      </div>
    {:else}<p class="empty">เดือนนี้ยังไม่มี{direction === "income" ? "รายรับ" : "รายจ่าย"}ในข้อมูลตัวอย่าง</p>{/if}
  </div>
</article>
<style>
  /* Chart controls inherit global active and disabled styling; they have no disabled state. */
  .composition-panel { padding:20px; min-width:0; }
  .sample-mini { padding:4px 8px; border:1px solid var(--sample-rule); border-radius:99px; background:var(--sample-bg); color:var(--sample-text); font-size:9px; white-space:nowrap; }
  .composition-tabs { display:grid; grid-template-columns:1fr 1fr; gap:4px; padding:4px; margin-top:16px; border:1px solid var(--rule); border-radius:8px; background:var(--ground); }
  .composition-tabs button { min-height:44px; border:0; border-radius:6px; background:transparent; color:var(--muted); font:inherit; font-weight:600; }
  .composition-tabs button[aria-selected="true"] { background:var(--surface); color:var(--ink); }
  .direction-total { display:flex; justify-content:space-between; align-items:center; gap:12px; padding-top:16px; font-size:13px; }
  .chart-wrap { position:relative; width:min(100%,260px); aspect-ratio:1; margin:12px auto; }
  svg { display:block; width:100%; height:100%; overflow:visible; }
  .track { fill:none; stroke:var(--ground); stroke-width:7; }
  .slice { opacity:.85; transition:opacity 220ms ease-out; }
  .slice.chosen { opacity:1; }
  .reveal { fill:none; stroke:white; stroke-width:18; stroke-dasharray:100 100; animation:reveal 650ms cubic-bezier(.16,1,.3,1) both; }
  @keyframes reveal { from { stroke-dasharray:0 100; } }
  .slice circle { fill:none; }
  .slice-hit { stroke:var(--slice-color); stroke-width:7; cursor:pointer; }
  :global(.app-shell:not(.hallmark-theme)) .composition-panel .slice-hit:focus, :global(.app-shell:not(.hallmark-theme)) .composition-panel .slice-hit:focus-visible { outline:none; }
  .focus-rim { pointer-events:none; opacity:0; }
  .focus-rim { stroke:var(--focus); stroke-width:9; }
  .slice:has(.slice-hit:focus-visible) .focus-rim { opacity:1; }
  .chart-center { position:absolute; inset:30%; display:flex; flex-direction:column; justify-content:center; align-items:center; gap:4px; text-align:center; pointer-events:none; min-width:0; }
  .chart-center span { font-size:12px; color:var(--muted); overflow-wrap:anywhere; }.chart-center strong { font-size:clamp(12px,3vw,16px); overflow-wrap:anywhere; }.chart-center small { font-size:11px; color:var(--muted); }
  .legend { display:grid; gap:4px; }.legend button { display:grid; grid-template-columns:minmax(0,1fr) auto auto; align-items:center; gap:8px; width:100%; min-height:44px; padding:8px; border:1px solid transparent; border-radius:8px; background:transparent; color:var(--ink); font:inherit; text-align:left; }.legend button.active { border-color:var(--blue-fill); background:var(--blue-fill); color:var(--b-white); } .legend button.active .share { color:var(--b-white); } .legend button.active .legend-name i { outline:1px solid var(--b-white); outline-offset:2px; }.legend-name { display:flex; align-items:center; gap:8px; min-width:0; overflow-wrap:anywhere; }.legend-name i { width:10px; height:10px; flex:none; border-radius:50%; background:var(--slice-color); }.legend strong,.share { font-size:12px; white-space:nowrap; }.share { color:var(--muted); }.empty { text-align:center; color:var(--muted); }
  @media(max-width:560px) { .composition-panel { padding:16px; } }
  @media(prefers-reduced-motion:reduce) { .slice { transition:none; } .reveal { animation:none; } }
</style>
