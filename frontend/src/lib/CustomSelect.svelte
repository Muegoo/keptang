<script lang="ts">
  import { onDestroy, tick } from "svelte";
  import ControlPopover from "#lib/ControlPopover.svelte";
  import Icon from "#lib/Icon.svelte";
  type Option = { value: string; label: string; disabled?: boolean };
  let { value = $bindable(""), options, disabled = false, id, name, ariaLabel, ariaDescribedby, onchange }: { value: string; options: Option[]; disabled?: boolean; id?: string; name?: string; ariaLabel?: string; ariaDescribedby?: string; onchange?: (value: string) => void } = $props();
  let open = $state(false); let anchor = $state<HTMLButtonElement>(); let active = $state(0); let prefix = ""; let timer: ReturnType<typeof setTimeout>;
  onDestroy(() => clearTimeout(timer));
  let label = $derived(options.find(o => o.value === value)?.label ?? "เลือก");
  function choose(index: number) { const option = options[index]; if (!option || option.disabled) return; value = option.value; onchange?.(value); open = false; anchor?.focus(); }
  function move(index: number, step: number) { if (!options.length) return; for (let n = 0; n < options.length; n++) { index = (index + options.length) % options.length; if (!options[index].disabled) { active = index; void tick().then(() => scrollActive()); return; } index += step; } }
  const idBase = $props.id();
  function scrollActive() { const option = document.getElementById(`${idBase}-${active}`); const list = option?.parentElement?.parentElement; if (option && list) { const top = option.offsetTop; if (top < list.scrollTop) list.scrollTop = top; else if (top + option.offsetHeight > list.scrollTop + list.clientHeight) list.scrollTop = top + option.offsetHeight - list.clientHeight; } }
  function keys(e: KeyboardEvent) { if (e.key === "Escape") return; if (["ArrowDown","ArrowUp","Home","End"].includes(e.key)) { e.preventDefault(); if (!open) open = true; move(e.key === "Home" ? 0 : e.key === "End" ? options.length - 1 : active + (e.key === "ArrowDown" ? 1 : -1), e.key === "ArrowUp" || e.key === "End" ? -1 : 1); } else if ((e.key === "Enter" || e.key === " ") && open) { e.preventDefault(); choose(active); } else if (e.key.length === 1 && e.key !== " ") { prefix += e.key.toLocaleLowerCase(); clearTimeout(timer); timer = setTimeout(() => prefix = "", 700); const i = options.findIndex(o => !o.disabled && o.label.toLocaleLowerCase().startsWith(prefix)); if (i >= 0) { open = true; move(i, 1); } } }
  function toggle() { if (anchor?.matches(":disabled")) return; active = Math.max(0, options.findIndex(o => o.value === value)); open = !open; }
</script>
<button bind:this={anchor} {id} type="button" class="custom-field" role="combobox" aria-label={ariaLabel} aria-describedby={ariaDescribedby} aria-expanded={open} aria-controls={idBase} aria-activedescendant={open ? `${idBase}-${active}` : undefined} aria-haspopup="listbox" {disabled} onclick={toggle} onkeydown={keys}><span>{label}</span><Icon name="down" size={20} /></button>
{#if name}<input type="hidden" {name} {value} />{/if}
<ControlPopover bind:open {anchor} onopen={scrollActive}><div id={idBase} role="listbox" tabindex="-1" aria-label={ariaLabel} onkeydown={keys}>{#each options as option, index}<button id={`${idBase}-${index}`} type="button" role="option" aria-selected={option.value === value} tabindex="-1" disabled={option.disabled} class:active={index === active} onclick={() => choose(index)} onmousemove={() => active = index}><span>{option.label}</span>{#if option.value === value}<Icon name="check" size={18} />{/if}</button>{/each}</div></ControlPopover>
<style>
.custom-field { width:100%; min-width:0; height:48px; display:flex; align-items:center; justify-content:space-between; gap:12px; padding:0 12px; border:1px solid var(--control-border, var(--rule)); border-radius:8px; background:var(--surface); color:var(--ink); font:inherit; font-size:16px; text-align:left; } .custom-field span { overflow:hidden; text-overflow:ellipsis; white-space:nowrap; } .custom-field:disabled { opacity:1; background:var(--ground); color:var(--muted); cursor:not-allowed; } [role=listbox] { display:grid; } [role=option] { display:flex; justify-content:space-between; align-items:center; min-height:44px; padding:8px 12px; border:0; border-radius:7px; background:transparent; color:inherit; font:inherit; text-align:left; white-space:normal; overflow-wrap:anywhere; } [role=option].active { background:var(--ground); }
</style>
