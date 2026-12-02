<script lang="ts">
  import { demo, getBalance } from "#lib/demo.svelte";
  import { formatMoney, transactionCategories, type Direction } from "#lib/model";
  import Icon from "#lib/Icon.svelte";
  import CustomSelect from "#lib/CustomSelect.svelte";
  import DatePicker from "#lib/DatePicker.svelte";
  import { flip } from "svelte/animate";
  import { fade } from "svelte/transition";
  import { tick, getContext } from "svelte";
  import { goto } from "$app/navigation";
  const shell = getContext<{ closeComposer: () => void; href: (path: string) => string }>("shell");
  import { slipImports, type SlipQueueItem, type SlipStatus } from "#lib/slip-imports.svelte";

  let galleryInput: HTMLInputElement;
  let galleryButton: HTMLButtonElement;
  let cameraInput: HTMLInputElement;
  let queueElement = $state<HTMLDivElement>();
  let previewDialog: HTMLDialogElement;
  let previewImage = $state<{ url: string; name: string } | null>(null);
  let items = $derived(slipImports.state.items);
  let active = $derived(slipImports.activeItem());
  let busy = $derived(items.filter((item) => item.status === "queued" || item.status === "reading").length);
  let reviewCount = $derived(items.filter((item) => item.status === "needs_review" || item.status === "error").length);
  let savedCount = $derived(items.filter((item) => item.status === "saved").length);
  let duplicateCount = $derived(items.filter((item) => item.status === "duplicate").length);
  let reducedMotion = $state(false);

  $effect(() => {
    const query = window.matchMedia("(prefers-reduced-motion: reduce)");
    const update = () => reducedMotion = query.matches;
    update();
    query.addEventListener("change", update);
    return () => query.removeEventListener("change", update);
  });

  function setSlipEngine(engine: "ocr" | "ai") {
    demo.slipEngine = engine;
    try { localStorage.setItem("keptang-slip-engine", engine); } catch {}
  }

  function selectFiles(event: Event) {
    const input = event.currentTarget as HTMLInputElement;
    const files = Array.from(input.files ?? []);
    input.value = "";
    if (files.length) void slipImports.enqueueFiles(files);
  }

  async function removePending(id: string) {
    const item = items.find((row) => row.id === id);
    if (!item || item.committed) return;
    slipImports.remove(id);
    slipImports.state.message = `นำ ${item.file.name} ออกจากคิวแล้ว`;
    await focusActiveOrUpload();
  }

  async function clearPendingQueue() {
    slipImports.clearQueue();
    slipImports.state.message = "ล้างรายการที่ยังไม่บันทึกแล้ว";
    await focusActiveOrUpload();
  }

  async function focusActiveOrUpload() {
    await tick();
    const selectedId = slipImports.state.activeId;
    const selectedButton = Array.from(queueElement?.querySelectorAll<HTMLButtonElement>("[data-slip-id]") ?? [])
      .find((button) => button.dataset.slipId === selectedId);
    (selectedButton ?? galleryButton)?.focus();
  }

  function statusLabel(status: SlipStatus): string {
    return ({ queued: "รออ่าน", reading: "กำลังอ่าน", needs_review: "ตรวจข้อมูล", saved: "บันทึกแล้ว", duplicate: "รายการซ้ำ", error: "อ่านไม่สำเร็จ" })[status];
  }

  function confidenceLabel(value: string): string {
    return value === "high" ? "มั่นใจสูง" : value === "low" ? "มั่นใจต่ำ" : "ไม่มีข้อมูล";
  }

  function occurredLabel(value: string | null): string {
    if (!value) return "ไม่พบวันที่";
    const parsed = new Date(value);
    return Number.isFinite(parsed.getTime())
      ? new Intl.DateTimeFormat("th-TH", { timeZone: "Asia/Bangkok", dateStyle: "medium", timeStyle: "short" }).format(parsed)
      : "วันที่ไม่ถูกต้อง";
  }

  function typeLabel(value: string): string {
    return ({ transfer: "โอนเงิน", payment: "ชำระเงิน", topup: "เติมเงิน", unknown: "ไม่ทราบประเภทรายการ" } as Record<string, string>)[value] ?? value;
  }

  function reasonLabel(reason: string): string {
    return ({
      amount_needs_review: "จำนวนเงินต้องตรวจสอบ",
      counterparty_needs_review: "ชื่อคู่รายการต้องตรวจสอบ",
      date_needs_review: "วันที่ต้องตรวจสอบ",
      sender_needs_review: "บัญชีผู้ส่งต้องตรวจสอบ",
      party_needs_review: "ข้อมูลคู่รายการไม่ครบหรือความมั่นใจต่ำ",
      account_identity_needs_review: "ยังจับคู่ชื่อกับบัญชีของคุณไม่ได้",
      recipient_rule_needs_review: "กฎผู้รับไม่ชัดเจน กรุณาตรวจชื่อ ธนาคาร และหมวดหมู่",
      default_category_needs_review: "ยังไม่ได้เลือกหมวดหมู่เริ่มต้น",
      manual_edits_needs_review: "มีการแก้ไขรายละเอียดแล้ว ตรวจและกดบันทึกด้วยตนเอง",
      no_owned_account: "ไม่พบชื่อบัญชีของคุณในสลิป",
      same_account: "บัญชีต้นทางและปลายทางเป็นบัญชีเดียวกัน",
      party_roles_unavailable: "ธนาคารนี้ยังไม่มีข้อมูลบทบาทผู้ส่งและผู้รับ",
      reference_possible_duplicate: "เลขอ้างอิงอาจซ้ำกับรายการที่บันทึกแล้ว",
      balance_needs_review: "ยอดตัวอย่างในบัญชีต้นทางไม่พอ",
    } as Record<string, string>)[reason] ?? reason;
  }

  function amountLabel(item: SlipQueueItem) {
    const value = item.document?.document.amount_satang;
    if (!value || !/^\d+$/u.test(value)) return "ไม่มีข้อมูลจำนวนเงิน";
    try { return formatMoney(BigInt(value)); } catch { return "จำนวนเงินไม่ถูกต้อง"; }
  }

  function itemSize(file: File): string {
    return file.size < 1024 * 1024 ? `${Math.ceil(file.size / 1024)} KB` : `${(file.size / (1024 * 1024)).toFixed(1)} MiB`;
  }

  function setDirection(direction: Direction) {
    if (!active) return;
    slipImports.setDraft(active.id, "direction", direction);
    if (direction === "transfer") slipImports.setDraft(active.id, "category", "");
  }

  function categoryOptions(direction: Direction): readonly string[] {
    return direction === "income" ? transactionCategories.income : transactionCategories.expense;
  }

  function openPreviewLightbox(url: string, name: string) {
    previewImage = { url, name };
    previewDialog.showModal();
  }

  function closePreviewLightbox() {
    previewDialog.close();
    previewImage = null;
  }
</script>

<section class="slip-composer" aria-label="นำเข้ารายการจากสลิป">
  <div class="slip-import-head">
    <div><h3>เพิ่มสลิปหลายรูป</h3><p>อ่านยอดเงินและคู่รายการจากสลิป แล้วบันทึกเฉพาะรายการที่จับคู่บัญชีได้ ข้อมูลการเงินยังเป็นข้อมูลตัวอย่างใน session นี้</p></div>
    <span class="sample-badge"><span class="sample-dot"></span>บันทึกลงข้อมูลตัวอย่างในหน้านี้</span>
  </div>
  <div class="slip-engine-bar">
    <span class="slip-engine-label">วิธีตรวจสลิป</span>
    <div class="slip-engine-switch" role="group" aria-label="เลือกวิธีตรวจสลิป">
      <button type="button" aria-pressed={demo.slipEngine === "ocr"} onclick={() => setSlipEngine("ocr")}>OCR (PaddleOCR)</button>
      <button type="button" aria-pressed={demo.slipEngine === "ai"} onclick={() => setSlipEngine("ai")}>AI (Workers AI)</button>
    </div>
  </div>
  <div class="slip-upload-controls">
    <button bind:this={galleryButton} class="action-button primary" type="button" onclick={() => galleryInput.click()}><Icon name="plus" size={17} />เลือกรูปหลายใบ</button>
    <button class="action-button" type="button" onclick={() => cameraInput.click()}><Icon name="camera" size={17} />ถ่ายรูปสลิป</button>
    <input class="sr-only" bind:this={galleryInput} type="file" multiple accept="image/jpeg,image/png,image/webp" onchange={selectFiles} aria-label="เลือกรูปสลิปหลายใบจากคลัง" tabindex="-1" />
    <input class="sr-only" bind:this={cameraInput} type="file" accept="image/jpeg,image/png,image/webp" capture="environment" onchange={selectFiles} aria-label="ถ่ายรูปสลิป" tabindex="-1" />
    <span class="slip-limit">JPEG, PNG หรือ WebP · สูงสุด 10 MiB ต่อรูป · ไม่เกิน 30 รูป</span>
  </div>

  {#if slipImports.state.message}<p class="slip-queue-message" role="status">{slipImports.state.message}</p>{/if}
  <div class="slip-progress" aria-live="polite">
    <span>{items.length} รูปในคิว</span><span>{busy} กำลังอ่านหรือรออ่าน</span><span>{reviewCount} ต้องตรวจ</span><span>{savedCount} บันทึกแล้ว</span><span>{duplicateCount} ซ้ำ</span>
    {#if items.length}<button class="action-button compact" type="button" disabled={!items.some((item) => !item.committed)} onclick={clearPendingQueue}>ล้างรายการที่ยังไม่บันทึก</button>{/if}
  </div>

  {#if items.length === 0}
    <div class="slip-empty"><span class="slip-empty-icon"><Icon name="receipt" size={24} /></span><strong>เลือกสลิปเพื่อเริ่มอ่าน</strong><span>สลิปที่อ่านไม่ได้จะคงอยู่ในคิวให้ลองอีกครั้ง รายการอื่นจะบันทึกแยกกัน</span></div>
  {:else}
    <div class="slip-workspace">
      <div class="slip-queue" bind:this={queueElement} aria-label="คิวสลิป">
        {#each items as item (item.id)}
          <div class="slip-queue-row" class:active={item.id === slipImports.state.activeId} class:completed={item.committed} animate:flip={{ duration: reducedMotion ? 0 : 180 }} transition:fade={{ duration: reducedMotion ? 0 : 140 }}>
            <button class="slip-queue-select" data-slip-id={item.id} type="button" aria-current={item.id === slipImports.state.activeId ? "true" : undefined} onclick={() => slipImports.select(item.id)}>
              {#if item.previewUrl}<img src={item.previewUrl} alt="" width="48" height="48" />{:else}<span class="slip-file-icon"><Icon name="receipt" size={18} /></span>{/if}
              <span class="slip-queue-copy"><strong title={item.file.name}>{item.file.name}</strong><small>{itemSize(item.file)} · {item.committed ? (item.status === "saved" ? "บันทึกแล้ว" : "เสร็จแล้ว") : statusLabel(item.status)}</small></span>
            </button>
            {#if item.status === "error"}<button class="slip-icon-action" type="button" aria-label={`ลองอ่าน ${item.file.name} อีกครั้ง`} title="ลองอีกครั้ง" onclick={() => slipImports.retry(item.id)}><Icon name="refresh" size={17} /></button>{/if}
            {#if item.committed}<span class="slip-complete-mark" role="img" aria-label={item.status === "saved" ? "บันทึกแล้ว" : "เสร็จแล้ว"}><Icon name="check" size={16} /></span>{:else}<button class="slip-icon-action" type="button" aria-label={`นำ ${item.file.name} ออกจากคิว`} title="นำออกจากคิว" onclick={() => removePending(item.id)}><Icon name="close" size={16} /></button>{/if}
          </div>
        {/each}
      </div>

      {#if active}
        {#key active.id}
        <article class="slip-review" aria-label={`รายละเอียดสลิป ${active.file.name}`} in:fade={{ duration: reducedMotion ? 0 : 120 }}>
          <div class="slip-active-heading"><div><strong title={active.file.name}>{active.file.name}</strong><span>{itemSize(active.file)} · {statusLabel(active.status)}</span></div>{#if !active.committed}<button class="action-button compact" type="button" onclick={() => removePending(active.id)}>นำออก</button>{/if}</div>
          {#if active.previewUrl}
            <div class="slip-preview"><img src={active.previewUrl} alt={`ภาพสลิป ${active.file.name}`} /><button class="action-button compact" type="button" onclick={() => openPreviewLightbox(active!.previewUrl!, active!.file.name)}>ดูรูปขนาดเต็ม</button></div>
          {/if}
          {#if active.status === "queued" || active.status === "reading"}
            <div class="slip-reading" role="status"><span class="slip-pulse"></span><div><strong>{active.status === "reading" ? "กำลังอ่านข้อความจากสลิปจริง" : "รอเริ่มอ่านสลิป"}</strong><span>แต่ละรูปมีสถานะอ่านและผลบันทึกแยกกัน</span></div></div>
          {:else if active.status === "error"}
            <div class="slip-error" role="alert"><strong>อ่านสลิปไม่สำเร็จ</strong><span>{active.error}</span>{#if active.hash}<button class="action-button" type="button" onclick={() => slipImports.retry(active.id)}>ลองอ่านรูปนี้อีกครั้ง</button>{:else}<span>นำรูปนี้ออก แล้วเลือกรูปที่รองรับอีกครั้ง</span>{/if}</div>
          {:else if active.status === "duplicate" && !active.committed}
            <div class="slip-error duplicate" role="status"><strong>รายการนี้ซ้ำ</strong><span>{active.error}</span></div>
          {:else if active.document}
            <div class="slip-ocr-card">
              <div class="slip-ocr-heading"><div><h4>ข้อมูลต้นฉบับที่อ่านจากสลิป</h4><span>{active.document.document.issuer.toUpperCase()} · {typeLabel(active.document.document.type)}</span></div><strong>{amountLabel(active)}</strong></div>
              <div class="slip-ocr-values"><span>วันที่และเวลา <strong>{occurredLabel(active.document.document.occurred_at)}</strong><small>{confidenceLabel(active.document.document.confidence.occurred_at)}</small></span><span>จำนวนเงิน <strong>{amountLabel(active)}</strong><small>{confidenceLabel(active.document.document.confidence.amount)}</small></span><span>คู่รายการในสลิป <strong>{active.document.document.counterparty || "ไม่พบ"}</strong><small>{confidenceLabel(active.document.document.confidence.counterparty)}</small></span><span>ผู้โอน <strong>{active.document.parties.sender?.name || "ไม่พบข้อมูลบทบาท"}</strong><small>{active.document.parties.sender ? `${confidenceLabel(active.document.parties.sender.confidence)} · ${active.document.parties.sender.complete ? "ข้อมูลบัญชีครบ" : "ข้อมูลบัญชีไม่ครบ"}` : "ยังยืนยันผู้โอนไม่ได้"}</small></span><span>ผู้รับ <strong>{active.document.parties.recipient?.name || "ไม่พบข้อมูลบทบาท"}</strong><small>{active.document.parties.recipient ? `${confidenceLabel(active.document.parties.recipient.confidence)} · ${active.document.parties.recipient.complete ? "ข้อมูลบัญชีครบ" : "ข้อมูลบัญชีไม่ครบ"}` : "ยังยืนยันผู้รับไม่ได้"}</small></span><span>เลขอ้างอิง <strong>{active.document.document.reference || "ไม่พบ"}</strong><small>ยังไม่ยืนยันว่าไม่ซ้ำ</small></span></div>
              {#if active.reasons.length}<div class="slip-reasons"><strong>ต้องตรวจสอบก่อนบันทึกอัตโนมัติ</strong><ul>{#each active.reasons as reason}<li>{reasonLabel(reason)}</li>{/each}</ul></div>{/if}
            </div>
            {#if active.transactionId}<button type="button" class="action-button" onclick={() => { shell.closeComposer(); void goto(shell.href(`/transactions/${encodeURIComponent(active!.transactionId!)}`)); }}>ดูรายการที่บันทึก</button>{/if}
            {#if active.status === "saved" || active.committed}
              <p class="slip-saved" role="status"><Icon name="check" size={17} />{active.status === "saved" ? "บันทึกรายการในข้อมูลตัวอย่างแล้ว" : "ทำเครื่องหมายว่าเป็นรายการที่มีอยู่แล้ว"}</p>
            {:else}
            <div class="slip-review-actions"><button class="action-button" type="button" onclick={() => slipImports.recheckNames(active.id)}>ตรวจชื่ออีกครั้ง</button>{#if active.document.document.reference}<span>ชื่อบัญชีหรือค่าเริ่มต้นเปลี่ยนแล้ว? ตรวจใหม่ด้วยค่าปัจจุบัน</span>{/if}</div>
            <fieldset class="slip-edit-fieldset" disabled={active.committed}>
            <div class="slip-edit-grid">
              <div class="field-label">ประเภทรายการ<CustomSelect ariaLabel="ประเภทรายการ" value={active.draft.direction} onchange={(value) => setDirection(value as Direction)} options={[{value:"expense",label:"รายจ่าย"},{value:"income",label:"รายรับ"},{value:"transfer",label:"โอนระหว่างบัญชี"}]} /></div>
              <label class="field-label">จำนวนเงิน (บาท)<input class="field numeric" inputmode="decimal" value={active.draft.amount} oninput={(event) => slipImports.setDraft(active.id, "amount", event.currentTarget.value)} aria-label="จำนวนเงินเป็นบาท" /></label>
              {#if active.draft.direction !== "transfer"}
                <label class="field-label">{active.draft.direction === "income" ? "ที่มาของรายรับ" : "ร้านค้าหรือรายการ"}<input class="field" maxlength="100" value={active.draft.merchant} oninput={(event) => slipImports.setDraft(active.id, "merchant", event.currentTarget.value)} /></label>
                <div class="field-label">หมวดหมู่<CustomSelect ariaLabel="หมวดหมู่" value={active.draft.category} onchange={(value) => slipImports.setDraft(active.id, "category", value)} options={[{value:"",label:"เลือกหมวดหมู่"}, ...categoryOptions(active.draft.direction).map(value => ({value,label:value}))]} /></div>
              {/if}
              <div class="field-label">บัญชี{#if active.draft.direction === "transfer"}ต้นทาง{/if}<CustomSelect ariaLabel="บัญชีต้นทาง" value={active.draft.accountId} onchange={(value) => slipImports.setDraft(active.id, "accountId", value)} options={[{value:"",label:"เลือกบัญชี"}, ...demo.accounts.map(account => ({value:account.id,label:account.name + (demo.hideBalances ? " · ซ่อนยอดเงิน" : ` · ${formatMoney(getBalance(account.id), demo.showDecimals)}`)}))]} /></div>
              {#if active.draft.direction === "transfer"}<div class="field-label">บัญชีปลายทาง<CustomSelect ariaLabel="บัญชีปลายทาง" value={active.draft.toAccountId} onchange={(value) => slipImports.setDraft(active.id, "toAccountId", value)} options={[{value:"",label:"เลือกบัญชี"}, ...demo.accounts.map(account => ({value:account.id,label:account.name}))]} /></div>{/if}
              <div class="field-label">วันที่<DatePicker ariaLabel="วันที่" value={active.draft.date} onchange={(value) => slipImports.setDraft(active.id, "date", value)} /></div>
              <label class="field-label">เลขอ้างอิง<input class="field" maxlength="100" value={active.draft.reference} oninput={(event) => slipImports.setDraft(active.id, "reference", event.currentTarget.value)} /></label>
            </div>
            </fieldset>
            {#if slipImports.hasReferenceCollision(active)}
              <div class="slip-reference-warning" role="alert"><strong>เลขอ้างอิงตรงกับสลิปที่บันทึกแล้ว</strong><span>ตรวจสลิปและรายการที่มีอยู่ก่อนเลือกว่าจะบันทึกหรือทำเครื่องหมายว่ามีรายการแล้ว</span><label><input type="checkbox" checked={active.draft.referenceConfirmed} onchange={(event) => slipImports.setDraft(active.id, "referenceConfirmed", event.currentTarget.checked)} />ตรวจแล้วและยืนยันว่ารายการนี้ไม่ซ้ำ</label><button class="action-button" type="button" onclick={() => slipImports.markExisting(active.id)}>ทำเครื่องหมายว่ามีรายการแล้ว</button></div>
            {/if}
            {#if active.error}<p class="field-error" role="alert">{active.error}</p>{/if}
            {#if active.status === "needs_review"}<button class="action-button primary slip-save" type="button" disabled={active.committed} onclick={() => slipImports.saveReviewed(active.id)}><Icon name="check" size={17} />บันทึกรายการนี้ในข้อมูลตัวอย่าง</button>{/if}
            {/if}
          {/if}
        </article>
        {/key}
      {/if}
    </div>
  {/if}
</section>

<dialog class="sheet slip-lightbox" bind:this={previewDialog} onclose={() => previewImage = null} aria-label="ดูภาพสลิปขนาดเต็ม">
  <div class="dialog-head">
    <strong>{previewImage?.name ?? "ภาพสลิป"}</strong>
    <button class="icon-button" type="button" aria-label="ปิดภาพสลิป" onclick={closePreviewLightbox}><Icon name="close" /></button>
  </div>
  {#if previewImage}<img class="slip-lightbox-img" src={previewImage.url} alt={`ภาพสลิป ${previewImage.name}`} />{/if}
</dialog>

<style>
  .slip-composer{display:grid;gap:14px}.slip-import-head{display:flex;align-items:flex-start;justify-content:space-between;gap:14px}.slip-import-head h3{font-size:15px}.slip-import-head p{max-width:62ch;margin-top:5px;color:var(--muted);font-size:12px;line-height:1.5}.slip-import-head .sample-badge{font-size:10px}.slip-upload-controls{display:flex;align-items:center;gap:8px;flex-wrap:wrap}.slip-limit{color:var(--muted);font-size:11px}.slip-progress{min-height:44px;display:flex;align-items:center;gap:8px;flex-wrap:wrap;padding:7px 10px;border:1px solid var(--rule);border-radius:13px;background:var(--ground);color:var(--muted);font-size:11px}.slip-progress>span{padding-inline-end:8px;border-inline-end:1px solid var(--rule-strong)}.slip-progress>span:nth-last-child(2){border:0}.slip-progress .action-button{margin-inline-start:auto}.slip-queue-message{padding:10px 12px;border-radius:11px;background:var(--blue-soft);color:var(--blue-strong);font-size:12px}.slip-empty{min-height:196px;display:grid;justify-items:center;align-content:center;gap:8px;padding:24px;border:1px dashed var(--rule-strong);border-radius:16px;text-align:center}.slip-empty>strong{font-size:14px}.slip-empty>span:last-child{max-width:44ch;color:var(--muted);font-size:12px;line-height:1.5}.slip-empty-icon,.slip-file-icon{width:44px;height:44px;display:grid;place-items:center;border-radius:13px;background:var(--blue-soft);color:var(--blue-strong)}
  .slip-workspace{min-height:380px;display:grid;grid-template-columns:minmax(210px,250px) minmax(0,1fr);gap:14px}.slip-queue{display:grid;align-content:start;gap:7px;max-height:66dvh;overflow:auto;padding-inline-end:2px}.slip-queue-row{min-width:0;min-height:64px;display:flex;align-items:center;gap:4px;padding:6px;border:1px solid var(--rule);border-radius:13px;background:var(--surface);transition:border-color var(--motion-control) var(--motion-ease-standard),background-color var(--motion-control) var(--motion-ease-standard),box-shadow var(--motion-control) var(--motion-ease-standard)}.slip-queue-row.active{border-color:var(--blue);box-shadow:0 0 0 2px color-mix(in srgb,var(--blue) 14%,transparent)}.slip-queue-select{min-width:0;min-height:48px;flex:1;display:flex;align-items:center;gap:9px;border:0;background:transparent;text-align:start}.slip-queue-select>img{width:48px;height:48px;flex:none;object-fit:cover;border-radius:9px;background:var(--ground)}.slip-queue-copy{min-width:0;display:grid;gap:4px}.slip-queue-copy strong{overflow:hidden;text-overflow:ellipsis;white-space:nowrap;font-size:11px}.slip-queue-copy small{color:var(--muted);font-size:10px}.slip-icon-action{width:44px;height:44px;flex:none;display:grid;place-items:center;border:0;border-radius:10px;background:transparent;color:var(--muted);transition:background-color var(--motion-control) var(--motion-ease-standard),color var(--motion-control) var(--motion-ease-standard)}@media(hover:hover){.slip-icon-action:not(:disabled):hover{background:var(--ground);color:var(--ink)}}.slip-review{min-width:0;display:grid;align-content:start;gap:12px;padding:14px;border:1px solid var(--rule);border-radius:16px;background:color-mix(in srgb,var(--surface) 92%,var(--ground))}.slip-active-heading{display:flex;align-items:center;justify-content:space-between;gap:10px}.slip-active-heading>div{min-width:0;display:grid;gap:4px}.slip-active-heading strong{overflow-wrap:anywhere;font-size:12px}.slip-active-heading span{color:var(--muted);font-size:10px}.slip-preview{display:grid;justify-items:center;gap:7px;padding:10px;border:1px solid var(--rule);border-radius:12px;background:var(--ground)}.slip-preview img{width:auto;max-width:100%;height:clamp(120px,25vh,220px);object-fit:contain}.slip-reading{min-height:70px;display:flex;align-items:center;gap:12px;padding:12px;border:1px solid var(--rule);border-radius:12px}.slip-reading>div{display:grid;gap:5px}.slip-reading strong,.slip-error strong{font-size:12px}.slip-reading span:last-child,.slip-error span{color:var(--muted);font-size:11px;line-height:1.45}.slip-pulse{width:13px;height:13px;flex:none;border-radius:50%;background:var(--blue)}
  .slip-error{display:grid;justify-items:start;gap:9px;padding:13px;border:1px solid color-mix(in srgb,var(--expense) 35%,var(--rule));border-radius:12px;background:var(--expense-soft);color:var(--expense-strong)}.slip-error.duplicate{background:var(--sample-bg);border-color:var(--sample-rule);color:var(--sample-text)}.slip-ocr-card{display:grid;gap:12px;padding:12px;border:1px solid var(--rule);border-radius:12px;background:var(--surface)}.slip-ocr-heading{display:flex;align-items:center;justify-content:space-between;gap:12px}.slip-ocr-heading>div{display:grid;gap:4px}.slip-ocr-heading h4{font-size:13px}.slip-ocr-heading span{color:var(--muted);font-size:11px}.slip-ocr-heading>strong{font-size:17px;font-variant-numeric:tabular-nums}.slip-ocr-values{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:9px}.slip-ocr-values>span{min-width:0;display:grid;align-content:start;gap:4px;color:var(--muted);font-size:11px}.slip-ocr-values strong{overflow-wrap:anywhere;color:var(--ink);font-size:12px}.slip-ocr-values small{color:var(--muted);font-size:11px}.slip-reasons{padding-top:10px;border-top:1px solid var(--rule);color:var(--expense-strong);font-size:12px}.slip-reasons ul{margin:6px 0 0;padding-inline-start:19px}.slip-reasons li{margin-top:3px}.slip-review-actions{display:flex;align-items:center;gap:9px;flex-wrap:wrap}.slip-review-actions>span{color:var(--muted);font-size:11px}.slip-edit-fieldset{min-width:0;margin:0;padding:0;border:0}.slip-edit-grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:11px}.slip-reference-warning{display:grid;gap:7px;padding:12px;border:1px solid color-mix(in srgb,var(--expense) 34%,var(--rule));border-radius:12px;background:var(--expense-soft);color:var(--expense-strong);font-size:12px}.slip-reference-warning>span{line-height:1.45}.slip-reference-warning label{min-height:44px;display:flex;align-items:center;gap:8px}.slip-reference-warning input{width:18px;height:18px;accent-color:var(--blue)}.slip-saved{display:flex;align-items:center;gap:8px;padding:10px 12px;border-radius:11px;background:var(--income-soft);color:var(--income);font-size:12px;font-weight:700}.slip-save{justify-self:end;min-height:48px}
  .slip-queue-row.completed{border-color:var(--income-soft);background:color-mix(in srgb,var(--income-soft) 42%,var(--surface))}.slip-complete-mark{width:36px;height:36px;flex:none;display:grid;place-items:center;border-radius:50%;background:var(--income-soft);color:var(--income)}
  @media(max-width:700px){.slip-import-head{display:grid}.slip-import-head .sample-badge{justify-self:start}.slip-workspace{display:block;min-height:0}.slip-queue{display:flex;max-height:none;overflow:auto;gap:7px;margin-inline:-3px;padding:3px}.slip-queue-row{width:min(78vw,260px);flex:none}.slip-review{margin-top:12px;padding:12px}.slip-ocr-values{grid-template-columns:1fr 1fr}.slip-progress{gap:6px}.slip-progress>span{padding-inline-end:6px}.slip-progress .action-button{margin-inline-start:0}}
  @media(max-width:420px){.slip-limit{flex-basis:100%}.slip-edit-grid{grid-template-columns:1fr}.slip-review-actions{align-items:flex-start}.slip-upload-controls .action-button{flex:1}.slip-ocr-values{grid-template-columns:1fr}.slip-save{width:100%}.slip-progress{font-size:10px}}
  
  .slip-composer{grid-template-columns:minmax(0,1fr)}
  .slip-workspace{min-width:0}
  .slip-review{grid-template-columns:minmax(0,1fr)}.slip-review>*{min-width:0;max-width:100%}.slip-edit-fieldset{min-inline-size:0;width:100%;max-width:100%}.slip-save{min-width:0;white-space:normal}
  .slip-lightbox{max-width:min(92vw,720px)}.slip-lightbox-img{display:block;width:100%;max-height:76dvh;object-fit:contain;border-radius:10px;background:var(--ground)}
  .slip-engine-bar{display:flex;align-items:center;justify-content:space-between;gap:10px;flex-wrap:wrap;padding:8px 10px;border:1px solid var(--rule);border-radius:12px;background:var(--ground)}.slip-engine-label{font-size:12px;font-weight:700;color:var(--muted)}.slip-engine-switch{display:grid;grid-template-columns:1fr 1fr;gap:4px;padding:3px;border:1px solid var(--rule);border-radius:10px;background:var(--surface)}.slip-engine-switch button{min-height:36px;padding:0 12px;border:0;border-radius:8px;background:transparent;color:var(--muted);font-size:12px;font-weight:700;cursor:pointer}.slip-engine-switch button[aria-pressed="true"]{background:var(--blue-soft);color:var(--blue-strong)}
</style>
