<script lang="ts">
  import { getContext } from "svelte";
  import { demo } from "#lib/demo.svelte";
  import { formatMoney, monthLabel, type Direction } from "#lib/model";
  import Icon from "#lib/Icon.svelte";
  import CustomSelect from "#lib/CustomSelect.svelte";
  const shell = getContext<{ href: (path: string) => string }>("shell");
  let filter = $state<"all" | Direction>("all");
  let rows = $derived(demo.transactions.filter(t => t.date.startsWith(demo.selectedMonth) && (filter === "all" || t.direction === filter)));
  const labels = { expense: "รายจ่าย", income: "รายรับ", transfer: "โอนเงิน" };
</script>
<section id="transactions" class="section transaction-list" aria-labelledby="transactions-title">
  <div class="list-heading"><div><h2 id="transactions-title">รายการในเดือน</h2><p>{monthLabel(demo.selectedMonth)}</p></div><div class="filter-label">ประเภท<CustomSelect ariaLabel="ประเภท" bind:value={filter} options={[{value:"all",label:"ทั้งหมด"},{value:"expense",label:"รายจ่าย"},{value:"income",label:"รายรับ"},{value:"transfer",label:"โอนเงิน"}]} /></div></div>
  {#each rows as transaction (transaction.id)}<a class="transaction-row" href={shell.href(`/transactions/${encodeURIComponent(transaction.id)}`)}><span class="transaction-detail-link"><strong>{transaction.merchant}</strong><span>{transaction.date} {labels[transaction.direction]} {transaction.source === "document" ? "สลิป" : transaction.source === "manual" ? "บันทึกเอง" : "ข้อมูลตัวอย่าง"}</span></span><strong class:income-amount={transaction.direction === "income"} class:expense-amount={transaction.direction === "expense"} class:transfer-amount={transaction.direction === "transfer"}>{#if transaction.direction === "transfer"}<span class="sr-only">โอนเงิน </span><Icon name="transfer" size={18} strokeWidth={2.1} />{:else}{transaction.direction === "income" ? "+" : "−"}{/if}{demo.hideBalances ? "••••••" : formatMoney(transaction.amountSatang, demo.showDecimals)}</strong></a>{:else}<p class="empty">ไม่มีรายการในเดือนนี้</p>{/each}
</section>
<style>
  .transaction-list { margin-top:16px; padding:20px; scroll-margin-top:calc(88px + env(safe-area-inset-top)); }
  .list-heading { display:flex; justify-content:space-between; align-items:end; gap:16px; margin-bottom:16px; }
  .list-heading p { margin-top:4px; color:var(--muted); font-size:13px; }
  .filter-label { display:grid; gap:4px; min-width:0; width:min(200px,50%); }
  .transaction-row { display:flex; align-items:center; min-height:44px; gap:12px; padding:12px 0; border-bottom:1px solid var(--rule); }
  .transaction-detail-link { display:grid; gap:4px; flex:1; min-width:0; }
  .transaction-detail-link strong { color:var(--blue-strong); text-decoration:underline; text-decoration-thickness:1px; text-decoration-color:color-mix(in srgb,var(--blue-strong) 35%,transparent); text-underline-offset:3px; overflow-wrap:anywhere; }
  .transaction-row:hover .transaction-detail-link strong, .transaction-row:focus-visible .transaction-detail-link strong { text-decoration-color:currentColor; }
  .transaction-row:active { opacity:.75; }
  .transaction-detail-link > span { font-size:12px; color:var(--muted); }
  .income-amount { color:var(--income); } .expense-amount { color:var(--expense-strong); } .transfer-amount { color:var(--transfer); display:inline-flex; align-items:center; gap:4px; }
  .empty { padding:12px 0; }
  @media(max-width:380px) { .transaction-list { padding:16px; } .list-heading { align-items:stretch; flex-direction:column; } .filter-label { width:100%; } }
</style>
