<script lang="ts">
  import { getContext, onDestroy, onMount, untrack } from "svelte";
  import { Tween } from "svelte/motion";
  import { cubicOut } from "svelte/easing";

  let { value, decimals = 0 }: { value: number; decimals?: number } = $props();
  const motion = getContext<{ readonly replay: number }>("motion");
  const progress = new Tween(1);
  let from = $state(0);
  let target = $state(0);
  let reduced = $state(false);
  let visible = $state(true);
  let lastReplay = -1;
  let generation = 0;
  let displayed = $derived(from + (target - from) * progress.current);

  onMount(() => {
    const query = window.matchMedia("(prefers-reduced-motion: reduce)");
    const update = () => { reduced = query.matches; visible = document.visibilityState === "visible"; };
    update();
    query.addEventListener("change", update);
    document.addEventListener("visibilitychange", update);
    return () => { query.removeEventListener("change", update); document.removeEventListener("visibilitychange", update); };
  });

  onDestroy(() => {
    generation++;
    void progress.set(1, { duration: 0 });
  });

  $effect(() => {
    const next = value;
    const replay = motion?.replay ?? 0;
    const restarting = replay !== lastReplay;
    lastReplay = replay;
    const id = ++generation;
    if (reduced || !visible) {
      from = next;
      target = next;
      void progress.set(1, { duration: 0 });
      return;
    }
    from = restarting ? 0 : untrack(() => displayed);
    target = next;
    void progress.set(0, { duration: 0 }).then(() => {
      if (id === generation) return progress.set(1, { duration: 550, easing: cubicOut });
    });
  });
</script>

<span class="sr-only">{value.toFixed(decimals)}%</span><span aria-hidden="true">{displayed.toFixed(decimals)}%</span>
