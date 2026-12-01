<script lang="ts">
  let { name, size = 20, strokeWidth = 1.7 }: { name: string; size?: number; strokeWidth?: number } = $props();
</script>

<svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width={strokeWidth} stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
  {#if name === "home" || name === "overview"}
    <path d="M3.5 10.5 10.9 4a1.7 1.7 0 0 1 2.2 0l7.4 6.5M4.5 9.7v9.1A1.2 1.2 0 0 0 5.7 20h12.6a1.2 1.2 0 0 0 1.2-1.2V9.7" /><path d="M9 20v-5a1 1 0 0 1 1-1h4a1 1 0 0 1 1 1v5" />
  {:else if name === "wallet" || name === "pockets"}
    <rect x="3" y="5" width="18" height="15" rx="3" /><path d="M3 9h18M15 14h3" />
  {:else if name === "chart" || name === "summary"}
    <path d="M4 19.5h16M5 16V9M10 16V4M15 16v-5M20 16V7" />
  {:else if name === "settings"}
    <path d="M12 8.5a3.5 3.5 0 1 0 0 7 3.5 3.5 0 0 0 0-7Z" /><path d="M18.1667 14.5a1.375 1.375 0 0 0 .275 1.5167l.05.05a1.6667 1.6667 0 1 1-2.3583 2.3583l-.05-.05a1.375 1.375 0 0 0-1.5167-.275h-.075a1.375 1.375 0 0 0-.8333 1.2583V19.5a1.6667 1.6667 0 1 1-3.3333 0v-.075a1.375 1.375 0 0 0-.9-1.2583 1.375 1.375 0 0 0-1.5167.275l-.05.05a1.6667 1.6667 0 1 1-2.3583-2.3583l.05-.05a1.375 1.375 0 0 0 .275-1.5167v-.075a1.375 1.375 0 0 0-1.2583-.8333H4.5a1.6667 1.6667 0 1 1 0-3.3333h.075a1.375 1.375 0 0 0 1.2583-.9 1.375 1.375 0 0 0-.275-1.5167l-.05-.05a1.6667 1.6667 0 1 1 2.3583-2.3583l.05.05a1.375 1.375 0 0 0 1.5167.275h.075a1.375 1.375 0 0 0 .8333-1.2583V4.5a1.6667 1.6667 0 1 1 3.3333 0v.075a1.375 1.375 0 0 0 .9 1.2583 1.375 1.375 0 0 0 1.5167-.275l.05-.05a1.6667 1.6667 0 1 1 2.3583 2.3583l-.05.05a1.375 1.375 0 0 0-.275 1.5167v.075a1.375 1.375 0 0 0 1.2583.8333H19.5a1.6667 1.6667 0 1 1 0 3.3333h-.075a1.375 1.375 0 0 0-1.2583.9z" />
  {:else if name === "receipt"}
    <path d="M6 3.5h12v17l-3-1.7-3 1.7-3-1.7-3 1.7zM9 8h6M9 12h6M9 16h3" />
  {:else if name === "repeat"}
    <path d="M17 3.5 20 6.5l-3 3M20 6.5H8a4 4 0 0 0-4 4M7 20.5 4 17.5l3-3M4 17.5h12a4 4 0 0 0 4-4" />
  {:else if name === "car"}
    <path d="m5 11 1.5-4a2 2 0 0 1 1.9-1.3h7.2A2 2 0 0 1 17.5 7l1.5 4M5 11h14a1.5 1.5 0 0 1 1.5 1.5V18H3.5v-5.5A1.5 1.5 0 0 1 5 11ZM6 18v1.5M18 18v1.5M7 14.5h.01M17 14.5h.01" />
  {:else if name === "edit"}
    <path d="m4 20 4.4-.9L19 8.5a2.1 2.1 0 0 0-3-3L5.4 16.1 4 20ZM14.5 7l3 3" />
  {:else if name === "trash"}
    <path d="M4.5 7h15M9 7V4.5h6V7m-9 0 .8 12a1.5 1.5 0 0 0 1.5 1.5h7.4a1.5 1.5 0 0 0 1.5-1.5L18 7M10 11v5.5M14 11v5.5" />
  {:else if name === "plus"}
    <path d="M12 5v14M5 12h14" />
  {:else if name === "arrow-left"}
    <path d="M19 12H5m6-6-6 6 6 6" />
  {:else if name === "left"}
    <path d="m15 18-6-6 6-6" />
  {:else if name === "right"}
    <path d="m9 18 6-6-6-6" />
  {:else if name === "down"}
    <path d="m6 9 6 6 6-6" />
  {:else if name === "calendar"}
    <rect x="4" y="5" width="16" height="15" rx="2" /><path d="M8 3v4M16 3v4M4 10h16" />
  {:else if name === "sun"}
    <circle cx="12" cy="12" r="4" /><path d="M12 2v2m0 16v2M4.9 4.9l1.4 1.4m11.4 11.4 1.4 1.4M2 12h2m16 0h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4" />
  {:else if name === "moon"}
    <path d="M20.5 14A8.5 8.5 0 0 1 10 3.5 8.5 8.5 0 1 0 20.5 14Z" />
  {:else if name === "transfer"}
    <path d="M7 7h13m0 0-3-3m3 3-3 3M17 17H4m0 0 3-3m-3 3 3 3" />
  {:else if name === "shield"}
    <path d="m12 3 6.7 2.6A2 2 0 0 1 20 7.5V11c0 4.7-3.1 7.8-7.3 9.8a1.6 1.6 0 0 1-1.4 0C7.1 18.8 4 15.7 4 11V7.5a2 2 0 0 1 1.3-1.9L12 3Z" /><path d="m9 12 2 2 4-4" />
  {:else if name === "plane"}
    <path d="M3.8 11.2 18.4 5a1 1 0 0 1 1.3 1.3L13.5 20l-2.7-7-7-1.3a.8.8 0 0 1 0-1.5Z" /><path d="m10.8 13.2 5-5" />
  {:else if name === "income"}
    <path d="M4 15v4h16v-4M12 3v11m-4-4 4 4 4-4" />
  {:else if name === "expense"}
    <path d="M4 15v4h16v-4M12 14V3m-4 4 4-4 4 4" />
  {:else if name === "arrow-up"}
    <path d="M12 19V5m-6 6 6-6 6 6" />
  {:else if name === "arrow-down"}
    <path d="M12 5v14m6-6-6 6-6-6" />
  {:else if name === "close"}
    <path d="m18 6-12 12M6 6l12 12" />
  {:else if name === "check"}
    <path d="m5 12 4 4L19 6" />
  {:else if name === "camera"}
    <path d="M4 8.5A2.5 2.5 0 0 1 6.5 6h2l1.4-2h4.2l1.4 2h2A2.5 2.5 0 0 1 20 8.5v9a2.5 2.5 0 0 1-2.5 2.5h-11A2.5 2.5 0 0 1 4 17.5z" /><circle cx="12" cy="13" r="3.5" />
  {:else if name === "refresh"}
    <path d="M20 11a8 8 0 1 0 2 5.3M20 4v7h-7" />
  {/if}
</svg>
