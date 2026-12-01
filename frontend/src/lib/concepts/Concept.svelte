<script lang="ts">
  import Icon from '#lib/Icon.svelte';
  import { demo } from '#lib/demo.svelte';
  import { addMonths, dayKey, dateFromKey, formatMoney, formatBahtInput, monthGrid, monthKey, monthLabel, parseBaht, percent } from '#lib/model';
  import './concepts.css';
  let { variant }: { variant: 'a' | 'b' } = $props();
  const transactions = demo.transactions.map(t => ({ ...t }));
  const pockets = demo.pockets.map(p => ({ ...p }));
  let month = $state(demo.selectedMonth);
  let selected = $state(demo.selectedDate);
  let budget = $state(demo.monthlyBudgetSatang);
  let budgetInput = $state(formatBahtInput(demo.monthlyBudgetSatang));
  let hidden = $state(false);
  let dark = $state(false);
  let error = $state('');
  let panel = $state<'day' | 'list' | 'goals' | 'settings' | null>(null);
  let dialog: HTMLDialogElement;
  let rows = $derived(transactions.filter(t => t.date.startsWith(month)));
  let expense = $derived(rows.reduce((sum, t) => sum + (t.direction === 'expense' ? t.amountSatang : 0n), 0n));
  let cells = $derived(monthGrid(month));
  let selectedRows = $derived(transactions.filter(t => t.date === selected));
  let progress = $derived(Math.max(0, Math.min(100, percent(expense, budget))));
  const weekdays = ['จ', 'อ', 'พ', 'พฤ', 'ศ', 'ส', 'อา'];
  const labels = { expense: 'รายจ่าย', income: 'รายรับ', transfer: 'โอนเงิน' };
  function dayExpense(key: string) { return transactions.reduce((sum, t) => sum + (t.date === key && t.direction === 'expense' ? t.amountSatang : 0n), 0n); }
  function money(value: bigint, decimals = true) { return hidden ? '••••••' : formatMoney(value, decimals); }
  function open(which: typeof panel) { panel = which; dialog.showModal(); }
  function choose(date: Date) { selected = dayKey(date); month = monthKey(date); open('day'); }
  function changeMonth(offset: number) { month = addMonths(month, offset); selected = month + '-01'; }
  function saveBudget(event: SubmitEvent) { event.preventDefault(); const value = parseBaht(budgetInput); if (value === null || value <= 0n) { error = 'กรุณาระบุงบมากกว่า 0 บาท โดยใช้ทศนิยมไม่เกิน 2 ตำแหน่ง'; return; } budget = value; error = ''; dialog.close(); }
  function source(value: string | undefined) { return value === 'manual' ? 'บันทึกเอง' : value === 'document' ? 'สลิป' : 'ข้อมูลตัวอย่าง'; }
</script>

<div class:concept-a={variant === 'a'} class:concept-b={variant === 'b'} class:concept-dark={dark} class="concept">
  <main class="concept-screen">
    <header class="concept-header">
      <div class="concept-top"><strong>Keptang</strong><span>ข้อมูลตัวอย่าง</span></div>
      <div class="concept-metrics">
        <div><span>งบคงเหลือเดือนนี้</span><strong>{money(budget - expense)}</strong></div>
        <div><span>รายจ่ายเดือนนี้</span><strong>{money(expense)}</strong></div>
      </div>
      <div class="concept-budget"><div><span>ใช้ไปจากงบ {money(budget)}</span><span>{hidden ? 'ซ่อนยอด' : `${progress.toFixed(0)}%`}</span></div><div class="concept-track"><span style:transform={`scaleX(${progress / 100})`}></span></div></div>
    </header>
    <section class="concept-calendar" aria-label="ปฏิทินรายจ่าย">
      <div class="concept-calendar-heading"><div><h1>ปฏิทินรายจ่าย</h1><p>รายจ่ายต่อวัน (บาท)</p></div><div class="concept-month"><button type="button" aria-label="เดือนก่อนหน้า" onclick={() => changeMonth(-1)}><Icon name="left" /></button><strong>{monthLabel(month)}</strong><button type="button" aria-label="เดือนถัดไป" onclick={() => changeMonth(1)}><Icon name="right" /></button></div></div>
      <div class="concept-grid">
        {#each weekdays as weekday}<span class="concept-weekday">{weekday}</span>{/each}
        {#each cells as cell}
          {@const key = dayKey(cell)}{@const amount = dayExpense(key)}
          <button type="button" class="concept-day" class:adjacent={monthKey(cell) !== month} class:selected={key === selected} class:spent={amount > 0n} aria-pressed={key === selected} aria-label={`${new Intl.DateTimeFormat('th-TH', { day: 'numeric', month: 'long', year: 'numeric' }).format(cell)} รายจ่าย ${money(amount)}`} onclick={() => choose(cell)}><span>{cell.getDate()}</span><small>{amount > 0n ? (hidden ? '••••' : formatMoney(amount, false).replace('฿', '')) : ''}</small></button>
        {/each}
      </div>
    </section>
    <nav class="concept-nav" aria-label="เมนูหลัก">
      <button type="button" aria-current="page"><span class="nav-icon"><Icon name="home" /></span>ภาพรวม</button>
      <button type="button" onclick={() => open('list')}><span class="nav-icon"><Icon name="receipt" /></span>รายการ</button>
      <button type="button" onclick={() => open('goals')}><span class="nav-icon"><Icon name="wallet" /></span>เป้าหมาย</button>
      <button type="button" onclick={() => open('settings')}><span class="nav-icon"><Icon name="settings" /></span>ตั้งค่า</button>
    </nav>
  </main>
  <dialog bind:this={dialog} class="concept-dialog" onclose={() => panel = null} aria-labelledby="concept-dialog-title">
    <div class="concept-sheet"><div class="sheet-heading"><h2 id="concept-dialog-title">{panel === 'day' ? new Intl.DateTimeFormat('th-TH', { day: 'numeric', month: 'long', year: 'numeric' }).format(dateFromKey(selected)) : panel === 'list' ? `รายการ ${monthLabel(month)}` : panel === 'goals' ? 'เป้าหมายเงินเก็บ' : 'ตั้งค่าตัวอย่าง'}</h2><button type="button" aria-label="ปิด" onclick={() => dialog.close()}><Icon name="close" /></button></div>
      {#if panel === 'day' || panel === 'list'}
        {#each panel === 'day' ? selectedRows : rows as transaction (transaction.id)}
          <div class="concept-row"><div><strong>{transaction.merchant}</strong><span>{transaction.date} {labels[transaction.direction]} {source(transaction.source)}</span></div><strong>{transaction.direction === 'expense' ? '−' : transaction.direction === 'income' ? '+' : ''}{money(transaction.amountSatang)}</strong></div>
        {:else}<p class="concept-empty">{panel === 'day' ? 'ไม่มีรายการในวันนี้' : 'ไม่มีรายการในเดือนนี้'}</p>{/each}
      {:else if panel === 'goals'}
        {#each pockets as pocket}<div class="concept-row"><div><strong>{pocket.name}</strong><span>เป้าหมาย {money(pocket.targetSatang)}</span></div><strong>{money(pocket.savedSatang)}</strong></div>{/each}
      {:else if panel === 'settings'}
        <div class="concept-settings"><label><span>ซ่อนยอดเงิน</span><input type="checkbox" bind:checked={hidden} /></label><label><span>โหมดมืด</span><input type="checkbox" bind:checked={dark} /></label><form onsubmit={saveBudget}><label for="budget">งบรายเดือน (บาท)</label><input id="budget" inputmode="decimal" bind:value={budgetInput} aria-invalid={!!error} aria-describedby={error ? 'budget-error' : undefined} />{#if error}<p id="budget-error" role="alert">{error}</p>{/if}<button type="submit">บันทึกงบตัวอย่าง</button></form></div>
      {/if}
    </div>
  </dialog>
</div>
