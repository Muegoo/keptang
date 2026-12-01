"use client";

import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import Link from "next/link";
import { useLiff } from "@/components/LiffProvider";
import { getCategories, getAccounts, getTransactions, deleteTransaction, bulkUpdateTransactions, ApiError } from "@/lib/api";
import type { Account, Category, Direction, Transaction } from "@/lib/types";
import { TransactionRow } from "@/components/TransactionRow";
import { BulkActionBar } from "@/components/BulkActionBar";
import { ExportButtons } from "@/components/ExportButtons";
import { ConnectingToLine, Loading } from "@/components/StatusMessages";

function startOfLocalDay(value: string) { return new Date(`${value}T00:00:00`).toISOString(); }
function endOfLocalDay(value: string) { return new Date(`${value}T23:59:59.999`).toISOString(); }

export default function TransactionsPage() {
  const { status, token, error: liffError } = useLiff();
  const [categories, setCategories] = useState<Category[]>([]);
  const [accounts, setAccounts] = useState<Account[]>([]);
  const [transactions, setTransactions] = useState<Transaction[] | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [from, setFrom] = useState(""); const [to, setTo] = useState("");
  const [query, setQuery] = useState(""); const [kind, setKind] = useState<"all" | Direction>("all");
  const [selected, setSelected] = useState<Set<string>>(new Set());
  const [loading, setLoading] = useState(false);
  const requestGeneration = useRef(0);
  const load = useCallback(async () => {
    if (!token) return;
    const generation = ++requestGeneration.current;
    setLoading(true);
    setError(null);
    try {
      const [cats, accts, txs] = await Promise.all([getCategories(token), getAccounts(token), getTransactions(token, { from: from ? startOfLocalDay(from) : undefined, to: to ? endOfLocalDay(to) : undefined })]);
      if (generation === requestGeneration.current) {
        setCategories(cats); setAccounts(accts); setTransactions(txs); setSelected(new Set());
      }
    } catch (e) {
      if (generation === requestGeneration.current) setError(e instanceof ApiError ? e.message : "โหลดรายการไม่สำเร็จ");
    } finally {
      if (generation === requestGeneration.current) setLoading(false);
    }
  }, [token, from, to]);
  useEffect(() => {
    if (status !== "ready") return;
    let active = true;
    void Promise.resolve().then(() => { if (active) void load(); });
    return () => { active = false; requestGeneration.current += 1; };
  }, [status, load]);
  const categoryById = useMemo(() => Object.fromEntries(categories.map((item) => [item.id, item])), [categories]);
  const accountById = useMemo(() => Object.fromEntries(accounts.map((item) => [item.id, item])), [accounts]);
  const visible = useMemo(() => (transactions ?? []).filter((item) => {
    if (kind !== "all" && item.direction !== kind) return false;
    const text = `${item.counterparty_name} ${item.note} ${categoryById[item.category_id ?? ""]?.name ?? ""} ${accountById[item.account_id ?? ""]?.name ?? ""} ${accountById[item.to_account_id ?? ""]?.name ?? ""}`.toLocaleLowerCase("th");
    return text.includes(query.trim().toLocaleLowerCase("th"));
  }), [transactions, kind, query, categoryById, accountById]);
  const filters: { id: "all" | Direction; label: string }[] = [{ id: "all", label: "ทั้งหมด" }, { id: "expense", label: "รายจ่าย" }, { id: "income", label: "รายรับ" }, { id: "transfer", label: "โอนเงิน" }];
  function toggleSelect(id: string) { setSelected((previous) => { const next = new Set(previous); if (next.has(id)) next.delete(id); else next.add(id); return next; }); }
  async function remove(id: string) {
    if (!token) return;
    try { await deleteTransaction(token, id); setTransactions((previous) => previous?.filter((item) => item.id !== id) ?? previous); setSelected((previous) => { const next = new Set(previous); next.delete(id); return next; }); }
    catch (e) { setError(e instanceof ApiError ? e.message : "ลบรายการไม่สำเร็จ"); }
  }
  async function applyBulk(category_id: string) {
    if (!token) return;
    try { await bulkUpdateTransactions(token, [...selected], { category_id }); setSelected(new Set()); await load(); }
    catch (e) { setError(e instanceof ApiError ? e.message : "แก้หลายรายการไม่สำเร็จ ไม่มีรายการไหนถูกแก้เลย"); }
  }
  if (status === "loading") return <ConnectingToLine />;
  if (status === "error") return <p className="alert error-alert" role="alert">เชื่อมต่อ LINE ไม่สำเร็จ: {liffError}</p>;
  if (transactions === null && !error) return <Loading />;
  return <div className="screen-stack">
    <section className="screen-intro"><div><h2>รายการทั้งหมด</h2><p>ค้นหา กรอง และจัดการรายการรายรับ รายจ่าย และการโอน</p></div><Link className="primary-button" href="/transactions/new">เพิ่มรายการ</Link></section>
    {error && <div className="alert error-alert" role="alert">{error}<button className="text-button" type="button" onClick={() => void load()}>ลองโหลดอีกครั้ง</button></div>}
    <section className="panel list-panel" aria-busy={loading}>
      <div className="filter-bar"><div className="filter-tabs" role="group" aria-label="กรองตามประเภทรายการ">{filters.map((filter) => <button key={filter.id} type="button" aria-pressed={kind === filter.id} onClick={() => setKind(filter.id)}>{filter.label}</button>)}</div>
        <label className="search-field"><span className="sr-only">ค้นหารายการ</span><input type="search" value={query} onChange={(event) => setQuery(event.target.value)} placeholder="ค้นหาชื่อคู่ค้า บันทึก หรือหมวดหมู่" /></label>
      </div>
      <div className="filter-bar date-filters"><label className="form-field"><span>จากวันที่</span><input type="date" value={from} onChange={(event) => setFrom(event.target.value)} /></label><label className="form-field"><span>ถึงวันที่</span><input type="date" value={to} onChange={(event) => setTo(event.target.value)} /></label></div>
      {transactions && <><p className="hint result-count">แสดง {visible.length} จาก {transactions.length} รายการ</p>{transactions.length >= 200 && <p className="alert warning-alert">แสดงได้สูงสุด 200 รายการต่อครั้ง ใช้ตัวกรองวันที่เพื่อค้นหารายการเก่า</p>}
        <ExportButtons token={token} from={from ? startOfLocalDay(from) : undefined} to={to ? endOfLocalDay(to) : undefined} />
        <BulkActionBar selectedCount={selected.size} categories={categories} onApply={applyBulk} />
        {visible.length === 0 ? <p className="empty-state">{transactions.length ? "ไม่พบรายการที่ตรงกับตัวกรอง" : "ยังไม่มีรายการ ลองเพิ่มรายการแรกได้เลย"}</p> : <ul className="transaction-list">{visible.map((transaction) => <TransactionRow key={transaction.id} transaction={transaction} categoryById={categoryById} accountById={accountById} selected={selected.has(transaction.id)} onToggleSelect={toggleSelect} onDelete={(id) => void remove(id)} />)}</ul>}
      </>}
    </section>
  </div>;
}
