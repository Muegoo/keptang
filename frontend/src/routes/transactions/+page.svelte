<script lang="ts">
  import { validateForm } from "#lib/form-validation";
  import { getContext, untrack } from 'svelte';
  import CustomSelect from '#lib/CustomSelect.svelte';
  import DatePicker from '#lib/DatePicker.svelte';
  import { page } from '$app/state';
  import { goto } from '$app/navigation';
  import { demo, updateDemoTransaction } from '#lib/demo.svelte';
  import { apiUpdateTransaction } from '#lib/api';
  import { findCategoryId, getAuthToken } from '#lib/liff';
  import { formatMoney, formatBahtInput, parseBaht, transactionCategories, type Direction } from '#lib/model';
  const shell = getContext<{ openComposer: () => void; showNotice: (message: string) => void; href: (path: string) => string }>('shell');
  let editId = $derived(page.url.searchParams.get('edit'));
  let editing = $derived(demo.transactions.find(t => t.id === editId));
  let loaded = $state<string | null>(null);
  let direction = $state<Direction>('expense'); let amount = $state(''); let date = $state(''); let merchant = $state(''); let category = $state(''); let accountId = $state(''); let toAccountId = $state(''); let error = $state('');
  $effect(() => { const key = editId ? `${editId}:${demo.resetRevision}` : null; if (key && loaded !== key) { const record = untrack(() => demo.transactions.find(t => t.id === editId)); loaded = key; if (record) { direction = record.direction; amount = formatBahtInput(record.amountSatang); date = record.date; merchant = record.merchant; category = record.category; accountId = record.accountId; toAccountId = record.toAccountId ?? ''; error = ''; } } else if (!key) loaded = null; });
  $effect(() => { if (!editId) { const month = page.url.searchParams.get('month'); void goto(shell.href(`/summary${month ? `?month=${encodeURIComponent(month)}` : ''}#transactions`), { replace: true }); } });
  function closeEditor() { const target = page.url.searchParams.get('return') === 'detail' && editId && demo.transactions.some(t => t.id === editId) ? `/transactions/${encodeURIComponent(editId)}` : '/summary#transactions'; void goto(shell.href(target), { replace: true }); }
  function save(event: SubmitEvent) { event.preventDefault(); if (!editId) return; const value = parseBaht(amount); if (value === null || value <= 0n) { error = 'ใส่จำนวนเงินมากกว่า 0 และใช้ทศนิยมได้ไม่เกิน 2 ตำแหน่ง'; return; } const result = updateDemoTransaction(editId, { direction, amountSatang: value, date, merchant, category, accountId, toAccountId }); if (!result.ok) { error = result.message; return; } if (demo.mode === 'live') { const token = getAuthToken(); if (token) { const catId = result.transaction.direction === 'transfer' ? null : findCategoryId(result.transaction.category, result.transaction.direction); void apiUpdateTransaction(token, result.transaction, catId).catch(() => shell.showNotice('บันทึกการแก้ไขขึ้นเซิร์ฟเวอร์ไม่สำเร็จ')); } } demo.selectedDate = result.transaction.date; demo.selectedMonth = result.transaction.date.slice(0, 7); closeEditor(); shell.showNotice(demo.mode === 'live' ? 'แก้ไขรายการแล้ว' : 'แก้ไขรายการในข้อมูลตัวอย่างแล้ว'); }
</script>
<div class="page transactions-page">
  <div class="page-topline"><div><h1>รายการ</h1><p>ข้อมูลตัวอย่าง</p></div></div>
  {#if editId}
    <section class="section" aria-labelledby="edit-title"><h2 id="edit-title">แก้ไขรายการ</h2>
      {#if editing}
        <form use:validateForm class="transaction-form" onsubmit={save}>
          <div class="control-label">ประเภทรายการ<CustomSelect ariaLabel="ประเภทรายการ" bind:value={direction} onchange={(value) => category = value === 'transfer' ? '' : transactionCategories[value as Exclude<Direction, 'transfer'>][0]} options={[{value:"expense",label:"รายจ่าย"},{value:"income",label:"รายรับ"},{value:"transfer",label:"โอนเงิน"}]} /></div>
          <label>จำนวนเงิน (บาท)<input class="field" inputmode="decimal" bind:value={amount} required /></label>
          <div class="control-label">วันที่<DatePicker ariaLabel="วันที่" bind:value={date} /></div>
          {#if direction !== 'transfer'}<label>ชื่อรายการหรือร้านค้า<input class="field" bind:value={merchant} required /></label><div class="control-label">หมวดหมู่<CustomSelect ariaLabel="หมวดหมู่" bind:value={category} options={transactionCategories[direction].map(value => ({value,label:value}))} /></div>{/if}
          <div class="control-label">{direction === "income" ? "บัญชีรับเงิน" : "บัญชีต้นทาง"}<CustomSelect ariaLabel={direction === "income" ? "บัญชีรับเงิน" : "บัญชีต้นทาง"} bind:value={accountId} options={demo.accounts.map(account => ({value:account.id,label:account.name}))} /></div>
          {#if direction === 'transfer'}<div class="control-label">บัญชีปลายทาง<CustomSelect ariaLabel="บัญชีปลายทาง" bind:value={toAccountId} options={[{value:"",label:"เลือกบัญชี"}, ...demo.accounts.map(account => ({value:account.id,label:account.name}))]} /></div>{/if}
          {#if error}<p class="field-error" role="alert">{error}</p>{/if}<div class="transaction-actions"><button class="action-button" type="submit">บันทึกการแก้ไข</button><button class="action-button soft" type="button" onclick={closeEditor}>ยกเลิก</button></div>
        </form>
      {:else}<p role="alert">ไม่พบรายการนี้</p><button class="action-button soft" type="button" onclick={closeEditor}>กลับไปยังรายการ</button>{/if}
    </section>
  {/if}

</div>
<style>
  .transactions-page { display: grid; gap: 16px; }
  .transactions-page .section { padding: 20px; }
  .transaction-form { display: grid; gap: 16px; }
  .transaction-form label, .control-label { display: grid; gap: 4px; }
  .transaction-form .field { min-height: 48px; font-size: 16px; width: 100%; }
  .transaction-actions { display: flex; gap: 8px; flex-wrap: wrap; }
  @media (max-width: 380px) { .transactions-page .section { padding: 16px; } }
</style>
