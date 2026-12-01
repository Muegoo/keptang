<script lang="ts">
  import { tick } from "svelte";
  import ControlPopover from "#lib/ControlPopover.svelte";
  import Icon from "#lib/Icon.svelte";
  import { parsePickerValue, pickerKey, shiftPickerMonth, monthGrid } from "#lib/date-picker-model";
  let { value = $bindable(""), mode = "date", disabled = false, id, ariaLabel, onchange }: { value: string; mode?: "date" | "month"; disabled?: boolean; id?: string; ariaLabel?: string; onchange?: (value: string) => void } = $props();
  let open = $state(false); let anchor = $state<HTMLButtonElement>(); let view = $state(new Date()); let focused = $state(new Date());
  const pickerId = $props.id();
  let parsed = $derived(parsePickerValue(value, mode));
  let display = $derived(parsed ? new Intl.DateTimeFormat("th-TH", mode === "date" ? {day:"numeric",month:"long",year:"numeric"} : {month:"short",year:"numeric"}).format(parsed) : mode === "date" ? "เลือกวันที่" : "เลือกเดือน");
  let heading = $derived(new Intl.DateTimeFormat("th-TH", {month:"long",year:"numeric"}).format(view));
  let days = $derived(monthGrid(view));
  function focusOption() { void tick().then(() => document.getElementById(`${pickerId}-${pickerKey(focused, mode)}`)?.focus()); }
  function toggle() { if (anchor?.matches(":disabled")) return; if (!open) { focused = parsed ?? new Date(); view = new Date(focused); } open = !open; }
  function navigate(offset: number) { const next = shiftPickerMonth(view, offset); const last = new Date(next); last.setMonth(last.getMonth() + 1, 0); const day = Math.min(focused.getDate(), last.getDate()); next.setDate(day); view = new Date(next); focused = next; }
  function keys(event: KeyboardEvent) {
    let next = new Date(focused);
    if (event.key === "Enter" || event.key === " ") { event.preventDefault(); select(next); return; }
    if (event.key === "PageUp" || event.key === "PageDown") { event.preventDefault(); navigate((event.key === "PageUp" ? -1 : 1) * (mode === "month" ? 12 : 1)); focusOption(); return; }
    if (mode === "date") {
      const delta = event.key === "ArrowLeft" ? -1 : event.key === "ArrowRight" ? 1 : event.key === "ArrowUp" ? -7 : event.key === "ArrowDown" ? 7 : event.key === "Home" ? -next.getDay() : event.key === "End" ? 6 - next.getDay() : null;
      if (delta === null) return; next.setDate(next.getDate() + delta);
    } else {
      const delta = event.key === "ArrowLeft" ? -1 : event.key === "ArrowRight" ? 1 : event.key === "ArrowUp" ? -3 : event.key === "ArrowDown" ? 3 : event.key === "Home" ? -next.getMonth() : event.key === "End" ? 11 - next.getMonth() : null;
      if (delta === null) return; next = shiftPickerMonth(next, delta);
    }
    event.preventDefault(); if (next.getFullYear() < 1 || next.getFullYear() > 9999) return; focused = next; view = new Date(next); focusOption();
  }
  function select(date: Date) { if (date.getFullYear() < 1 || date.getFullYear() > 9999) return; value = pickerKey(date, mode); onchange?.(value); open = false; anchor?.focus(); }
  function yearChanged(event: Event) { const input = event.currentTarget as HTMLInputElement; const year = Number(input.value) - 543; if (input.value && Number.isInteger(year) && year >= 1 && year <= 9999) { const next = new Date(view); next.setDate(1); next.setFullYear(year); view = next; focused = new Date(next); } else input.value = String(view.getFullYear() + 543); }
</script>
<button bind:this={anchor} {id} type="button" class="date-field" aria-label={ariaLabel} aria-haspopup="dialog" aria-expanded={open} aria-controls={pickerId} {disabled} onclick={toggle}><span>{display}</span><Icon name="calendar" size={20} /></button>
<ControlPopover bind:open {anchor} onopen={focusOption}><div id={pickerId} class="picker" role="dialog" aria-label={mode === "date" ? "เลือกวันที่" : "เลือกเดือน"}>
  <div class="picker-head"><button type="button" aria-label={mode === "date" ? "เดือนก่อนหน้า" : "ปีก่อนหน้า"} onclick={() => navigate(mode === "date" ? -1 : -12)}><Icon name="left" /></button><strong>{mode === "date" ? heading : view.getFullYear() + 543}</strong><button type="button" aria-label={mode === "date" ? "เดือนถัดไป" : "ปีถัดไป"} onclick={() => navigate(mode === "date" ? 1 : 12)}><Icon name="right" /></button></div>
  <label class="year">ปี พ.ศ. <input type="number" min="544" max="10542" value={view.getFullYear() + 543} onchange={yearChanged} /></label>
  {#if mode === "date"}<div class="calendar" role="group" aria-label="วันที่">{#each ["อา","จ","อ","พ","พฤ","ศ","ส"] as day}<span>{day}</span>{/each}{#each days as day}<button id={`${pickerId}-${pickerKey(day, "date")}`} type="button" onkeydown={keys} tabindex={pickerKey(day, "date") === pickerKey(focused, "date") ? 0 : -1} onfocus={() => focused = day} class:outside={day.getMonth() !== view.getMonth()} class:selected={pickerKey(day, "date") === value} onclick={() => select(day)} aria-label={new Intl.DateTimeFormat("th-TH", {day:"numeric",month:"long",year:"numeric"}).format(day)}>{day.getDate()}</button>{/each}</div>{:else}<div class="months" role="group" aria-label="เดือน">{#each Array.from({length:12}, (_, i) => i) as month}<button id={`${pickerId}-${String(view.getFullYear()).padStart(4, "0")}-${String(month + 1).padStart(2, "0")}`} type="button" onkeydown={keys} tabindex={focused.getFullYear() === view.getFullYear() && focused.getMonth() === month ? 0 : -1} onfocus={() => { const next = new Date(view); next.setDate(1); next.setMonth(month); focused = next; }} class:selected={parsed?.getFullYear() === view.getFullYear() && parsed?.getMonth() === month} onclick={() => { const day = new Date(view); day.setDate(1); day.setMonth(month); select(day); }}>{new Intl.DateTimeFormat("th-TH", {month:"short"}).format(new Date(2024, month, 1))}</button>{/each}</div>{/if}
  <button class="today" type="button" onclick={() => select(new Date())}>{mode === "date" ? "วันนี้" : "เดือนนี้"}</button>
</div></ControlPopover>
<style>
.date-field { width:100%; min-width:0; height:48px; display:flex; justify-content:space-between; align-items:center; gap:12px; padding:0 12px; border:1px solid var(--control-border, var(--rule)); border-radius:8px; background:var(--surface); color:var(--ink); font:inherit; font-size:16px; text-align:left; } .date-field:disabled { opacity:1; background:var(--ground); color:var(--muted); cursor:not-allowed; } .date-field span { overflow:hidden; text-overflow:ellipsis; white-space:nowrap; } .picker { display:grid; gap:8px; min-width:0; } .picker-head { display:flex; align-items:center; justify-content:space-between; } .picker button { border:0; background:transparent; color:inherit; font:inherit; min-height:44px; border-radius:8px; } .picker-head button { width:44px; display:grid; place-items:center; } .year { display:flex; align-items:center; justify-content:center; gap:8px; font-size:13px; } .year input { width:86px; padding:4px; border:1px solid var(--control-border, var(--rule)); border-radius:6px; background:var(--surface); color:var(--ink); font:inherit; } .calendar,.months { display:grid; grid-template-columns:repeat(7,minmax(0,1fr)); text-align:center; } .calendar span { font-size:12px; color:var(--muted); } .months { grid-template-columns:repeat(3,minmax(0,1fr)); } .picker button.outside { color:var(--muted); } .picker button.selected { background:var(--blue-strong); color:var(--surface); } .picker button:hover { background:var(--ground); } .picker button.selected:hover, .picker button.selected:focus-visible { background:var(--blue-strong); color:var(--surface); } .picker .today { color:var(--blue-strong); font-weight:600; }
</style>
