"use client";

import { useCallback, useEffect, useState, type FormEvent } from "react";
import { useLiff } from "@/components/LiffProvider";
import { MoneyValue } from "@/components/AppSettings";
import { Icon } from "@/components/Icon";
import { ApiError, createAccount, deleteAccount, getAccounts, updateAccount } from "@/lib/api";
import { isValidNonNegativeBahtInput, isSafeSatang, parseBahtToSatang } from "@/lib/money";
import type { Account, AccountKind } from "@/lib/types";
import { ConnectingToLine, Loading } from "@/components/StatusMessages";

const kinds: { kind: AccountKind; label: string }[] = [
  { kind: "cash", label: "เงินสด" }, { kind: "bank", label: "เงินฝากธนาคาร" },
  { kind: "stocks", label: "หุ้น" }, { kind: "funds", label: "กองทุน" },
  { kind: "gold", label: "ทองคำ" }, { kind: "other", label: "สินทรัพย์อื่น" }, { kind: "debt", label: "หนี้สิน" },
];

export default function SavingsPage() {
  const { status, token, error: liffError } = useLiff();
  const [accounts, setAccounts] = useState<Account[] | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [editing, setEditing] = useState<Account | null>(null);
  const [name, setName] = useState("");
  const [kind, setKind] = useState<AccountKind>("bank");
  const [balance, setBalance] = useState("");
  const [saving, setSaving] = useState(false);

  const load = useCallback(async () => {
    if (!token) return;
    try { setAccounts(await getAccounts(token)); setError(null); }
    catch (e) { setError(e instanceof ApiError ? e.message : "โหลดบัญชีไม่สำเร็จ"); }
  }, [token]);
  useEffect(() => { if (status === "ready") void Promise.resolve().then(load); }, [status, load]);

  function begin(account?: Account) {
    setEditing(account ?? null); setName(account?.name ?? ""); setKind(account?.kind ?? "bank"); setBalance(account?.balance ?? "");
    document.getElementById("account-name")?.focus();
  }

  async function submit(event: FormEvent) {
    event.preventDefault(); setError(null); if (!token) return;
    if (!name.trim() || name.trim().length > 80) { setError("ชื่อบัญชีต้องมี 1–80 ตัวอักษร"); return; }
    if (!isValidNonNegativeBahtInput(balance) || parseBahtToSatang(balance) === null || !isSafeSatang(parseBahtToSatang(balance)!)) { setError("ยอดคงเหลือต้องเป็นจำนวนไม่ติดลบ ทศนิยมไม่เกิน 2 ตำแหน่ง และอยู่ในขอบเขตที่รองรับ"); return; }
    setSaving(true);
    try {
      const input = { name: name.trim(), kind, balance };
      const saved = editing ? await updateAccount(token, editing.id, input) : await createAccount(token, input);
      setAccounts((items) => editing ? (items ?? []).map((item) => item.id === saved.id ? saved : item) : [...(items ?? []), saved]);
      setName(""); setBalance(""); setEditing(null);
    } catch (e) { setError(e instanceof ApiError ? e.message : "บันทึกบัญชีไม่สำเร็จ"); }
    finally { setSaving(false); }
  }

  async function remove(account: Account) {
    if (!token) return;
    if (!window.confirm(`ลบบัญชี “${account.name}” หรือไม่?`)) return;
    try { await deleteAccount(token, account.id); setAccounts((items) => (items ?? []).filter((item) => item.id !== account.id)); setError(null); }
    catch (e) { setError(e instanceof ApiError ? e.message : "ลบบัญชีไม่สำเร็จ"); }
  }

  if (status === "loading") return <ConnectingToLine />;
  if (status === "error") return <p className="alert error-alert" role="alert">เชื่อมต่อ LINE ไม่สำเร็จ: {liffError}</p>;
  if (!accounts && !error) return <Loading />;
  const assets = (accounts ?? []).filter((account) => account.kind !== "debt");
  const debts = (accounts ?? []).filter((account) => account.kind === "debt");
  return <div className="screen-stack">
    <section className="screen-intro"><div><h2>บัญชีและสินทรัพย์</h2><p>บันทึกมูลค่าปัจจุบันของสินทรัพย์และหนี้สินของคุณ</p></div></section>
    <p className="privacy-note">กรอกยอดคงเหลือปัจจุบันเพื่อใช้เป็นยอดตั้งต้น รายการใหม่ที่ผูกบัญชีจะปรับยอดนี้ให้อัตโนมัติ ส่วนรายการเก่าที่ไม่มีบัญชีจะไม่เปลี่ยนยอดย้อนหลัง</p>
    {error && <div className="alert error-alert" role="alert">{error} <button className="text-button" type="button" onClick={() => void load()}>ลองโหลดอีกครั้ง</button></div>}
    {!accounts && <Loading />}
    {accounts && <>
      {[{ title: "สินทรัพย์", items: assets }, { title: "หนี้สิน", items: debts }].map(({ title, items }) => <section className="panel asset-group" key={title}>
        <h3>{title}</h3><p>{items.length ? `${items.length} บัญชี` : `ยังไม่มี${title.toLowerCase()}`}</p>
        {items.map((account) => <div className={`channel-row ${account.kind === "debt" ? "debt-row" : ""}`} key={account.id}>
          <span className="row-icon" aria-hidden="true"><Icon name={account.kind === "debt" ? "debt" : "asset"} /></span>
          <div className="channel-copy"><strong>{account.name}</strong><span>{kinds.find((item) => item.kind === account.kind)?.label}</span></div>
          <span className="channel-value">฿<MoneyValue amount={account.balance} /></span>
          <button type="button" className="edit-inline" onClick={() => begin(account)}>แก้ไข</button>
          <button type="button" className="edit-inline" aria-label={`ลบบัญชี ${account.name}`} onClick={() => void remove(account)}>ลบ</button>
        </div>)}
      </section>)}
      <section className="panel settings-panel account-editor"><div className="memory-head"><div><h3>{editing ? "แก้ไขบัญชี" : "เพิ่มบัญชี"}</h3><p>ยอดที่กรอกเป็นยอดปัจจุบัน ไม่มีการตีราคาตลาดอัตโนมัติ</p></div></div>
        <form className="form-grid account-form" onSubmit={(event) => void submit(event)}>
          <div className="form-field"><label htmlFor="account-name">ชื่อบัญชี</label><input id="account-name" maxLength={80} value={name} onChange={(event) => setName(event.target.value)} required /></div>
          <div className="form-field"><label htmlFor="account-kind">ประเภทบัญชี</label><select id="account-kind" value={kind} onChange={(event) => setKind(event.target.value as AccountKind)}>{kinds.map((item) => <option key={item.kind} value={item.kind}>{item.label}</option>)}</select></div>
          <div className="form-field"><label htmlFor="account-balance">ยอดคงเหลือปัจจุบัน (บาท)</label><input id="account-balance" inputMode="decimal" value={balance} onChange={(event) => setBalance(event.target.value)} placeholder="0.00" required /></div>
          <div className="asset-actions form-field"><button className="primary-button" type="submit" disabled={saving}>{saving ? "กำลังบันทึก…" : editing ? "บันทึกการแก้ไข" : "เพิ่มบัญชี"}</button>{editing && <button className="secondary-button" type="button" onClick={() => begin()}>ยกเลิก</button>}</div>
        </form>
      </section>
    </>}
  </div>;
}
