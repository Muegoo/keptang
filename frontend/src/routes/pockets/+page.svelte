<script lang="ts">
  import { validateForm } from "#lib/form-validation";
  import { getContext } from "svelte";
  import { demo } from "#lib/demo.svelte";
  import { formatBahtInput, formatMoney, parseBaht, percent, type Pocket } from "#lib/model";
  import AnimatedMoney from "#lib/AnimatedMoney.svelte";
  import Icon from "#lib/Icon.svelte";
  import AnimatedValue from "#lib/AnimatedValue.svelte";

  const shell = getContext<{ showNotice: (message: string) => void }>("shell");
  let errors = $state<Record<string, string>>({});
  let savedFeedback = $state<Record<string, boolean>>({});
  let formValues = $state<Record<string, { saved: string; target: string }>>(Object.fromEntries(demo.pockets.map((pocket) => [pocket.id, {
    saved: formatBahtInput(pocket.savedSatang),
    target: formatBahtInput(pocket.targetSatang),
  }])));
  let totalSaved = $derived(demo.pockets.reduce((total, pocket) => total + pocket.savedSatang, 0n));
  let totalTarget = $derived(demo.pockets.reduce((total, pocket) => total + pocket.targetSatang, 0n));
  let completion = $derived(percent(totalSaved, totalTarget));
  function values(pocket: Pocket) {
    return formValues[pocket.id];
  }

  function savePocket(event: SubmitEvent, pocket: Pocket) {
    event.preventDefault();
    const form = values(pocket);
    const saved = parseBaht(form.saved);
    const target = parseBaht(form.target);
    if (saved === null || target === null || saved < 0n || target <= 0n) {
      errors[pocket.id] = "ใส่ยอดเงินเป็นจำนวนไม่ติดลบ และตั้งเป้าหมายมากกว่า 0";
      savedFeedback[pocket.id] = false;
      return;
    }
    pocket.savedSatang = saved;
    pocket.targetSatang = target;
    errors[pocket.id] = "";
    savedFeedback[pocket.id] = true;
    shell.showNotice("อัปเดตกระเป๋าในข้อมูลตัวอย่างแล้ว");
  }

</script>

<div class="page-topline pockets-title">
  <div><h1>กระเป๋าเงินเก็บ</h1><p class="muted page-subtitle">แยกเป้าหมายที่อยากไปให้ถึง</p></div>
  <span class="sample-badge"><span class="sample-dot"></span>ข้อมูลตัวอย่าง</span>
</div>

<section class="pocket-overview section">
  <div class="overview-copy"><span class="small muted">เก็บรวมแล้ว</span><strong class="numeric"><AnimatedMoney amount={totalSaved} decimals={demo.showDecimals} hidden={demo.hideBalances} /></strong><span class="muted small">จากเป้าหมายทั้งหมด <AnimatedMoney amount={totalTarget} decimals={demo.showDecimals} hidden={demo.hideBalances} /></span></div>
  <AnimatedValue value={completion}>{#snippet children(displayed)}
  <div class="overview-meter" role="img" aria-label={"ทำเป้าหมายรวมได้ " + completion.toFixed(0) + " เปอร์เซ็นต์"}><span style={"--progress:" + Math.max(0, Math.min(100, displayed)) / 100}></span></div>
  <div class="overview-foot"><span>ความคืบหน้ารวม</span><strong><span class="sr-only">{completion.toFixed(0)}%</span><span aria-hidden="true">{displayed.toFixed(0)}%</span></strong></div>
  {/snippet}</AnimatedValue>
  <img src="/pocket-icon.webp" width="120" height="120" alt="" aria-hidden="true" />
</section>

<div class="pocket-section-head"><div><h2>เป้าหมายของฉัน</h2><p class="small muted">ปรับยอดและเป้าหมายเพื่อดูตัวอย่างการเปลี่ยนแปลง</p></div><span class="count-chip">{demo.pockets.length} กระเป๋า</span></div>

<section class="pocket-grid" aria-label="รายการเป้าหมายเงินเก็บ">
  {#each demo.pockets as pocket (pocket.id)}
    {@const progress = percent(pocket.savedSatang, pocket.targetSatang)}
    {@const form = values(pocket)}
    <article class={"section pocket-card " + pocket.color}>
      <div class="pocket-head"><span class="pocket-icon"><Icon name={pocket.icon} size={20} /></span><span class="pocket-status">{progress >= 100 ? "ถึงเป้าหมายแล้ว" : "กำลังเก็บ"}</span></div>
      <h3>{pocket.name}</h3>
      <div class="pocket-amount"><strong class="numeric"><AnimatedMoney amount={pocket.savedSatang} decimals={demo.showDecimals} hidden={demo.hideBalances} /></strong><span class="muted"> / <AnimatedMoney amount={pocket.targetSatang} decimals={demo.showDecimals} hidden={demo.hideBalances} /></span></div>
      <AnimatedValue value={progress}>{#snippet children(displayed)}
      <div class="pocket-progress" role="img" aria-label={pocket.name + " เก็บได้ " + progress.toFixed(0) + " เปอร์เซ็นต์"}><span style={"--progress:" + Math.max(0, Math.min(100, displayed)) / 100}></span></div>
      <div class="pocket-progress-label"><span><span class="sr-only">{progress.toFixed(0)}%</span><span aria-hidden="true">{displayed.toFixed(0)}%</span> ของเป้าหมาย</span><span><AnimatedMoney amount={pocket.targetSatang > pocket.savedSatang ? pocket.targetSatang - pocket.savedSatang : 0n} decimals={demo.showDecimals} hidden={demo.hideBalances} /> ที่เหลือ</span></div>
      {/snippet}</AnimatedValue>
      <details class="pocket-edit">
        <summary>ปรับยอดตัวอย่าง <Icon name="right" size={15} /></summary>
        <form use:validateForm oninput={() => { errors[pocket.id] = ""; savedFeedback[pocket.id] = false; }} onsubmit={(event) => savePocket(event, pocket)}>
          <label class="field-label">เก็บแล้ว (บาท)<input class="field numeric" inputmode="decimal" bind:value={form.saved} /></label>
          <label class="field-label">เป้าหมาย (บาท)<input class="field numeric" inputmode="decimal" bind:value={form.target} /></label>
          {#if errors[pocket.id]}<p class="pocket-feedback field-error" role="alert">{errors[pocket.id]}</p>{/if}
          {#if savedFeedback[pocket.id]}<p class="pocket-feedback pocket-success"><Icon name="check" size={16} />บันทึกยอดแล้ว</p>{/if}
          <button class="action-button primary" type="submit"><Icon name="check" size={16} />บันทึก</button>
        </form>
      </details>
    </article>
  {/each}
</section>

<p class="pocket-footnote"><Icon name="transfer" size={17} /> เป้าหมายเป็นการแบ่งเงินตัวอย่างไว้ติดตาม ไม่ได้เพิ่มยอดสินทรัพย์รวมโดยอัตโนมัติ</p>

<style>
  .pockets-title{align-items:center}.page-subtitle{margin-top:6px;font-size:13px}.pocket-overview{position:relative;min-height:168px;padding:22px 25px;overflow:hidden;background:radial-gradient(ellipse at 88% 24%,color-mix(in srgb,var(--blue) 9%,var(--surface)),transparent 40%),var(--surface)}.overview-copy{display:grid;gap:4px;max-width:70%}.overview-copy strong{font-size:28px;letter-spacing:-.04em}.overview-copy .small{font-size:11px}.overview-meter{width:min(60%,460px);height:8px;margin-top:18px;overflow:hidden;border-radius:99px;background:var(--blue-soft)}.overview-meter span{width:100%;height:100%;display:block;border-radius:99px;background:var(--blue);transform:scaleX(var(--progress));transform-origin:left}.overview-foot{width:min(60%,460px);display:flex;justify-content:space-between;margin-top:7px;color:var(--muted);font-size:10px}.overview-foot strong{color:var(--blue-strong)}.pocket-overview img{position:absolute;right:37px;top:50%;width:116px;height:116px;object-fit:contain;transform:translateY(-50%);filter:drop-shadow(0 8px 10px rgb(37 99 235 / 12%))}
  .pocket-section-head{display:flex;align-items:end;justify-content:space-between;gap:12px;margin:25px 0 13px}.pocket-section-head p{margin-top:4px}.count-chip{padding:7px 10px;border:1px solid var(--rule);border-radius:99px;background:var(--surface);color:var(--muted-strong);font-size:10px;font-weight:720;white-space:nowrap}.pocket-grid{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:14px}.pocket-card{min-width:0;padding:18px}.pocket-head{display:flex;align-items:center;justify-content:space-between;margin-bottom:14px}.pocket-icon{width:40px;height:40px;display:grid;place-items:center;border-radius:14px;background:var(--blue-soft);color:var(--blue-strong)}.pocket-card.mint .pocket-icon{background:var(--mint-soft);color:var(--mint-strong)}.pocket-card.violet .pocket-icon{background:var(--transfer-soft);color:var(--transfer)}.pocket-status{padding:6px 8px;border-radius:99px;background:var(--ground);color:var(--muted-strong);font-size:9px;font-weight:700}.pocket-card h3{font-size:15px}.pocket-amount{margin:8px 0 14px;white-space:nowrap}.pocket-amount strong{font-size:19px;letter-spacing:-.03em}.pocket-amount span{font-size:11px}.pocket-progress{height:8px;overflow:hidden;border-radius:99px;background:var(--blue-soft)}.pocket-progress span{width:100%;height:100%;display:block;border-radius:99px;background:var(--blue);transform:scaleX(var(--progress));transform-origin:left}.pocket-card.mint .pocket-progress span{background:var(--mint)}.pocket-card.violet .pocket-progress span{background:var(--violet)}.pocket-progress-label{display:flex;justify-content:space-between;gap:4px;margin-top:7px;color:var(--muted);font-size:9px}.pocket-edit{margin-top:24px;padding-top:24px;border-top:1px solid var(--rule)}.pocket-edit summary{min-height:44px;display:flex;align-items:center;justify-content:space-between;color:var(--blue-strong);font-size:14px;font-weight:740;cursor:pointer;list-style:none}.pocket-edit summary::-webkit-details-marker{display:none}.pocket-edit[open] summary :global(svg){transform:rotate(90deg);transition:transform var(--motion-control) var(--motion-ease-out)}.pocket-edit form{display:grid;gap:11px;margin-top:10px}.pocket-edit .field-label{font-size:10px}.pocket-edit .action-button{justify-self:end}.pocket-footnote{display:flex;align-items:center;gap:8px;margin-top:15px;color:var(--muted);font-size:11px}.pocket-footnote :global(svg){flex:none;color:var(--transfer)}
  .pocket-feedback{grid-column:1/-1}.pocket-success{display:flex;align-items:center;gap:6px;color:#006c49;font-size:12px;font-weight:700}:global(html[data-theme="dark"]) .pocket-success{color:#75e2bc}.pocket-edit form .action-button{margin-top:8px}
  @media(max-width:860px){.pocket-grid{grid-template-columns:repeat(2,minmax(0,1fr))}}@media(max-width:560px){.pockets-title{display:block}.pockets-title .sample-badge{margin-top:12px}.pocket-overview{min-height:154px;padding:18px}.overview-copy{max-width:70%}.overview-copy strong{font-size:23px}.overview-meter,.overview-foot{width:70%}.pocket-overview img{right:11px;width:92px;height:92px}.pocket-grid{grid-template-columns:1fr;gap:11px}.pocket-card{padding:16px}.pocket-edit form{grid-template-columns:1fr 1fr}.pocket-edit summary{grid-column:1/-1}.pocket-edit .action-button{grid-column:1/-1}.pocket-footnote{align-items:flex-start;line-height:1.5}}
  @media(prefers-reduced-motion:reduce){.overview-meter span,.pocket-progress span,.pocket-edit summary :global(svg){transition:none}}
</style>
