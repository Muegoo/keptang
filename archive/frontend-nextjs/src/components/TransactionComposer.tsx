"use client";

import { useEffect, useMemo, useRef, useState, type ChangeEvent } from "react";
import { useRouter } from "next/navigation";
import Image from "next/image";
import { useLiff } from "@/components/LiffProvider";
import { ApiError, createTransactionsBatch, getAccounts, getCategories, getCategoryRules } from "@/lib/api";
import { ConnectingToLine, Loading } from "@/components/StatusMessages";
import { Icon } from "@/components/Icon";
import { findCategoryRule, validateTransactionDrafts, type TransactionDraft } from "@/lib/transaction-drafts";
import type { Account, Category, CategoryRule, Direction } from "@/lib/types";

type Slip = { key: string; file: File | null; preview: string | null; fingerprint: string; title: string; draft: TransactionDraft };
const maxBytes = 10 * 1024 * 1024;
const accepted = new Set(["image/jpeg", "image/png", "image/webp"]);
const nowLocal = () => { const d = new Date(); d.setMinutes(d.getMinutes() - d.getTimezoneOffset()); return d.toISOString().slice(0, 16); };
const newDraft = (key: string, source: TransactionDraft["source"], account = ""): TransactionDraft => ({
  key, occurred_at: nowLocal(), amount: "", direction: "expense", category_id: "", counterparty_name: "", note: "", account_id: account, to_account_id: "", source, remember_category: false,
});

export function TransactionComposer() {
  const { status, token, error: liffError } = useLiff();
  const router = useRouter();
  const [accounts, setAccounts] = useState<Account[] | null>(null);
  const [categories, setCategories] = useState<Category[] | null>(null);
  const [rules, setRules] = useState<CategoryRule[] | null>(null);
  const [slips, setSlips] = useState<Slip[]>([]);
  const [active, setActive] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);
  const [attempted, setAttempted] = useState(false);
  const objectUrls = useRef(new Set<string>());
  const automaticCategories = useRef(new Map<string, string>());
  const initialPlaceholderKey = useRef<string | null>(null);
  const picker = useRef<HTMLInputElement>(null);
  const camera = useRef<HTMLInputElement>(null);

  useEffect(() => {
    if (status !== "ready" || !token) return;
    Promise.all([getAccounts(token), getCategories(token), getCategoryRules(token)])
      .then(([nextAccounts, nextCategories, nextRules]) => {
        setAccounts(nextAccounts); setCategories(nextCategories); setRules(nextRules);
        const key = crypto.randomUUID(); initialPlaceholderKey.current = key; setSlips([{ key, file: null, preview: null, fingerprint: "", title: "รายการด้วยตนเอง", draft: newDraft(key, "manual", nextAccounts.find((item) => item.kind === "bank" || item.kind === "cash")?.id ?? "") }]); setActive(key);
      })
      .catch((e) => setError(e instanceof ApiError ? e.message : "โหลดข้อมูลไม่สำเร็จ"));
  }, [status, token]);

  useEffect(() => () => { for (const url of objectUrls.current) URL.revokeObjectURL(url); objectUrls.current.clear(); }, []);

  const activeSlip = slips.find((slip) => slip.key === active) ?? slips[0];
  const validation = useMemo(() => validateTransactionDrafts(slips.map((slip) => slip.draft), accounts ?? [], categories ?? []), [slips, accounts, categories]);
  const draftErrors = activeSlip ? validation.errors[activeSlip.key] ?? [] : [];

  function addManual() {
    if (saving) return;
    if (slips.length >= 30) { setError("เพิ่มได้ไม่เกิน 30 รายการต่อชุด"); return; }
    initialPlaceholderKey.current = null;
    const key = crypto.randomUUID(); const account = accounts?.find((item) => item.kind === "bank" || item.kind === "cash")?.id ?? "";
    setSlips((items) => [...items, { key, file: null, preview: null, fingerprint: "", title: `รายการ ${items.length + 1}`, draft: newDraft(key, "manual", account) }]); setActive(key); setError(null);
  }

  function addFiles(event: ChangeEvent<HTMLInputElement>) {
    const files = Array.from(event.target.files ?? []); event.target.value = "";
    if (!files.length) return;
    if (saving) return;
    const existing = new Set(slips.filter((slip) => slip.file).map((slip) => `${slip.file!.name}:${slip.file!.size}:${slip.file!.lastModified}`));
    const additions: Slip[] = [];
    const issues: string[] = [];
    const pristinePlaceholder = slips.find((slip) => slip.key === initialPlaceholderKey.current);
    for (const file of files) {
      if (!accepted.has(file.type)) { issues.push(`${file.name}: เลือกได้เฉพาะ JPEG, PNG หรือ WebP`); continue; }
      if (file.size > maxBytes) { issues.push(`${file.name}: ไฟล์ต้องไม่เกิน 10 MB`); continue; }
      const metadataKey = `${file.name}:${file.size}:${file.lastModified}`;
      if (existing.has(metadataKey)) { issues.push(`${file.name}: ไฟล์นี้อยู่ในคิวแล้ว`); continue; }
      existing.add(metadataKey);
      const replacing = Boolean(pristinePlaceholder && additions.length === 0);
      if (slips.length - (pristinePlaceholder ? 1 : 0) + additions.length >= 30) { issues.push("เพิ่มได้ไม่เกิน 30 รายการต่อชุด"); break; }
      const key = replacing ? pristinePlaceholder!.key : crypto.randomUUID(); const preview = URL.createObjectURL(file); objectUrls.current.add(preview);
      const account = accounts?.find((item) => item.kind === "bank" || item.kind === "cash")?.id ?? "";
      additions.push({ key, file, preview, fingerprint: metadataKey, title: file.name, draft: newDraft(key, "document", account) });
    }
    if (additions.length) {
      const replacedKey = pristinePlaceholder?.key;
      if (replacedKey) initialPlaceholderKey.current = null;
      setSlips((items) => [...(replacedKey ? items.filter((item) => item.key !== replacedKey) : items), ...additions]);
      setActive(additions[0].key);
      if (replacedKey) automaticCategories.current.delete(replacedKey);
    }
    setError(issues.length ? issues.join(" · ") : null);
  }

  function patchDraft(key: string, change: Partial<TransactionDraft>) {
    if (saving) return;
    if (initialPlaceholderKey.current === key) initialPlaceholderKey.current = null;
    const current = slips.find((slip) => slip.key === key)?.draft;
    const autoCategory = automaticCategories.current.get(key);
    if (change.category_id !== undefined) automaticCategories.current.delete(key);
    if (change.direction !== undefined) automaticCategories.current.delete(key);
    if (change.counterparty_name !== undefined && current) {
      if (autoCategory && current.category_id === autoCategory) {
        const direction = change.direction ?? current.direction;
        const match = direction === "transfer" ? undefined : findCategoryRule(rules ?? [], change.counterparty_name, direction);
        change = { ...change, category_id: match?.category_id ?? "" };
        if (match) automaticCategories.current.set(key, match.category_id);
        else automaticCategories.current.delete(key);
      }
    }
    setSlips((items) => items.map((slip) => {
      if (slip.key !== key) return slip;
      const next = { ...slip.draft, ...change };
      if (change.counterparty_name !== undefined && !next.category_id && next.direction !== "transfer" && !current?.category_id) {
        const match = findCategoryRule(rules ?? [], next.counterparty_name, next.direction);
        if (match) { next.category_id = match.category_id; automaticCategories.current.set(key, match.category_id); }
      }
      if (change.direction === "transfer") automaticCategories.current.delete(key);
      return { ...slip, draft: next };
    }));
  }

  function removeSlip(slip: Slip) {
    if (saving) return;
    if (slip.preview) { URL.revokeObjectURL(slip.preview); objectUrls.current.delete(slip.preview); }
    const remaining = slips.filter((item) => item.key !== slip.key);
    if (!remaining.length) { const key = crypto.randomUUID(); remaining.push({ key, file: null, preview: null, fingerprint: "", title: "รายการด้วยตนเอง", draft: newDraft(key, "manual", accounts?.find((item) => item.kind === "bank" || item.kind === "cash")?.id ?? "") }); }
    automaticCategories.current.delete(slip.key);
    if (initialPlaceholderKey.current === slip.key) initialPlaceholderKey.current = null;
    setSlips(remaining); if (active === slip.key) setActive(remaining[0].key); setError(null);
  }

  async function saveBatch() {
    if (!token || saving) return;
    setAttempted(true); setError(null);
    if (!accounts?.length) { setError("เพิ่มบัญชีเงินสดหรือธนาคารก่อนบันทึกรายการ"); return; }
    if (!validation.transactions) { setError("ตรวจสอบข้อมูลในแต่ละรายการที่ทำเครื่องหมายไว้ก่อนบันทึก"); return; }
    setSaving(true);
    try { await createTransactionsBatch(token, validation.transactions); router.push("/transactions"); }
    catch (e) { setError(e instanceof ApiError ? e.message : "บันทึกรายการไม่สำเร็จ ไม่มีรายการใดถูกบันทึก"); }
    finally { setSaving(false); }
  }

  if (status === "loading") return <ConnectingToLine />;
  if (status === "error") return <p className="alert error-alert" role="alert">เชื่อมต่อ LINE ไม่สำเร็จ: {liffError}</p>;
  if (!accounts || !categories || !rules || !slips.length) return error ? <section className="page-state"><p className="alert error-alert" role="alert">{error}</p><button className="secondary-button" onClick={() => window.location.reload()}>ลองอีกครั้ง</button></section> : <Loading />;

  if (!accounts.some((account) => account.kind === "cash" || account.kind === "bank")) return <section className="page-state"><p className="alert warning-alert">ต้องมีบัญชีเงินสดหรือเงินฝากธนาคารก่อนจึงจะบันทึกรายรับ รายจ่าย หรือการโอนได้</p><a className="primary-button" href="/savings">เพิ่มบัญชี</a></section>;

  const categoryOptions = categories.filter((category) => category.kind === activeSlip.draft.direction);
  const sourceAccounts = accounts.filter((account) => account.kind === "cash" || account.kind === "bank");
  const destinationAccounts = accounts.filter((account) => (account.kind === "cash" || account.kind === "bank") && account.id !== activeSlip.draft.account_id);
  return <div className="screen-stack">
    <section className="screen-intro"><div><h2>เพิ่มรายการและตรวจสอบสลิป</h2><p>กรอกข้อมูลด้วยตนเองได้หลายรายการ แล้วบันทึกพร้อมกัน</p></div></section>
    <div className="slip-options">
      <button type="button" className="secondary-button" disabled={saving} onClick={() => camera.current?.click()}><Icon name="receipt" /> ถ่ายรูปสลิป</button>
      <button type="button" className="secondary-button" disabled={saving} onClick={() => picker.current?.click()}><Icon name="receipt" /> เลือกภาพจากคลัง</button>
      <button type="button" className="secondary-button" disabled={saving} onClick={addManual}><Icon name="plus" /> เพิ่มรายการด้วยตนเอง</button>
      <input ref={camera} className="sr-only" disabled={saving} type="file" accept="image/jpeg,image/png,image/webp" capture="environment" onChange={addFiles} aria-label="ถ่ายรูปสลิป" />
      <input ref={picker} className="sr-only" disabled={saving} type="file" accept="image/jpeg,image/png,image/webp" multiple onChange={addFiles} aria-label="เลือกภาพสลิปหลายรายการ" />
    </div>
    {error && <p className="alert error-alert" role="alert">{error}</p>}
    <section className="panel slip-review">
      <div className="memory-head"><div><h3>คิวตรวจสอบ</h3><p>ภาพใช้ดูตัวอย่างบนอุปกรณ์นี้เท่านั้น ระบบไม่บันทึกไฟล์และไม่มี OCR — กรุณาตรวจและกรอกข้อมูลเอง</p></div><strong>{slips.length}/30</strong></div>
      <ul className="slip-queue">{slips.map((slip) => {
        const invalid = Boolean(validation.errors[slip.key]?.length);
        return <li key={slip.key} className={`slip-queue-item ${slip.key === activeSlip.key ? "active" : ""} ${invalid ? "invalid" : ""}`}>
        <button className="slip-queue-select" type="button" disabled={saving} aria-current={slip.key === activeSlip.key ? "true" : undefined} aria-describedby={invalid ? `queue-error-${slip.key}` : undefined} onClick={() => setActive(slip.key)}>{slip.preview ? <Image src={slip.preview} alt="" width={36} height={36} unoptimized /> : <span className="slip-queue-mark"><Icon name="receipt" /></span>}<span className="slip-queue-copy"><strong>{slip.title}</strong><small id={invalid ? `queue-error-${slip.key}` : undefined}>{invalid ? "มีข้อมูลที่ต้องแก้ไข" : slip.draft.source === "document" ? "ภาพตัวอย่าง · ต้องกรอกเอง" : "รายการด้วยตนเอง"}</small></span></button>
        {slips.length > 1 && <button type="button" disabled={saving} className="slip-queue-remove" onClick={() => removeSlip(slip)}>ลบ</button>}
      </li>;})}</ul>
      <div className="slip-batch-summary"><strong>{slips.length} รายการจะบันทึกพร้อมกัน</strong><span>หากรายการใดไม่ถูกต้อง จะไม่บันทึกทั้งชุด</span></div>
      {activeSlip.preview && <><p className="slip-file-name">{activeSlip.file?.name}</p><Image className="receipt-preview visible" src={activeSlip.preview} alt={`ภาพตัวอย่าง ${activeSlip.file?.name}`} width={640} height={480} unoptimized /></>}
      <div className="dialog-body"><fieldset disabled={saving} className="draft-fieldset"><div className="form-grid">
        <div className="form-field"><label htmlFor="draft-direction">ประเภท</label><select id="draft-direction" value={activeSlip.draft.direction} onChange={(event) => { const direction = event.target.value as Direction; patchDraft(activeSlip.key, { direction, category_id: "", to_account_id: "", remember_category: false }); }}><option value="expense">รายจ่าย</option><option value="income">รายรับ</option><option value="transfer">โอนระหว่างบัญชี</option></select></div>
        <div className="form-field"><label htmlFor="draft-amount">จำนวนเงิน (บาท)</label><input id="draft-amount" inputMode="decimal" value={activeSlip.draft.amount} onChange={(event) => patchDraft(activeSlip.key, { amount: event.target.value })} placeholder="0.00" /></div>
        <div className="form-field"><label htmlFor="draft-time">วันที่และเวลา</label><input id="draft-time" type="datetime-local" value={activeSlip.draft.occurred_at} onChange={(event) => patchDraft(activeSlip.key, { occurred_at: event.target.value })} /></div>
        <div className="form-field"><label htmlFor="draft-account">{activeSlip.draft.direction === "transfer" ? "บัญชีต้นทาง" : "บัญชี"}</label><select id="draft-account" value={activeSlip.draft.account_id} onChange={(event) => patchDraft(activeSlip.key, { account_id: event.target.value, to_account_id: event.target.value === activeSlip.draft.to_account_id ? "" : activeSlip.draft.to_account_id })}><option value="">เลือกบัญชี</option>{sourceAccounts.map((account) => <option key={account.id} value={account.id}>{account.name} · {account.kind === "cash" ? "เงินสด" : account.kind === "bank" ? "ธนาคาร" : account.kind}</option>)}</select></div>
        {activeSlip.draft.direction === "transfer" ? <div className="form-field"><label htmlFor="draft-to-account">บัญชีปลายทาง</label><select id="draft-to-account" value={activeSlip.draft.to_account_id} onChange={(event) => patchDraft(activeSlip.key, { to_account_id: event.target.value })}><option value="">เลือกบัญชี</option>{destinationAccounts.map((account) => <option key={account.id} value={account.id}>{account.name}</option>)}</select></div> : <>
          <div className="form-field"><label htmlFor="draft-counterparty">ชื่อคู่ค้า</label><input id="draft-counterparty" maxLength={80} value={activeSlip.draft.counterparty_name} onChange={(event) => patchDraft(activeSlip.key, { counterparty_name: event.target.value })} /></div>
          <div className="form-field"><label htmlFor="draft-category">หมวดหมู่</label><select id="draft-category" value={activeSlip.draft.category_id} onChange={(event) => patchDraft(activeSlip.key, { category_id: event.target.value })}><option value="">ไม่ระบุ</option>{categoryOptions.map((category) => <option key={category.id} value={category.id}>{category.name}</option>)}</select></div>
          <label className="memory-checkbox form-field"><input type="checkbox" checked={activeSlip.draft.remember_category} onChange={(event) => patchDraft(activeSlip.key, { remember_category: event.target.checked })} /><span>จำหมวดหมู่นี้สำหรับคู่ค้ารายนี้</span></label>
        </>}
        <div className="form-field full"><label htmlFor="draft-note">{activeSlip.draft.direction === "transfer" ? "บันทึกการโอน" : "บันทึกเพิ่มเติม"}</label><input id="draft-note" value={activeSlip.draft.note} onChange={(event) => patchDraft(activeSlip.key, { note: event.target.value })} /></div>
      </div></fieldset>
      {attempted && draftErrors.length > 0 && <ul className="form-error" role="alert">{draftErrors.map((item) => <li key={item}>{item}</li>)}</ul>}
      {attempted && validation.errors.batch && <ul className="form-error" role="alert">{validation.errors.batch.map((item) => <li key={item}>{item}</li>)}</ul>}
      </div>
      <div className="dialog-foot"><button className="primary-button" type="button" onClick={() => void saveBatch()} disabled={saving}>{saving ? "กำลังบันทึกทั้งชุด…" : `บันทึก ${slips.length} รายการ`}</button></div>
    </section>
  </div>;
}
