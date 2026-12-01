<script lang="ts">
  import { getContext } from 'svelte';
  import Icon from '#lib/Icon.svelte';
  import { page } from '$app/state';
  import { demo } from '#lib/demo.svelte';
  import { slipImports } from '#lib/slip-imports.svelte';
  import { dateFromKey, formatMoney } from '#lib/model';
  const shell = getContext<{ href: (path: string) => string }>('shell');
  let transaction = $derived(demo.transactions.find(t => t.id === page.params.id));
  let evidence = $derived(slipImports.state.items.find(item => item.transactionId === page.params.id && item.status === 'saved'));
  const labels = { expense: 'รายจ่าย', income: 'รายรับ', transfer: 'โอนเงิน' };
  function originalAmount(value: string | null) { return value && /^\d+$/.test(value) ? formatMoney(BigInt(value), demo.showDecimals) : 'ไม่พบ'; }
  function account(id: string | undefined) { return demo.accounts.find(a => a.id === id)?.name ?? 'ไม่พบบัญชี'; }
</script>
<div class="detail-page">
  {#if transaction}
    <div class="detail-statement"><div class="detail-toolbar"><a class="detail-back" href={shell.href('/summary#transactions')} aria-label="กลับไปรายการในสรุป" title="กลับไปรายการในสรุป"><Icon name="arrow-left" size={22} strokeWidth={2.1} /></a></div><div class="detail-primary"><div class="detail-title"><div><span>{labels[transaction.direction]}</span><h1>{transaction.merchant}</h1></div><span class="detail-saved">บันทึกแล้ว</span></div>
      <strong class="detail-amount" class:expense={transaction.direction === 'expense'} class:income={transaction.direction === 'income'} class:transfer={transaction.direction === 'transfer'}>{transaction.direction === 'expense' ? '−' : transaction.direction === 'income' ? '+' : ''}{demo.hideBalances ? '••••••' : formatMoney(transaction.amountSatang, demo.showDecimals)}</strong>
      <p class="detail-date">{new Intl.DateTimeFormat('th-TH', { day: 'numeric', month: 'long', year: 'numeric' }).format(dateFromKey(transaction.date))}</p>
      <section class="detail-group"><h2>รายละเอียดรายการ</h2><dl>{#if transaction.direction !== 'transfer'}<div><dt>หมวดหมู่</dt><dd>{transaction.category}</dd></div>{/if}<div><dt>{transaction.direction === 'income' ? 'บัญชีรับเงิน' : 'บัญชีต้นทาง'}</dt><dd>{account(transaction.accountId)}</dd></div>{#if transaction.direction === 'transfer'}<div><dt>บัญชีปลายทาง</dt><dd>{account(transaction.toAccountId)}</dd></div>{/if}</dl></section>
      <a class="action-button primary" href={shell.href(`/transactions?edit=${encodeURIComponent(transaction.id)}&return=detail`)}>แก้ไขรายการ</a></div>
      <section class="detail-provenance"><h2>ที่มาของรายการ</h2><p>{transaction.source === 'document' ? 'จากสลิป' : transaction.source === 'manual' ? 'กรอกเอง' : 'ข้อมูลตัวอย่าง'}</p>{#if transaction.reference && !demo.hideBalances}<dl><div><dt>เลขอ้างอิง</dt><dd>{transaction.reference}</dd></div></dl>{/if}
      {#if transaction.source === 'document'}<div class="detail-evidence"><h3>ข้อมูลที่อ่านจากสลิป</h3>{#if demo.hideBalances}<p>ซ่อนภาพและข้อมูลสลิปขณะซ่อนยอดเงิน</p>{:else if evidence?.document}<p>ข้อมูลต้นฉบับอาจต่างจากรายการที่แก้ไขแล้ว</p>{#if evidence.previewUrl}<img src={evidence.previewUrl} alt="ภาพสลิปต้นฉบับ" />{:else}<p>ภาพสลิปไม่พร้อมใช้งาน</p>{/if}<dl><div><dt>จำนวนเงินจากสลิป</dt><dd>{originalAmount(evidence.document.document.amount_satang)}</dd></div><div><dt>เลขอ้างอิงจากสลิป</dt><dd>{evidence.document.document.reference || 'ไม่พบ'}</dd></div></dl>{:else}<p>ภาพและข้อมูลสลิปไม่พร้อมใช้งานในหน้านี้</p>{/if}</div>{/if}</section></div>
  {:else}<section class="detail-main"><h1>ไม่พบรายการ</h1><p>รายการนี้อาจไม่มีในข้อมูลตัวอย่างปัจจุบัน</p><a class="action-button" href={shell.href('/summary#transactions')}>กลับไปรายการในสรุป</a></section>{/if}
</div>
<style>
  .detail-page { max-width: 960px; margin: auto; }
  .detail-back { width: 44px; height: 44px; display: inline-flex; align-items: center; justify-content: center; border: 1px solid var(--rule); border-radius: 8px; background: var(--surface); color: var(--ink); }
  .detail-toolbar { grid-column: 1 / -1; }
  .detail-statement, .detail-main { background: var(--surface); border: 1px solid var(--rule); border-radius: 12px; padding: var(--b-space-6); }
  .detail-statement { display: grid; grid-template-columns: minmax(0, 1.2fr) minmax(0, .8fr); gap: var(--b-space-4) var(--b-space-6); }
  .detail-primary, .detail-provenance, .detail-title > div { min-width: 0; }
  .detail-title { display: flex; justify-content: space-between; align-items: start; gap: var(--b-space-3); }
  .detail-title span, dt, .detail-date, .detail-provenance p { color: var(--muted); font-size: 13px; }
  .detail-title h1 { margin-top: var(--b-space-1); font-size: clamp(24px, 3vw, 32px); overflow-wrap: anywhere; }
  .detail-saved { white-space: nowrap; }
  .detail-amount { display: block; margin: var(--b-space-5) 0 var(--b-space-1); font-size: clamp(28px, 4vw, 40px); font-variant-numeric: tabular-nums; overflow-wrap: anywhere; }
  .expense { color: var(--expense-strong); } .income { color: var(--income); } .transfer { color: var(--transfer); }
  .detail-group { margin: var(--b-space-6) 0; } .detail-group h2, .detail-provenance h2 { font-size: 16px; margin-bottom: var(--b-space-3); }
  .detail-provenance { border-left: 1px solid var(--rule); padding-left: var(--b-space-6); }
  dl { margin: 0; } dl div { display: flex; justify-content: space-between; gap: var(--b-space-4); padding: var(--b-space-3) 0; border-top: 1px solid var(--rule); } dt { flex: 0 0 auto; } dd { min-width: 0; margin: 0; text-align: right; overflow-wrap: anywhere; }
  .detail-evidence { margin-top: var(--b-space-6); } .detail-evidence h3 { margin-bottom: var(--b-space-2); } .detail-evidence img { display: block; max-width: 100%; max-height: 400px; object-fit: contain; margin: var(--b-space-4) 0; }
  @media (max-width: 700px) { .detail-statement { grid-template-columns: minmax(0, 1fr); padding: var(--b-space-4); } .detail-provenance { border-left: 0; border-top: 1px solid var(--rule); padding: var(--b-space-5) 0 0; } }
</style>