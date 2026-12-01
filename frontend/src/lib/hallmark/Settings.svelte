<script lang="ts">
  import { getContext } from "svelte";
  import { addDemoBankAccount, demo, resetDemo } from "#lib/demo.svelte";
  import { formatMoney, parseBaht, type AccountIdentity } from "#lib/model";
  import Icon from "#lib/Icon.svelte";
  import { isBankCode } from "#lib/slip-model";

  const shell = getContext<{ setTheme: (theme: "light" | "dark") => void; showNotice: (message: string) => void }>("shell");
  let budget = $state((demo.monthlyBudgetSatang / 100n).toString());
  let budgetError = $state("");
  let bankName = $state("");
  let bankOpening = $state("0");
  let bankError = $state("");
  let identityErrors = $state<Record<string, string>>({});
  let identityDrafts = $state<Record<string, { aliases: string; bankCode: string; suffix: string }>>(Object.fromEntries(demo.accounts.filter((account) => account.kind === "bank").map((account) => [account.id, {
    aliases: account.identity?.aliases.join("\n") ?? "", bankCode: account.identity?.bankCode ?? "", suffix: account.identity?.accountSuffix ?? "",
  }])));
  let bankAccounts = $derived(demo.accounts.filter((account) => account.kind === "bank"));
  const bankOptions = [
    ["bbl", "Bangkok Bank"], ["kbank", "Kasikornbank"], ["scb", "SCB"], ["ktb", "Krungthai Bank"],
    ["ttb", "ttb"], ["bay", "Krungsri"], ["gsb", "Government Savings Bank"], ["uob", "UOB"], ["kkp", "Kiatnakin Phatra"],
  ] as const;

  function saveBudget(event: SubmitEvent) {
    event.preventDefault();
    const amount = parseBaht(budget);
    if (amount === null || amount <= 0n) {
      budgetError = "ใส่งบที่มากกว่า 0 บาท และใช้ทศนิยมได้ไม่เกิน 2 ตำแหน่ง";
      return;
    }
    demo.monthlyBudgetSatang = amount;
    budgetError = "";
    shell.showNotice("อัปเดตงบรายจ่ายในข้อมูลตัวอย่างแล้ว");
  }

  function saveIdentity(event: SubmitEvent, accountId: string) {
    event.preventDefault();
    const account = demo.accounts.find((candidate) => candidate.id === accountId && candidate.kind === "bank");
    const draft = identityDrafts[accountId];
    if (!account || !draft) return;
    const aliases = draft.aliases.split(/\r?\n/u).map((value) => value.trim()).filter(Boolean);
    if (!aliases.length) {
      identityErrors[accountId] = "เพิ่มชื่อเจ้าของบัญชีอย่างน้อยหนึ่งชื่อ";
      return;
    }
    if (aliases.length > 10 || aliases.some((alias) => Array.from(alias).length > 100)) {
      identityErrors[accountId] = "เพิ่มได้ไม่เกิน 10 ชื่อ และแต่ละชื่อต้องยาวไม่เกิน 100 ตัวอักษร";
      return;
    }
    if (new Set(aliases.map((alias) => alias.normalize("NFKC").replace(/\s+/gu, " ").toLocaleLowerCase())).size !== aliases.length) {
      identityErrors[accountId] = "มีชื่อซ้ำกันในรายการ";
      return;
    }
    if (draft.bankCode && !isBankCode(draft.bankCode)) {
      identityErrors[accountId] = "เลือกธนาคารจากรายการ";
      return;
    }
    if (draft.suffix && !/^\d{4}$/u.test(draft.suffix)) {
      identityErrors[accountId] = "ใส่เลขท้ายบัญชี 4 หลักที่มองเห็นครบ";
      return;
    }
    const identity: AccountIdentity = { aliases, bankCode: isBankCode(draft.bankCode) ? draft.bankCode : "", accountSuffix: draft.suffix };
    account.identity = identity;
    identityErrors[accountId] = "";
    shell.showNotice("บันทึกชื่อเจ้าของบัญชีในข้อมูลตัวอย่างแล้ว");
  }

  function clearIdentity(accountId: string) {
    const account = demo.accounts.find((candidate) => candidate.id === accountId && candidate.kind === "bank");
    if (!account) return;
    account.identity = { aliases: [], bankCode: "", accountSuffix: "" };
    identityDrafts[accountId] = { aliases: "", bankCode: "", suffix: "" };
    identityErrors[accountId] = "";
    shell.showNotice("ยกเลิกการจับคู่ชื่อบัญชีในข้อมูลตัวอย่างแล้ว");
  }

  function addBankAccount(event: SubmitEvent) {
    event.preventDefault();
    const name = bankName.trim();
    const openingSatang = parseBaht(bankOpening);
    if (!name || Array.from(name).length > 80) {
      bankError = "ใส่ชื่อบัญชีตัวอย่างไม่เกิน 80 ตัวอักษร";
      return;
    }
    if (openingSatang === null) {
      bankError = "ใส่ยอดเริ่มต้นตั้งแต่ 0 บาท และใช้ทศนิยมได้ไม่เกิน 2 ตำแหน่ง";
      return;
    }
    const account = addDemoBankAccount(name, openingSatang);
    identityDrafts[account.id] = { aliases: "", bankCode: "", suffix: "" };
    bankName = "";
    bankOpening = "0";
    bankError = "";
    shell.showNotice("เพิ่มบัญชีธนาคารตัวอย่างแล้ว ตั้งชื่อเจ้าของบัญชีเพื่อใช้ตรวจสลิป");
  }

  function reset() {
    if (!window.confirm("เริ่มข้อมูลตัวอย่างใหม่หรือไม่? การเปลี่ยนแปลงในหน้านี้จะหายไป")) return;
    resetDemo();
    identityDrafts = Object.fromEntries(demo.accounts.filter((account) => account.kind === "bank").map((account) => [account.id, {
      aliases: account.identity?.aliases.join("\n") ?? "", bankCode: account.identity?.bankCode ?? "", suffix: account.identity?.accountSuffix ?? "",
    }]));
    identityErrors = {};
    budget = (demo.monthlyBudgetSatang / 100n).toString();
    shell.setTheme("light");
    shell.showNotice("เริ่มข้อมูลตัวอย่างใหม่แล้ว");
  }
</script>
<div class="hm-page hm-settings">

<div class="hm-page-title"><div><h1>ตั้งค่า</h1><p>ปรับบัญชีและการแสดงผล</p></div><span>ข้อมูลตัวอย่าง</span></div>

<div class="hm-settings-layout"><aside class="hm-settings-index"><strong>ตั้งค่า</strong><a href="#hm-theme">ธีมสี</a><a href="#hm-slip">อ่านสลิป</a><a href="#hm-display">ยอดเงิน</a><a href="#hm-budget">งบรายจ่าย</a><a href="#hm-reset">ข้อมูลตัวอย่าง</a></aside><section class="settings-stack" aria-label="การตั้งค่า prototype">
  <section id="hm-theme" class="section settings-panel">
    <div class="settings-heading"><span class="settings-icon"><Icon name="sun" size={20} /></span><div><h2>ธีมสี</h2><p class="small muted">เลือกความสว่างที่สบายตา</p></div></div>
    <div class="segmented-choice" role="group" aria-label="เลือกธีมสี"><button type="button" aria-pressed={demo.theme === "light"} onclick={() => shell.setTheme("light")}><Icon name="sun" size={17} />สว่าง</button><button type="button" aria-pressed={demo.theme === "dark"} onclick={() => shell.setTheme("dark")}><Icon name="moon" size={17} />มืด</button></div>
  </section>

  <section id="hm-slip" class="section settings-panel slip-settings">
    <div class="settings-heading"><span class="settings-icon blue-icon"><Icon name="receipt" size={20} /></span><div><h2>อ่านสลิปและจับคู่บัญชี</h2><p class="small muted">ตั้งชื่อเจ้าของบัญชีให้ตรงกับชื่อเต็มที่ปรากฏบนสลิป</p></div></div>
    {#each bankAccounts as account (account.id)}
      {@const draft = identityDrafts[account.id]}
      {#if draft}
        <form class="identity-form" onsubmit={(event) => saveIdentity(event, account.id)}>
          <div class="identity-title"><strong>{account.name}</strong><span>ยอดเริ่มต้นข้อมูลตัวอย่าง {formatMoney(account.openingSatang)}</span></div>
          <label class="field-label">ชื่อเจ้าของบัญชี (หนึ่งชื่อต่อบรรทัด)<textarea class="field identity-aliases" maxlength="1100" value={draft.aliases} oninput={(event) => identityDrafts[account.id].aliases = event.currentTarget.value} placeholder="เช่น คุณ มีนา\nมีนา ใจดี"></textarea></label>
          <div class="identity-fields">
            <label class="field-label">ธนาคาร (ไม่บังคับ)<select class="field" value={draft.bankCode} onchange={(event) => identityDrafts[account.id].bankCode = event.currentTarget.value}><option value="">ยังไม่ระบุธนาคาร</option>{#each bankOptions as [code, label]}<option value={code}>{label}</option>{/each}</select></label>
            <label class="field-label">เลขท้ายบัญชีที่มองเห็นครบ 4 หลัก (ไม่บังคับ)<input class="field numeric" inputmode="numeric" maxlength="4" pattern="[0-9]{4}" value={draft.suffix} oninput={(event) => identityDrafts[account.id].suffix = event.currentTarget.value} placeholder="1234" /></label>
          </div>
          {#if identityErrors[account.id]}<p class="field-error" role="alert">{identityErrors[account.id]}</p>{/if}
          <div class="identity-actions"><span>ใช้เฉพาะชื่อเต็มและเลขท้าย 4 หลัก ไม่มีการเก็บเลขบัญชีเต็ม</span><div class="identity-buttons">{#if account.identity?.aliases.length}<button class="action-button identity-clear" type="button" onclick={() => clearIdentity(account.id)}>ยกเลิกการจับคู่บัญชีนี้</button>{/if}<button class="action-button primary" type="submit"><Icon name="check" size={17} />บันทึกชื่อบัญชี</button></div></div>
        </form>
      {/if}
    {/each}
    <form class="new-bank-form" onsubmit={addBankAccount}>
      <div><strong>เพิ่มบัญชีธนาคารตัวอย่าง</strong><p class="small muted">ยอดเริ่มต้นตั้งได้เอง ค่าเริ่มต้นคือ 0 บาท</p></div>
      <label class="field-label">ชื่อบัญชี<input class="field" maxlength="80" value={bankName} oninput={(event) => bankName = event.currentTarget.value} placeholder="เช่น บัญชีเงินออม" /></label>
      <label class="field-label">ยอดเริ่มต้น (บาท)<input class="field numeric" inputmode="decimal" value={bankOpening} oninput={(event) => bankOpening = event.currentTarget.value} /></label>
      {#if bankError}<p class="field-error" role="alert">{bankError}</p>{/if}
      <button class="action-button" type="submit"><Icon name="plus" size={17} />เพิ่มบัญชี</button>
    </form>
    <div class="default-categories">
      <div><strong>หมวดหมู่เริ่มต้นสำหรับรายการที่อ่านได้</strong><p class="small muted">ปล่อยว่างไว้เพื่อให้ตรวจและเลือกเองก่อนบันทึกอัตโนมัติ</p></div>
      <div class="identity-fields">
        <label class="field-label">รายจ่าย<select class="field" bind:value={demo.slipDefaults.expenseCategory}><option value="">ยังไม่เลือก</option><option>อาหาร</option><option>เดินทาง</option><option>บ้าน</option><option>สุขภาพ</option><option>ความสุข</option></select></label>
        <label class="field-label">รายรับ<select class="field" bind:value={demo.slipDefaults.incomeCategory}><option value="">ยังไม่เลือก</option><option>เงินเดือน</option><option>งานเสริม</option><option>ของขวัญ</option></select></label>
      </div>
    </div>
    <p class="settings-hint">การอ่านสลิปใช้ local OCR helper ที่เครื่องนี้ ส่วนรายการ บัญชี และการตั้งค่าทั้งหมดอยู่ในหน่วยความจำของ prototype และหายเมื่อรีเฟรชหรือเริ่มข้อมูลใหม่</p>
  </section>

  <section id="hm-display" class="section settings-panel">
    <div class="settings-heading"><span class="settings-icon blue-icon"><Icon name="wallet" size={20} /></span><div><h2>ยอดเงิน</h2><p class="small muted">ตั้งค่าการแสดงตัวเลขบนทุกหน้า</p></div></div>
    <label class="setting-row"><span><strong>ซ่อนยอดเงิน</strong><small>ซ่อนยอดบนหน้าหลัก ปฏิทิน และสรุป</small></span><input class="toggle" type="checkbox" bind:checked={demo.hideBalances} aria-label="ซ่อนยอดเงินทุกหน้า" /></label>
    <label class="setting-row"><span><strong>แสดงทศนิยมสองตำแหน่ง</strong><small>แสดงจำนวนเงินในรูปแบบบาทและสตางค์</small></span><input class="toggle" type="checkbox" bind:checked={demo.showDecimals} aria-label="แสดงทศนิยมสองตำแหน่ง" /></label>
  </section>

  <section id="hm-budget" class="section settings-panel">
    <div class="settings-heading"><span class="settings-icon coral-icon"><Icon name="chart" size={20} /></span><div><h2>งบรายจ่ายต่อเดือน</h2><p class="small muted">ใช้รายจ่ายของเดือนที่เลือกมาเทียบกับงบนี้</p></div></div>
    <form class="budget-form" onsubmit={saveBudget}><label class="field-label">งบรายจ่าย (บาท)<input class="field numeric" inputmode="decimal" bind:value={budget} aria-describedby={budgetError ? "budget-error" : undefined} /></label><button class="action-button primary" type="submit"><Icon name="check" size={17} />บันทึกงบ</button>{#if budgetError}<p id="budget-error" class="field-error" role="alert">{budgetError}</p>{/if}</form>
    <p class="settings-hint">งบนี้เป็นตัวอย่างและไม่ได้ส่งข้อมูลไปยังบริการอื่น</p>
  </section>

  <section id="hm-reset" class="section reset-panel">
    <div><h2>เริ่มข้อมูลตัวอย่างใหม่</h2><p class="small muted">คืนรายการ กระเป๋า และการตั้งค่าบนหน้านี้กลับสู่ค่าเริ่มต้น</p></div>
    <button class="action-button danger-button" type="button" onclick={reset}>เริ่มใหม่</button>
  </section>
</section></div>

<p class="settings-footnote">Keptang Pocket Calendar · prototype ที่ใช้ข้อมูลตัวอย่างเท่านั้น</p>

</div>
