"use client";

import Link from "next/link";
import { useCallback, useEffect, useState, type FormEvent } from "react";
import { useLiff } from "@/components/LiffProvider";
import { useAppSettings } from "@/components/AppSettings";
import { ApiError, createCategoryRule, deleteCategoryRule, getCategories, getCategoryRules, updateCategoryRule } from "@/lib/api";
import { isValidNonNegativeBahtInput, isSafeSatang, parseBahtToSatang } from "@/lib/money";
import type { Category, CategoryRule } from "@/lib/types";
import { ConnectingToLine, Loading } from "@/components/StatusMessages";

export default function SettingsPage() {
  const { status, token, error: liffError } = useLiff();
  const { settings, status: settingsStatus, saving, error: settingsError, save } = useAppSettings();
  const [categories, setCategories] = useState<Category[] | null>(null);
  const [rules, setRules] = useState<CategoryRule[] | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [goalDraft, setGoalDraft] = useState<string | null>(null);
  const [counterparty, setCounterparty] = useState("");
  const [direction, setDirection] = useState<"income" | "expense">("expense");
  const [categoryId, setCategoryId] = useState("");
  const [editing, setEditing] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const load = useCallback(async () => {
    if (!token) return;
    try {
      const [nextCategories, nextRules] = await Promise.all([getCategories(token), getCategoryRules(token)]);
      setCategories(nextCategories); setRules(nextRules); setError(null);
    } catch (e) { setError(e instanceof ApiError ? e.message : "โหลดการตั้งค่าไม่สำเร็จ"); }
  }, [token]);
  useEffect(() => { if (status === "ready") void Promise.resolve().then(load); }, [status, load]);

  async function submitGoal(event: FormEvent) {
    event.preventDefault(); setError(null);
    const goal = goalDraft ?? settings.goal;
    const amount = parseBahtToSatang(goal);
    if (!isValidNonNegativeBahtInput(goal) || amount === null || !isSafeSatang(amount)) { setError("เป้าหมายต้องเป็นจำนวนไม่ติดลบ ทศนิยมไม่เกิน 2 ตำแหน่ง และอยู่ในขอบเขตที่รองรับ"); return; }
    if (await save({ ...settings, goal })) setGoalDraft(null);
    else setError("บันทึกเป้าหมายไม่สำเร็จ");
  }
  async function submitRule(event: FormEvent) {
    event.preventDefault(); setError(null); if (!token) return; setBusy(true);
    try {
      const input = { counterparty_name: counterparty.trim().normalize("NFC"), direction, category_id: categoryId };
      const next = editing ? await updateCategoryRule(token, editing, input) : await createCategoryRule(token, input);
      setRules((items) => editing ? (items ?? []).map((rule) => rule.id === next.id ? next : rule) : [...(items ?? []), next]);
      setCounterparty(""); setCategoryId(""); setEditing(null);
    } catch (e) { setError(e instanceof ApiError ? e.message : "บันทึกความจำหมวดหมู่ไม่สำเร็จ"); }
    finally { setBusy(false); }
  }
  async function removeRule(rule: CategoryRule) {
    if (!token) return;
    try { await deleteCategoryRule(token, rule.id); setRules((items) => (items ?? []).filter((item) => item.id !== rule.id)); setError(null); }
    catch (e) { setError(e instanceof ApiError ? e.message : "ลบความจำหมวดหมู่ไม่สำเร็จ"); }
  }
  function editRule(rule: CategoryRule) {
    setEditing(rule.id); setCounterparty(rule.counterparty_name); setDirection(rule.direction); setCategoryId(rule.category_id);
    document.getElementById("rule-counterparty")?.focus();
  }

  if (status === "loading") return <ConnectingToLine />;
  if (status === "error") return <p className="alert error-alert" role="alert">เชื่อมต่อ LINE ไม่สำเร็จ: {liffError}</p>;
  const filteredCategories = (categories ?? []).filter((item) => item.kind === direction);
  return <div className="screen-stack">
    <section className="screen-intro"><div><h2>การตั้งค่า</h2><p>กำหนดรูปแบบการแสดงผลและจัดการความจำหมวดหมู่</p></div></section>
    {(error || settingsError) && <div className="alert error-alert" role="alert">{error ?? settingsError}<button type="button" className="text-button" onClick={() => void load()}>ลองใหม่</button></div>}
    <section className="panel settings-panel">
      <div className="setting-row"><div className="setting-label"><strong>ซ่อนยอดเงิน</strong><span>ซ่อนยอดบนหน้าจอ แต่ช่องกรอกยังแสดงค่าเพื่อแก้ไขได้</span></div><button type="button" className="switch" role="switch" aria-checked={settings.hide_balances} aria-label="ซ่อนยอดเงิน" disabled={settingsStatus !== "ready" || saving} onClick={() => void save({ ...settings, hide_balances: !settings.hide_balances })} /></div>
      <div className="setting-row"><div className="setting-label"><strong>แสดงทศนิยม</strong><span>แสดงจำนวนเงินเป็นสองตำแหน่งหลังจุดทศนิยม</span></div><button type="button" className="switch" role="switch" aria-checked={settings.show_decimals} aria-label="แสดงทศนิยม" disabled={settingsStatus !== "ready" || saving} onClick={() => void save({ ...settings, show_decimals: !settings.show_decimals })} /></div>
    </section>
    {settingsStatus === "loading" && <p className="hint">กำลังโหลดการตั้งค่า…</p>}
    <section className="panel settings-panel" id="goal"><div className="memory-head"><div><h3>เป้าหมายสินทรัพย์สุทธิ</h3><p>ใช้มูลค่าสุทธิจากยอดบัญชีจริงเพื่อแสดงความคืบหน้า</p></div></div>
      <form className="setting-row goal-setting" onSubmit={(event) => void submitGoal(event)}><label className="setting-label" htmlFor="goal-amount"><strong>เป้าหมาย (บาท)</strong><span>ใส่ 0 เพื่อปิดเป้าหมาย</span></label><div className="goal-input-row"><input id="goal-amount" inputMode="decimal" value={goalDraft ?? settings.goal} onChange={(event) => setGoalDraft(event.target.value)} /><button className="primary-button" disabled={saving || settingsStatus !== "ready"}>{saving ? "กำลังบันทึก…" : "บันทึก"}</button></div></form>
    </section>
    <section className="panel settings-panel"><div className="memory-head"><div><h3>หมวดหมู่</h3><p>จัดการหมวดหมู่ที่ใช้กับรายการรายรับและรายจ่าย</p></div><Link className="secondary-button" href="/categories">จัดการหมวดหมู่</Link></div></section>
    <section className="panel"><div className="memory-head"><div><h3>ความจำหมวดหมู่</h3><p>จับคู่ชื่อคู่ค้ากับหมวดหมู่เพื่อแนะนำในรายการถัดไป</p></div><strong>{rules?.length ?? "—"} รายการ</strong></div>
      {rules === null ? <Loading /> : rules.length === 0 ? <p className="memory-empty memory-note">ยังไม่มีความจำหมวดหมู่</p> : <ul className="memory-rules">{rules.map((rule) => <li className="memory-rule" key={rule.id}><div className="memory-rule-copy"><strong>{rule.counterparty_name}</strong><span>{rule.direction === "income" ? "รายรับ" : "รายจ่าย"} · {(categories ?? []).find((item) => item.id === rule.category_id)?.name ?? "หมวดหมู่ที่ไม่มีอยู่"}</span></div><div className="memory-row-actions"><button className="memory-edit" type="button" onClick={() => editRule(rule)}>แก้ไข</button><button className="memory-delete" type="button" onClick={() => void removeRule(rule)}>ลบ</button></div></li>)}</ul>}
      <form className="form-grid memory-form" onSubmit={(event) => void submitRule(event)}>
        <div className="form-field"><label htmlFor="rule-counterparty">ชื่อคู่ค้า</label><input id="rule-counterparty" maxLength={80} value={counterparty} onChange={(event) => setCounterparty(event.target.value)} required /></div>
        <div className="form-field"><label htmlFor="rule-direction">ประเภท</label><select id="rule-direction" value={direction} onChange={(event) => { setDirection(event.target.value as "income" | "expense"); setCategoryId(""); }}><option value="expense">รายจ่าย</option><option value="income">รายรับ</option></select></div>
        <div className="form-field"><label htmlFor="rule-category">หมวดหมู่</label><select id="rule-category" value={categoryId} onChange={(event) => setCategoryId(event.target.value)} required><option value="">เลือกหมวดหมู่</option>{filteredCategories.map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}</select></div>
        <div className="asset-actions form-field"><button type="submit" className="primary-button" disabled={busy || !filteredCategories.length}>{busy ? "กำลังบันทึก…" : editing ? "บันทึกความจำ" : "เพิ่มความจำ"}</button>{editing && <button type="button" className="secondary-button" onClick={() => { setEditing(null); setCounterparty(""); setCategoryId(""); }}>ยกเลิก</button>}</div>
      </form>
    </section>
  </div>;
}
