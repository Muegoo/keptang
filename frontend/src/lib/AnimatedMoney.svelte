<script lang="ts">
  import { getContext, onDestroy, onMount, untrack } from "svelte";
  import { Tween } from "svelte/motion";
  import { cubicOut } from "svelte/easing";
  import { formatMoney } from "#lib/model";
  import { interpolateMoney } from "#lib/money-interpolation";

  let { amount, decimals = false, hidden = false, class: className = "" }: {
    amount: bigint;
    decimals?: boolean;
    hidden?: boolean;
    class?: string;
  } = $props();

  const motion = getContext<{ readonly replay: number }>("motion");
  let lastReplay = -1;
  const progress = new Tween(1);
  let from = $state(0n);
  let target = $state(0n);
  let ready = $state(false);
  let motionGeneration = 0;
  let reducedMotion = $state(false);
  let pageVisible = $state(true);
  let lastHidden = false;
  let displayed = $derived(ready ? interpolateMoney(from, target, progress.current) : amount);

  function syncMotionPreference() {
    reducedMotion = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    pageVisible = document.visibilityState === "visible";
  }

  onMount(() => {
    const query = window.matchMedia("(prefers-reduced-motion: reduce)");
    const update = () => syncMotionPreference();
    query.addEventListener("change", update);
    document.addEventListener("visibilitychange", update);
    syncMotionPreference();
    return () => {
      query.removeEventListener("change", update);
      document.removeEventListener("visibilitychange", update);
    };
  });

  $effect(() => {
    const next = amount;
    const concealed = hidden;
    const replay = motion?.replay ?? 0;
    const restarting = replay !== lastReplay;
    lastReplay = replay;
    if (!untrack(() => ready)) {
      ready = true;
      lastHidden = concealed;
    }
    if (concealed || lastHidden || reducedMotion || !pageVisible) {
      motionGeneration += 1;
      from = next;
      target = next;
      void progress.set(1, { duration: 0 });
      lastHidden = concealed;
      return;
    }
    from = restarting ? 0n : untrack(() => displayed);
    target = next;
    const generation = ++motionGeneration;
    void progress.set(0, { duration: 0 }).then(() => {
      if (generation === motionGeneration) return progress.set(1, { duration: 450, easing: cubicOut });
    });
    lastHidden = concealed;
  });

  onDestroy(() => {
    motionGeneration += 1;
    void progress.set(1, { duration: 0 });
  });
</script>

<span class={className}>
  <span class="sr-only">{hidden ? "••••••" : formatMoney(amount, decimals)}</span>
  <span aria-hidden="true">{hidden ? "••••••" : formatMoney(displayed, decimals)}</span>
</span>
