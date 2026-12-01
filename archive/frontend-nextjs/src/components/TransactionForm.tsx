"use client";

import { useEffect, useState, type FormEvent } from "react";
import { createTransaction, updateTransaction, getCategories, getAccounts, ApiError } from "@/lib/api";
import { isValidBahtInput } from "@/lib/money";
import type { Account, Category, Direction, Transaction, TransactionInput } from "@/lib/types";

type Props = { mode: "create" | "edit"; token: string; initial?: Transaction; onSaved: (transaction: Transaction) => void };
function toLocalDateTimeInputValue(iso: string) {
  const date = new Date(iso); const pad = (value: number) => String(value).padStart(2, "0");
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}`;
}

export function TransactionForm({ mode, token, initial, onSaved }: Props) {
  const [categories, setCategories] = useState<Category[]>([]); const [accounts, setAccounts] = useState<Account[]>([]);
  const [occurredAt, setOccurredAt] = useState(toLocalDateTimeInputValue(initial?.occurred_at ?? new Date().toISOString()));
  const [amount, setAmount] = useState(initial?.amount ?? ""); const [direction, setDirection] = useState<Direction>(initial?.direction ?? "expense");
  const [categoryId, setCategoryId] = useState(initial?.category_id ?? ""); const [counterparty, setCounterparty] = useState(initial?.counterparty_name ?? "");
  const [note, setNote] = useState(initial?.note ?? ""); const [accountId, setAccountId] = useState(initial?.account_id ?? ""); const [toAccountId, setToAccountId] = useState(initial?.to_account_id ?? "");
  const [error, setError] = useState<string | null>(null); const [saving, setSaving] = useState(false);
  useEffect(() => { getCategories(token).then(setCategories).catch(() => {}); }, [token]);
  useEffect(() => { if (mode === "edit" && initial?.account_id) getAccounts(token).then(setAccounts).catch(() => {}); }, [token, mode, initial?.account_id]);

  function changeDirection(next: Direction) { setDirection(next); setCategoryId(""); if (next !== "transfer") setToAccountId(""); }
  async function handleSubmit(event: FormEvent) {
    event.preventDefault(); setError(null);
    if (!isValidBahtInput(amount)) { setError("จำนวนเงินต้องเป็นเลขบาททศนิยมไม่เกินสองตำแหน่งและมากกว่าศูนย์"); return; }
    if (!Number.isFinite(new Date(occurredAt).getTime())) { setError("กรุณาเลือกวันที่และเวลา"); return; }
    if (direction === "transfer" && (!accountId || !toAccountId || accountId === toAccountId)) { setError("การโอนต้องมีบัญชีต้นทางและปลายทางที่ต่างกัน"); return; }
    const input: TransactionInput = {
      occurred_at: new Date(occurredAt).toISOString(), amount, direction,
      category_id: direction === "transfer" ? null : categoryId || null,
      counterparty_name: direction === "transfer" ? "" : counterparty,
      note,
      ...(mode === "edit" ? { account_id: direction === "transfer" ? accountId || null : initial?.account_id ? accountId || null : null } : {}),
      ...(mode === "edit" && direction === "transfer" ? { to_account_id: toAccountId } : {}),
      ...(mode === "edit" && initial ? { source: initial.source } : {}),
    };
    setSaving(true);
    try {
      const saved = mode === "create" ? await createTransaction(token, input) : await updateTransaction(token, initial!.id, input);
      onSaved(saved);
    } catch (err) { setError(err instanceof ApiError ? err.message : "บันทึกไม่สำเร็จ"); }
    finally { setSaving(false); }
  }
  const filteredCategories = direction === "transfer" ? [] : categories.filter((category) => category.kind === direction);
  const accountOptions = accounts.filter((account) => direction === "transfer" ? account.kind !== "debt" : account.kind === "cash" || account.kind === "bank");
  return <form onSubmit={(event) => void handleSubmit(event)} className="panel settings-panel transaction-form">
    <label className="form-field"><span>วันที่และเวลา</span><input type="datetime-local" value={occurredAt} onChange={(event) => setOccurredAt(event.target.value)} required /></label>
    <label className="form-field"><span>จำนวนเงิน</span><input inputMode="decimal" value={amount} onChange={(event) => setAmount(event.target.value)} required /></label>
    <fieldset className="type-choice"><legend>ประเภท</legend>{(["expense", "income", "transfer"] as const).map((value) => <label key={value}><input type="radio" name="direction" checked={direction === value} onChange={() => changeDirection(value)} />{value === "expense" ? "รายจ่าย" : value === "income" ? "รายรับ" : "โอนเงิน"}</label>)}</fieldset>
    {mode === "edit" && (initial?.account_id || direction === "transfer") && <>
      <label className="form-field"><span>{direction === "transfer" ? "บัญชีต้นทาง" : "บัญชี"}</span><select value={accountId} onChange={(event) => setAccountId(event.target.value)} required><option value="">เลือกบัญชี</option>{accountOptions.map((account) => <option value={account.id} key={account.id}>{account.name}</option>)}</select></label>
      {direction === "transfer" && <label className="form-field"><span>บัญชีปลายทาง</span><select value={toAccountId} onChange={(event) => setToAccountId(event.target.value)} required><option value="">เลือกบัญชี</option>{accounts.filter((account) => account.kind !== "debt" && account.id !== accountId).map((account) => <option value={account.id} key={account.id}>{account.name}</option>)}</select></label>}
    </>}
    {direction !== "transfer" && <>
      <label className="form-field"><span>หมวดหมู่</span><select value={categoryId} onChange={(event) => setCategoryId(event.target.value)}><option value="">ไม่ระบุ</option>{filteredCategories.map((category) => <option key={category.id} value={category.id}>{category.name}</option>)}</select></label>
      <label className="form-field"><span>คู่ค้า</span><input value={counterparty} onChange={(event) => setCounterparty(event.target.value)} /></label>
    </>}
    <label className="form-field"><span>{direction === "transfer" ? "บันทึกการโอน" : "บันทึก"}</span><textarea value={note} onChange={(event) => setNote(event.target.value)} /></label>
    {mode === "edit" && !initial?.account_id && <p className="hint">รายการนี้ยังไม่ผูกบัญชี การแก้ไขจะคงสถานะเดิมและไม่เปลี่ยนยอดบัญชี</p>}
    {error && <p role="alert" className="alert error-alert">{error}</p>}
    <button type="submit" disabled={saving} className="primary-button">{saving ? "กำลังบันทึก…" : "บันทึก"}</button>
  </form>;
}
