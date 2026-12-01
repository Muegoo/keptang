<script lang="ts">
  import { demo } from "#lib/demo.svelte";
  import { formatBahtInput, formatMoney, parseBaht, percent, type Pocket } from "#lib/model";
  import AnimatedMoney from "#lib/AnimatedMoney.svelte";
  import Icon from "#lib/Icon.svelte";
  import { fade } from "svelte/transition";

  let notice = $state("");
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
      notice = "ใส่ยอดเงินเป็นจำนวนไม่ติดลบ และตั้งเป้าหมายมากกว่า 0";
      return;
    }
    pocket.savedSatang = saved;
    pocket.targetSatang = target;
    notice = "อัปเดตกระเป๋าในข้อมูลตัวอย่างแล้ว";
    window.setTimeout(() => notice = "", 2400);
  }

</script>
<div class="hm-page hm-pockets"><div class="hm-page-title"><div><h1>กระเป๋าเงินเก็บ</h1></div><span>ข้อมูลตัวอย่าง</span></div><section class="hm-total-line"><span>เก็บรวมแล้ว</span><strong>{demo.hideBalances ? "••••••" : formatMoney(totalSaved, demo.showDecimals)}</strong><span>จากเป้าหมาย {demo.hideBalances ? "••••••" : formatMoney(totalTarget, demo.showDecimals)}</span></section><section class="hm-goal-list"><div class="hm-section-head"><h2>เป้าหมายของฉัน</h2><span>{completion.toFixed(0)}% ของเป้าหมายรวม</span></div>{#each demo.pockets as pocket (pocket.id)}{@const form = values(pocket)}{@const progress = percent(pocket.savedSatang, pocket.targetSatang)}<article class="hm-goal"><div class="hm-goal-heading"><h3>{pocket.name}</h3><strong>{demo.hideBalances ? "••••••" : formatMoney(pocket.savedSatang, demo.showDecimals)}</strong><span>จาก {demo.hideBalances ? "••••••" : formatMoney(pocket.targetSatang, demo.showDecimals)}</span></div><div class="hm-meter" role="img" aria-label={pocket.name + " เก็บได้ " + progress.toFixed(0) + " เปอร์เซ็นต์"}><span style:--progress={Math.min(100, progress) / 100}></span></div><details><summary>ปรับยอดตัวอย่าง</summary><form onsubmit={(event) => savePocket(event, pocket)}><label>เก็บแล้ว (บาท)<input class="field" inputmode="decimal" bind:value={form.saved} /></label><label>เป้าหมาย (บาท)<input class="field" inputmode="decimal" bind:value={form.target} /></label><button class="hm-add" type="submit">บันทึก</button></form></details></article>{/each}</section><p class="hm-note">เป้าหมายเป็นการแบ่งเงินตัวอย่างไว้ติดตาม ไม่ได้เพิ่มยอดสินทรัพย์รวมโดยอัตโนมัติ</p>{#if notice}<p class="hm-notice" role="status">{notice}</p>{/if}</div>