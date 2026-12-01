<script lang="ts">
  import { tick } from "svelte";
  import type { Snippet } from "svelte";
  let { open = $bindable(false), anchor, children, onopen }: { open: boolean; anchor: HTMLButtonElement | undefined; children: Snippet; onopen?: () => void } = $props();
  let panel = $state<HTMLDivElement>();
  let style = $state("");
  function position() {
    if (!anchor || !panel) return;
    const rect = anchor.getBoundingClientRect();
    const width = Math.min(Math.max(rect.width, 280), innerWidth - 24);
    const height = Math.min(panel.scrollHeight, innerHeight - 24);
    const left = Math.max(12, Math.min(rect.left, innerWidth - width - 12));
    const top = rect.bottom + height + 8 <= innerHeight - 12 ? rect.bottom + 8 : Math.max(12, rect.top - height - 8);
    style = `left:${left}px;top:${top}px;width:${width}px;max-height:${innerHeight - 24}px`;
  }
  $effect(() => {
    if (!open || !panel) return;
    const node = panel;
    let cancelled = false;
    void tick().then(() => { if (cancelled) return; if (typeof node.showPopover === "function") { try { node.showPopover(); } catch {} } position(); onopen?.(); });
    function outside(e: PointerEvent) { if (!node.contains(e.target as Node) && !anchor?.contains(e.target as Node)) open = false; }
    function focusOutside(e: FocusEvent) { if (!node.contains(e.target as Node) && !anchor?.contains(e.target as Node)) open = false; }
    function key(e: KeyboardEvent) { if (e.key === "Escape") { e.preventDefault(); e.stopPropagation(); open = false; anchor?.focus(); } }
    document.addEventListener("pointerdown", outside, true); document.addEventListener("focusin", focusOutside, true); document.addEventListener("keydown", key, true);
    window.addEventListener("resize", position); window.addEventListener("scroll", position, true);
    return () => { cancelled = true; if (typeof node.hidePopover === "function") { try { node.hidePopover(); } catch {} } document.removeEventListener("pointerdown", outside, true); document.removeEventListener("focusin", focusOutside, true); document.removeEventListener("keydown", key, true); window.removeEventListener("resize", position); window.removeEventListener("scroll", position, true); };
  });
</script>
{#if open}<div bind:this={panel} popover="manual" class="control-popover" {style}>{@render children()}</div>{/if}
<style>
/* The popover is a noninteractive container; its children own interaction states. */
.control-popover { position: fixed; inset: auto; margin: 0; padding: 8px; overflow: auto; z-index: 100; border: 1px solid var(--rule); border-radius: 12px; background: var(--surface); color: var(--ink); box-shadow: 0 8px 24px var(--popover-shadow); box-sizing: border-box; }
@supports not selector(:popover-open) { .control-popover { display: block; } }
</style>
