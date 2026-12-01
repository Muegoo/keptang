<script lang="ts">
  import { validateForm } from "#lib/form-validation";
  import { getContext, tick } from "svelte";
  import { addDemoBankAccount, demo, resetDemo } from "#lib/demo.svelte";
  import { apiCreateBankAccount, apiPutSettings } from "#lib/api";
  import { getAuthToken } from "#lib/liff";
  import { formatMoney, parseBaht, transactionCategories, type AccountIdentity, type RecipientRule } from "#lib/model";
  import Icon from "#lib/Icon.svelte";
  import CustomSelect from "#lib/CustomSelect.svelte";
  import { slipImports } from "#lib/slip-imports.svelte";
  import { isBankCode, normalizeOwnerName } from "#lib/slip-model";

  const shell = getContext<{ setTheme: (theme: "light" | "dark") => void; showNotice: (message: string) => void }>("shell");
  let budget = $state((demo.monthlyBudgetSatang / 100n).toString());
  let budgetError = $state("");
  let budgetSaved = $state(false);
  let bankSaved = $state(false);
  let identitySaved = $state<Record<string, boolean>>({});
  let bankName = $state("");
  let bankOpening = $state("0");
  let bankError = $state("");
  let identityErrors = $state<Record<string, string>>({});
  let identityDrafts = $state<Record<string, { aliases: string; bankCode: string; suffix: string }>>(Object.fromEntries(demo.accounts.filter((account) => account.kind === "bank").map((account) => [account.id, {
    aliases: account.identity?.aliases.join("\n") ?? "", bankCode: account.identity?.bankCode ?? "", suffix: account.identity?.accountSuffix ?? "",
  }])));
  let ruleDraft = $state({ id: "", label: "", aliases: "", bankCode: "", suffix: "", category: "" });
  let ruleOpen = $state(false);
  let ruleLabelInput = $state<HTMLInputElement>();
  let addRuleButton = $state<HTMLButtonElement>();
  let ruleError = $state("");
  let resetDialog: HTMLDialogElement;
  let bankAccounts = $derived(demo.accounts.filter((account) => account.kind === "bank"));
  const bankOptions = [
    ["bbl", "Bangkok Bank"], ["kbank", "Kasikornbank"], ["scb", "SCB"], ["ktb", "Krungthai Bank"],
    ["ttb", "ttb"], ["bay", "Krungsri"], ["gsb", "Government Savings Bank"], ["uob", "UOB"], ["kkp", "Kiatnakin Phatra"],
  ] as const;

  async function focusRuleForm() {
    await tick();
    ruleLabelInput?.focus();
  }

  async function focusAddRule() {
    await tick();
    addRuleButton?.focus();
  }

  function cancelRule() {
    ruleDraft = { id: "", label: "", aliases: "", bankCode: "", suffix: "", category: "" };
    ruleError = "";
    ruleOpen = false;
    void focusAddRule();
  }

  function editRule(rule: RecipientRule) {
    ruleDraft = { id: rule.id, label: rule.label, aliases: rule.aliases.join("\n"), bankCode: rule.bankCode, suffix: rule.accountSuffix, category: rule.category };
    ruleError = "";
    ruleOpen = true;
    void focusRuleForm();
  }

  function saveRule(event: SubmitEvent) {
    event.preventDefault();
    const label = ruleDraft.label.trim();
    const aliases = ruleDraft.aliases.split(/\r?\n/u).map((value) => value.trim()).filter(Boolean);
    if (!label || Array.from(label).length > 80) { ruleError = "ใส่ชื่อรายการไม่เกิน 80 ตัวอักษร"; return; }
    if (!aliases.length || aliases.length > 10 || aliases.some((alias) => Array.from(alias).length > 100) || new Set(aliases.map(normalizeOwnerName)).size !== aliases.length) { ruleError = "ใส่ชื่อผู้รับที่ไม่ซ้ำกัน 1–10 ชื่อ แต่ละชื่อไม่เกิน 100 ตัวอักษร"; return; }
    if (ruleDraft.bankCode && !isBankCode(ruleDraft.bankCode)) { ruleError = "เลือกธนาคารจากรายการ"; return; }
    if (ruleDraft.suffix && !/^\d{4}$/u.test(ruleDraft.suffix)) { ruleError = "ใส่เลขท้ายบัญชี 4 หลักที่มองเห็นครบ"; return; }
    if (!(transactionCategories.expense as readonly string[]).includes(ruleDraft.category)) { ruleError = "เลือกหมวดหมู่รายจ่าย"; return; }
    const rule: RecipientRule = { id: ruleDraft.id || `recipient-${Date.now()}-${Math.random().toString(36).slice(2, 7)}`, label, aliases, bankCode: isBankCode(ruleDraft.bankCode) ? ruleDraft.bankCode : "", accountSuffix: ruleDraft.suffix, category: ruleDraft.category };
    const index = demo.recipientRules.findIndex((item) => item.id === rule.id);
    if (index < 0) demo.recipientRules.push(rule); else demo.recipientRules[index] = rule;
    cancelRule();
    slipImports.reassessPending();
    shell.showNotice("บันทึกกฎผู้รับในข้อมูลตัวอย่างแล้ว");
  }

  function deleteRule(id: string) {
    demo.recipientRules = demo.recipientRules.filter((rule) => rule.id !== id);
    if (ruleDraft.id === id) cancelRule(); else if (!ruleOpen) void focusAddRule();
    slipImports.reassessPending();
    shell.showNotice("ลบกฎผู้รับแล้ว");
  }

  function saveBudget(event: SubmitEvent) {
    event.preventDefault();
    const amount = parseBaht(budget);
    if (amount === null || amount <= 0n) {
      budgetError = "ใส่งบที่มากกว่า 0 บาท และใช้ทศนิยมได้ไม่เกิน 2 ตำแหน่ง";
      return;
    }
    demo.monthlyBudgetSatang = amount;
    budgetSaved = true;
    budgetError = "";
    if (demo.mode === "live") {
      const token = getAuthToken();
      if (token) {
        void apiPutSettings(token, { hideBalances: demo.hideBalances, showDecimals: demo.showDecimals, goalSatang: 0n, monthlyBudgetSatang: amount }).catch(() => shell.showNotice("บันทึกงบขึ้นเซิร์ฟเวอร์ไม่สำเร็จ"));
      }
    }
    shell.showNotice(demo.mode === "live" ? "อัปเดตงบรายจ่ายแล้ว" : "อัปเดตงบรายจ่ายในข้อมูลตัวอย่างแล้ว");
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
    identitySaved[accountId] = true;
    identityErrors[accountId] = "";
    shell.showNotice("บันทึกชื่อเจ้าของบัญชีในข้อมูลตัวอย่างแล้ว");
  }

  function clearIdentity(accountId: string) {
    const account = demo.accounts.find((candidate) => candidate.id === accountId && candidate.kind === "bank");
    if (!account) return;
    identitySaved[accountId] = false;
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
    if (demo.mode === "live") {
      const token = getAuthToken();
      if (token) {
        void apiCreateBankAccount(token, name, openingSatang).then((created) => {
          account.id = created.id;
        }).catch(() => shell.showNotice("เพิ่มบัญชีขึ้นเซิร์ฟเวอร์ไม่สำเร็จ"));
      }
    }
    bankSaved = true;
    identityDrafts[account.id] = { aliases: "", bankCode: "", suffix: "" };
    bankName = "";
    bankOpening = "0";
    bankError = "";
    shell.showNotice("เพิ่มบัญชีธนาคารตัวอย่างแล้ว ตั้งชื่อเจ้าของบัญชีเพื่อใช้ตรวจสลิป");
  }

  function openResetConfirm() {
    resetDialog.showModal();
  }

  function confirmReset() {
    const currentTheme = demo.theme;
    resetDemo();
    demo.theme = currentTheme;
    identityDrafts = Object.fromEntries(demo.accounts.filter((account) => account.kind === "bank").map((account) => [account.id, {
      aliases: account.identity?.aliases.join("\n") ?? "", bankCode: account.identity?.bankCode ?? "", suffix: account.identity?.accountSuffix ?? "",
    }]));
    identityErrors = {};
    identitySaved = {};
    bankSaved = false;
    budgetSaved = false;
    cancelRule();
    budget = (demo.monthlyBudgetSatang / 100n).toString();
    resetDialog.close();
    shell.showNotice("เริ่มข้อมูลตัวอย่างใหม่แล้ว");
  }
</script>

<div class="page-topline settings-title"><div><h1>ตั้งค่า</h1><p class="muted page-subtitle">ปรับการแสดงผลของ prototype นี้</p></div><span class="sample-badge"><span class="sample-dot"></span>ข้อมูลตัวอย่าง</span></div>

<section class="settings-stack" aria-label="การตั้งค่า prototype">
  <section class="section settings-panel">
    <div class="settings-heading"><span class="settings-icon"><Icon name="sun" size={20} /></span><div><h2>ธีมสี</h2><p class="small muted">เลือกความสว่างที่สบายตา</p></div></div>
    <div class="segmented-choice" role="group" aria-label="เลือกธีมสี"><button type="button" aria-pressed={demo.theme === "light"} onclick={() => shell.setTheme("light")}><Icon name="sun" size={17} />สว่าง</button><button type="button" aria-pressed={demo.theme === "dark"} onclick={() => shell.setTheme("dark")}><Icon name="moon" size={17} />มืด</button></div>
  </section>

  <section class="section settings-panel slip-settings">
    <div class="settings-heading"><span class="settings-icon blue-icon"><Icon name="wallet" size={20} /></span><div><h2>อ่านสลิปและจับคู่บัญชีของคุณ</h2><p class="small muted">ตั้งชื่อเจ้าของบัญชีให้ตรงกับชื่อเต็มที่ปรากฏบนสลิป</p></div></div>
    {#each bankAccounts as account (account.id)}
      {@const draft = identityDrafts[account.id]}
      {#if draft}
        <form use:validateForm class="identity-form" oninput={() => identitySaved[account.id] = false} onchange={() => identitySaved[account.id] = false} onsubmit={(event) => saveIdentity(event, account.id)}>
          <div class="identity-title"><strong>{account.name}</strong><span>ยอดเริ่มต้นข้อมูลตัวอย่าง {formatMoney(account.openingSatang)}</span></div>
          <label class="field-label">ชื่อเจ้าของบัญชี (หนึ่งชื่อต่อบรรทัด)<textarea class="field identity-aliases" maxlength="1100" value={draft.aliases} oninput={(event) => identityDrafts[account.id].aliases = event.currentTarget.value} placeholder="เช่น คุณ มีนา\nมีนา ใจดี"></textarea></label>
          <div class="identity-fields">
            <div class="field-label">ธนาคาร (ไม่บังคับ)<CustomSelect ariaLabel="ธนาคาร (ไม่บังคับ)" value={draft.bankCode} onchange={(value) => { identityDrafts[account.id].bankCode = value; identitySaved[account.id] = false; }} options={[{value:"",label:"ยังไม่ระบุธนาคาร"}, ...bankOptions.map(([value,label]) => ({value,label}))]} /></div>
            <label class="field-label">เลขท้ายบัญชีที่มองเห็นครบ 4 หลัก (ไม่บังคับ)<input class="field numeric" inputmode="numeric" maxlength="4" pattern={'[0-9]{4}'} data-validation-message="กรอกเลขท้ายบัญชีให้ครบ 4 หลัก" value={draft.suffix} oninput={(event) => identityDrafts[account.id].suffix = event.currentTarget.value} placeholder="1234" /></label>
          </div>
          {#if identitySaved[account.id]}<p class="settings-success"><Icon name="check" size={16} />บันทึกชื่อบัญชีแล้ว</p>{/if}
          {#if identityErrors[account.id]}<p class="field-error" role="alert">{identityErrors[account.id]}</p>{/if}
          <div class="identity-actions"><span>ใช้เฉพาะชื่อเต็มและเลขท้าย 4 หลัก ไม่มีการเก็บเลขบัญชีเต็ม</span><div class="identity-buttons">{#if account.identity?.aliases.length}<button class="action-button identity-clear" type="button" onclick={() => clearIdentity(account.id)}>ยกเลิกการจับคู่บัญชีนี้</button>{/if}<button class="action-button primary" type="submit"><Icon name="check" size={17} />บันทึกชื่อบัญชี</button></div></div>
        </form>
      {/if}
    {/each}
    <form use:validateForm class="new-bank-form" oninput={() => bankSaved = false} onsubmit={addBankAccount}>
      <div><strong>เพิ่มบัญชีธนาคารตัวอย่าง</strong><p class="small muted">ยอดเริ่มต้นตั้งได้เอง ค่าเริ่มต้นคือ 0 บาท</p></div>
      <label class="field-label">ชื่อบัญชี<input class="field" maxlength="80" value={bankName} oninput={(event) => bankName = event.currentTarget.value} placeholder="เช่น บัญชีเงินออม" /></label>
      <label class="field-label">ยอดเริ่มต้น (บาท)<input class="field numeric" inputmode="decimal" value={bankOpening} oninput={(event) => bankOpening = event.currentTarget.value} /></label>
      {#if bankSaved}<p class="settings-success"><Icon name="check" size={16} />เพิ่มบัญชีแล้ว</p>{/if}
      {#if bankError}<p class="field-error" role="alert">{bankError}</p>{/if}
      <button class="action-button" type="submit"><Icon name="plus" size={17} />เพิ่มบัญชี</button>
    </form>
    <div class="recipient-rules">
      <div class="recipient-heading"><span class="recipient-heading-icon"><Icon name="repeat" size={20} /></span><div><strong>กฎผู้รับรายจ่ายประจำ</strong><p class="small muted">จับคู่ชื่อผู้รับจากสลิปเพื่อเลือกชื่อรายการและหมวดหมู่ หากหลายกฎตรงกันจะให้ตรวจเอง</p></div></div>
      {#if demo.recipientRules.length === 0}<p class="small muted">ยังไม่มีกฎผู้รับ ใช้หมวดหมู่เริ่มต้นด้านล่าง</p>{/if}
      {#each demo.recipientRules as rule (rule.id)}
        <div class="recipient-row"><span class:utility={rule.category === "บ้าน"} class="recipient-avatar"><Icon name={rule.category === "เดินทาง" ? "car" : rule.category === "บ้าน" ? "home" : "receipt"} size={21} /></span><div class="recipient-copy"><div class="recipient-row-title"><strong>{rule.label}</strong><span class:utility={rule.category === "บ้าน"} class="category-pill">{rule.category}</span></div><p>{rule.aliases.join(", ")}{rule.bankCode ? ` · ${rule.bankCode.toUpperCase()}` : ""}{rule.accountSuffix ? ` · ${rule.accountSuffix}` : ""}</p></div><div class="identity-buttons recipient-actions"><button class="action-button recipient-edit" type="button" aria-label={`แก้ไข ${rule.label}`} onclick={() => editRule(rule)}><Icon name="edit" size={16} />แก้ไข</button><button class="action-button recipient-delete" type="button" aria-label={`ลบ ${rule.label}`} onclick={() => deleteRule(rule.id)}><Icon name="trash" size={16} />ลบ</button></div></div>
      {/each}
      {#if !ruleOpen}<button class="action-button recipient-add" type="button" bind:this={addRuleButton} onclick={() => { ruleOpen = true; void focusRuleForm(); }}><Icon name="plus" size={17} />เพิ่มกฎผู้รับ</button>{:else}
        <form use:validateForm class="identity-form" onsubmit={saveRule}>
          <strong>{ruleDraft.id ? "แก้ไขกฎผู้รับ" : "เพิ่มกฎผู้รับ"}</strong>
          <label class="field-label">ชื่อรายการ<input class="field" maxlength="80" bind:this={ruleLabelInput} bind:value={ruleDraft.label} placeholder="เช่น ค่ารถ" /></label>
          <label class="field-label">ชื่อเต็มของผู้รับบนสลิป (หนึ่งชื่อต่อบรรทัด)<textarea class="field identity-aliases" maxlength="1100" bind:value={ruleDraft.aliases} placeholder="ชื่อผู้รับตามสลิป"></textarea></label>
          <div class="identity-fields"><div class="field-label">ธนาคารผู้รับ (ไม่บังคับ)<CustomSelect ariaLabel="ธนาคารผู้รับ (ไม่บังคับ)" bind:value={ruleDraft.bankCode} options={[{value:"",label:"ยังไม่ระบุธนาคาร"}, ...bankOptions.map(([value,label]) => ({value,label}))]} /></div><label class="field-label">เลขท้ายบัญชีผู้รับ 4 หลัก (ไม่บังคับ)<input class="field numeric" inputmode="numeric" maxlength="4" bind:value={ruleDraft.suffix} placeholder="1234" /></label></div>
          <div class="field-label">หมวดหมู่รายจ่าย<CustomSelect ariaLabel="หมวดหมู่รายจ่าย" bind:value={ruleDraft.category} options={[{value:"",label:"เลือกหมวดหมู่"}, ...transactionCategories.expense.map(value => ({value,label:value}))]} /></div>
          {#if ruleError}<p class="field-error" role="alert">{ruleError}</p>{/if}
          <div class="identity-buttons"><button class="action-button primary" type="submit"><Icon name="check" size={17} />บันทึกกฎ</button><button class="action-button" type="button" onclick={cancelRule}>ยกเลิก</button></div>
        </form>
      {/if}
    </div>
    <div class="default-categories">
      <div><strong>หมวดหมู่เริ่มต้นสำหรับรายการที่อ่านได้</strong><p class="small muted">ปล่อยว่างไว้เพื่อให้ตรวจและเลือกเองก่อนบันทึกอัตโนมัติ</p></div>
      <div class="identity-fields">
        <div class="field-label">รายจ่าย<CustomSelect ariaLabel="รายจ่าย" bind:value={demo.slipDefaults.expenseCategory} options={[{value:"",label:"ยังไม่เลือก"}, ...transactionCategories.expense.map(value => ({value,label:value}))]} /></div>
        <div class="field-label">รายรับ<CustomSelect ariaLabel="รายรับ" bind:value={demo.slipDefaults.incomeCategory} options={[{value:"",label:"ยังไม่เลือก"}, ...transactionCategories.income.map(value => ({value,label:value}))]} /></div>
      </div>
    </div>
    <p class="settings-hint">การอ่านสลิปใช้ local OCR helper ที่เครื่องนี้ ส่วนรายการ บัญชี และการตั้งค่าทั้งหมดอยู่ในหน่วยความจำของ prototype และหายเมื่อรีเฟรชหรือเริ่มข้อมูลใหม่</p>
  </section>

  <section class="section settings-panel">
    <div class="settings-heading"><span class="settings-icon blue-icon"><Icon name="wallet" size={20} /></span><div><h2>ยอดเงิน</h2><p class="small muted">ตั้งค่าการแสดงตัวเลขบนทุกหน้า</p></div></div>
    <label class="setting-row"><span><strong>ซ่อนยอดเงิน</strong><small>ซ่อนยอดบนหน้าหลัก ปฏิทิน และสรุป</small></span><input class="toggle" type="checkbox" bind:checked={demo.hideBalances} aria-label="ซ่อนยอดเงินทุกหน้า" /></label>
    <label class="setting-row"><span><strong>แสดงทศนิยมสองตำแหน่ง</strong><small>แสดงจำนวนเงินในรูปแบบบาทและสตางค์</small></span><input class="toggle" type="checkbox" bind:checked={demo.showDecimals} aria-label="แสดงทศนิยมสองตำแหน่ง" /></label>
  </section>

  <section class="section settings-panel">
    <div class="settings-heading"><span class="settings-icon coral-icon"><Icon name="chart" size={20} /></span><div><h2>งบรายจ่ายต่อเดือน</h2><p class="small muted">ใช้รายจ่ายของเดือนที่เลือกมาเทียบกับงบนี้</p></div></div>
    <form use:validateForm class="budget-form" oninput={() => budgetSaved = false} onsubmit={saveBudget}><label class="field-label">งบรายจ่าย (บาท)<input class="field numeric" inputmode="decimal" bind:value={budget} aria-describedby={budgetError ? "budget-error" : undefined} /></label><button class="action-button primary" type="submit"><Icon name="check" size={17} />บันทึกงบ</button>{#if budgetSaved}<p class="settings-success"><Icon name="check" size={16} />บันทึกงบแล้ว</p>{/if}{#if budgetError}<p id="budget-error" class="field-error" role="alert">{budgetError}</p>{/if}</form>
    <p class="settings-hint">งบนี้เป็นตัวอย่างและไม่ได้ส่งข้อมูลไปยังบริการอื่น</p>
  </section>

  <section class="section reset-panel">
    <div><h2>เริ่มข้อมูลตัวอย่างใหม่</h2><p class="small muted">คืนรายการ กระเป๋า และการตั้งค่าบนหน้านี้กลับสู่ค่าเริ่มต้น</p></div>
    <button class="action-button danger-button" type="button" onclick={openResetConfirm}>เริ่มใหม่</button>
  </section>
</section>

<dialog class="sheet reset-confirm-dialog" bind:this={resetDialog} aria-labelledby="reset-confirm-title">
  <div class="dialog-head">
    <h2 id="reset-confirm-title">เริ่มข้อมูลตัวอย่างใหม่</h2>
    <button class="icon-button" type="button" aria-label="ปิด" onclick={() => resetDialog.close()}><Icon name="close" /></button>
  </div>
  <p class="small muted" style="margin-bottom:16px">การเปลี่ยนแปลงในข้อมูลตัวอย่างทั้งหมดจะกลับสู่ค่าเริ่มต้น (คงธีมสีที่เลือกไว้)</p>
  <div class="identity-buttons" style="justify-content:flex-end">
    <button class="action-button" type="button" onclick={() => resetDialog.close()}>ยกเลิก</button>
    <button class="action-button danger-button" type="button" onclick={confirmReset}>ยืนยันเริ่มใหม่</button>
  </div>
</dialog>

<p class="settings-footnote">Keptang Pocket Calendar · prototype ที่ใช้ข้อมูลตัวอย่างเท่านั้น</p>

<style>
  .settings-title{align-items:center}.page-subtitle{margin-top:6px;font-size:13px}.settings-stack{max-width:760px;display:grid;gap:13px}.settings-panel{padding:20px}.settings-heading{display:flex;align-items:center;gap:12px;margin-bottom:18px}.settings-heading h2{font-size:15px}.settings-heading p{margin-top:4px}.settings-icon{width:42px;height:42px;display:grid;place-items:center;border-radius:14px;background:var(--sample-bg);color:var(--sample-text)}.blue-icon{background:var(--blue-soft);color:var(--blue-strong)}.coral-icon{background:var(--expense-soft);color:var(--expense-strong)}.segmented-choice{display:grid;grid-template-columns:1fr 1fr;gap:4px;padding:3px;border:1px solid var(--rule);border-radius:14px;background:var(--ground)}.segmented-choice button{min-height:44px;display:flex;align-items:center;justify-content:center;gap:8px;border:0;border-radius:10px;background:transparent;color:var(--muted);font-size:12px;font-weight:720;transition:background-color var(--motion-control) var(--motion-ease-standard),color var(--motion-control) var(--motion-ease-standard),box-shadow var(--motion-control) var(--motion-ease-standard)}.segmented-choice button[aria-pressed=true]{background:var(--surface);color:var(--blue-strong);box-shadow:0 2px 8px rgb(15 23 42 / 8%)}
  .setting-row{min-height:64px;display:flex;align-items:center;justify-content:space-between;gap:18px;border-top:1px solid var(--rule);cursor:pointer}.setting-row span{display:grid;gap:4px}.setting-row strong{font-size:12px}.setting-row small{color:var(--muted);font-size:10px}.toggle{appearance:none;position:relative;flex:none;width:46px;height:27px;margin:0;border:0;border-radius:99px;background:var(--rule-strong);transition:background-color var(--motion-control) var(--motion-ease-standard);cursor:pointer}.toggle::after{position:absolute;left:3px;top:3px;width:21px;height:21px;content:"";border-radius:50%;background:#fff;box-shadow:0 1px 4px rgb(15 23 42 / 20%);transition:transform var(--motion-control) var(--motion-ease-out)}.toggle:checked{background:var(--blue)}.toggle:checked::after{transform:translateX(19px)}.toggle:focus-visible{outline:3px solid color-mix(in srgb,var(--blue) 75%,transparent);outline-offset:3px}
  .budget-form{display:grid;grid-template-columns:1fr auto;align-items:end;gap:12px}.budget-form .field-label{max-width:360px}.budget-form .action-button{min-width:120px}.budget-form .field-error{grid-column:1/-1}.settings-hint{margin-top:13px;padding-top:12px;border-top:1px solid var(--rule);color:var(--muted);font-size:10px}.reset-panel{max-width:760px;padding:18px 20px;display:flex;align-items:center;justify-content:space-between;gap:14px;border-color:color-mix(in srgb,var(--expense) 32%,var(--rule))}.reset-panel h2{font-size:14px}.reset-panel p{max-width:54ch;margin-top:5px}.danger-button{border-color:color-mix(in srgb,var(--expense) 40%,var(--rule));color:var(--expense-strong);background:var(--surface)}.settings-footnote{max-width:760px;margin-top:17px;color:var(--muted);font-size:10px}
  .identity-form{display:grid;gap:12px;padding:15px 0;border-top:1px solid var(--rule)}.identity-title{display:flex;align-items:center;justify-content:space-between;gap:12px}.identity-title strong,.new-bank-form>div strong,.default-categories>div:first-child strong{font-size:13px}.identity-title span,.identity-actions>span{color:var(--muted);font-size:10px}.identity-aliases{min-height:88px;padding-block:10px;resize:vertical;line-height:1.55}.identity-fields{display:grid;grid-template-columns:1fr 1fr;gap:12px}.identity-actions{display:flex;align-items:center;justify-content:space-between;gap:12px}.identity-buttons{display:flex;flex-wrap:wrap;gap:8px}.identity-buttons .action-button{min-height:44px}.new-bank-form,.default-categories{display:grid;grid-template-columns:1fr 1fr;align-items:end;gap:12px;padding-top:16px;border-top:1px solid var(--rule)}.new-bank-form>div:first-child,.new-bank-form>.field-error,.default-categories>div:first-child{grid-column:1/-1}.new-bank-form>div p,.default-categories>div:first-child p{margin-top:5px}.new-bank-form>button{justify-self:start}.default-categories{align-items:start}.slip-settings .settings-hint{font-size:11px;line-height:1.5}
  .recipient-rules{display:grid;gap:12px;padding:16px 0;border-top:1px solid var(--rule)}.recipient-rules>div:first-child p{margin-top:5px}.recipient-rules>button{justify-self:start}
  .slip-settings{--settings-primary:var(--blue-fill);--settings-card:var(--surface);--settings-inset:var(--ground);--settings-border:var(--rule);--settings-blue-text:var(--blue-strong);--settings-green-text:var(--income);--settings-danger-text:var(--expense-strong);background:var(--settings-card);border-color:var(--settings-border)}
  .slip-settings .action-button{border-radius:8px}.slip-settings .primary{background:var(--settings-primary);border-color:var(--settings-primary);color:var(--b-white)}
  :global(html[data-theme="dark"]) .slip-settings .primary{background:var(--blue-fill);border-color:var(--blue-fill)}
  .recipient-heading{display:flex;align-items:flex-start;gap:12px}.recipient-heading-icon,.recipient-avatar{display:grid;place-items:center;flex:none;width:44px;height:44px;border-radius:14px;color:var(--settings-blue-text);background:color-mix(in srgb,var(--settings-primary) 12%,var(--settings-card))}.recipient-heading p{margin-top:5px}.recipient-row{display:flex;align-items:center;gap:12px;padding:12px 0;border:0;border-bottom:1px solid var(--settings-border);border-radius:0;background:transparent}.recipient-avatar.utility{color:var(--settings-green-text);background:color-mix(in srgb,var(--income) 14%,var(--settings-card))}.recipient-copy{flex:1;min-width:0;max-width:100%}.recipient-copy p{margin-top:5px;color:var(--muted);font-size:11px;overflow-wrap:anywhere}.recipient-row-title{display:flex;align-items:center;gap:8px;flex-wrap:wrap;min-width:0}.recipient-row-title strong{min-width:0;max-width:100%;overflow-wrap:anywhere}.category-pill{padding:4px 9px;border-radius:999px;background:color-mix(in srgb,var(--settings-primary) 12%,var(--settings-card));color:var(--settings-blue-text);font-size:10px;font-weight:700}.category-pill.utility{color:var(--settings-green-text);background:color-mix(in srgb,var(--income) 14%,var(--settings-card))}.recipient-add{color:var(--settings-blue-text);border-color:var(--settings-primary);background:transparent}.recipient-edit{color:var(--settings-blue-text)}.recipient-delete{color:var(--settings-danger-text);border-color:transparent;background:color-mix(in srgb,var(--expense) 10%,var(--settings-card))}.recipient-rules .identity-form{padding:16px;border:1px solid var(--settings-border);border-radius:16px;background:var(--settings-card)}
  .new-bank-form,.recipient-rules,.default-categories{margin-top:24px;padding-top:24px}.identity-form{padding-bottom:24px}.recipient-rules{padding-bottom:0}.identity-buttons{gap:8px}.settings-success{display:flex;align-items:center;gap:6px;color:var(--settings-green-text,var(--income));font-size:12px;font-weight:700}.new-bank-form>.settings-success,.budget-form>.settings-success{grid-column:1/-1}
  :global(html[data-theme="dark"]) .settings-success{color:var(--income)}
  .identity-form + .new-bank-form{margin-top:0}
  @media(max-width:560px){.recipient-row{flex-wrap:wrap}.recipient-actions{width:100%}}
  @media(max-width:560px){.settings-title{display:block}.settings-title .sample-badge{margin-top:12px}.settings-panel{padding:17px}.reset-panel{align-items:flex-start;padding:17px}.reset-panel .action-button{min-height:44px;min-width:44px;padding:0 12px;font-size:13px;white-space:nowrap}.budget-form{grid-template-columns:1fr auto}.budget-form .action-button{min-width:auto;padding-inline:12px}.identity-fields,.new-bank-form,.default-categories{grid-template-columns:1fr}.new-bank-form>div:first-child,.new-bank-form>.field-error,.default-categories>div:first-child{grid-column:auto}.identity-title,.identity-actions{align-items:flex-start;flex-direction:column}.settings-footnote{margin-bottom:16px}}
  @media(prefers-reduced-motion:reduce){.toggle::after{transition:none}}
</style>
