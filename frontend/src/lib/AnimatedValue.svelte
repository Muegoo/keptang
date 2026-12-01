<script lang="ts">
  import { getContext, onDestroy, onMount, untrack, type Snippet } from "svelte";
  import { Tween } from "svelte/motion";
  import { cubicOut } from "svelte/easing";

  let { value, children }: { value: number; children: Snippet<[number]> } = $props();
  const motion = getContext<{ readonly replay: number }>("motion");
  const progress = new Tween(1);
  let from = $state(0);
  let target = $state(0);
  let ready = $state(false);
  let reduced = $state(false);
  let visible = $state(true);
  let lastReplay = -1;
  let generation = 0;
  let displayed = $derived(ready ? from + (target - from) * progress.current : value);

  onMount(() => {
    const query = window.matchMedia("(prefers-reduced-motion: reduce)");
    const update = () => { reduced = query.matches; visible = document.visibilityState === "visible"; };
    update();
    query.addEventListener("change", update);
    document.addEventListener("visibilitychange", update);
    return () => { query.removeEventListener("change", update); document.removeEventListener("visibilitychange", update); };
  });

  $effect(() => {
    const next = Number.isFinite(value) ? value : 0;
    const replay = motion?.replay ?? 0;
    const restarting = replay !== lastReplay;
    lastReplay = replay;
    const current = untrack(() => displayed);
    ready = true;
    const id = ++generation;
    if (reduced || !visible) {
      from = next;
      target = next;
      void progress.set(1, { duration: 0 });
      return;
    }
    from = restarting ? 0 : current;
    target = next;
    void progress.set(0, { duration: 0 }).then(() => {
      if (id === generation) return progress.set(1, { duration: 450, easing: cubicOut });
    });
  });

  onDestroy(() => {
    generation++;
    void progress.set(1, { duration: 0 });
  });
</script>

{@render children(displayed)}
