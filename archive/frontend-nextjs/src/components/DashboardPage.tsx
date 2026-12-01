"use client";

import { useCallback, useEffect, useMemo, useRef, useState, type CSSProperties } from "react";
import Link from "next/link";
import { useLiff } from "@/components/LiffProvider";
import { ConnectingToLine, Loading } from "@/components/StatusMessages";
import { MoneyValue, useAppSettings } from "@/components/AppSettings";
import { Icon } from "@/components/Icon";
import { TransactionRow } from "@/components/TransactionRow";
import { ApiError, getAccounts, getCategories, getOverview, getTransactions } from "@/lib/api";
import { formatBahtForDisplay, formatSatangAsBaht, parseBahtToSatang } from "@/lib/money";
import type { Account, Category, Overview, Transaction } from "@/lib/types";

type Months = 3 | 6 | 12;
type DashboardData = { overview: Overview; accounts: Account[]; categories: Category[]; transactions: Transaction[] };

function monthLabel(month: string) {
  const date = new Date(`${month}-01T12:00:00`);
  return new Intl.DateTimeFormat("th-TH", { month: "short" }).format(date);
}

const CHART_TOP = 34;
const CHART_MID = 93;
const CHART_BOTTOM = 152;

function chartModel(history: Overview["history"]) {
  if (!history.length) return { points: [], axis: [] as { value: bigint; y: number }[] };
  const values = history.map((entry) => parseBahtToSatang(entry.net_worth) ?? 0n);
  const valueMin = values.reduce((a, b) => (a < b ? a : b));
  const valueMax = values.reduce((a, b) => (a > b ? a : b));
  const padding = valueMin === valueMax ? (valueMin < 0n ? -valueMin : valueMin) / 10n > 100n
    ? (valueMin < 0n ? -valueMin : valueMin) / 10n : 100n : 0n;
  const min = valueMin - padding;
  const max = valueMax + padding;
  const range = max - min;
  const points = history.map((entry, index) => {
    const x = history.length === 1 ? 236 : 62 + (index * 352) / (history.length - 1);
    const scaled = Number(((values[index] - min) * 1000n) / range) / 1000;
    return { ...entry, x, y: CHART_BOTTOM - scaled * (CHART_BOTTOM - CHART_TOP) };
  });
  return {
    points,
    axis: [
      { value: max, y: CHART_TOP },
      { value: min + range / 2n, y: CHART_MID },
      { value: min, y: CHART_BOTTOM },
    ],
  };
}

function compactAxisLabel(satang: bigint, showDecimals: boolean) {
  const absolute = satang < 0n ? -satang : satang;
  const compact = (divisor: bigint, suffix: string) => {
    const tenths = (absolute * 10n + divisor / 2n) / divisor;
    return `${satang < 0n ? "−" : ""}${tenths / 10n}.${tenths % 10n}${suffix}`;
  };
  if (absolute >= 100_000_000n) return `฿${compact(100_000_000n, "M")}`;
  if (absolute >= 100_000n) return `฿${compact(100_000n, "K")}`;
  return `฿${formatBahtForDisplay(formatSatangAsBaht(satang), showDecimals)}`;
}

function percent(value: string, total: string) {
  const n = parseBahtToSatang(value) ?? 0n;
  const d = parseBahtToSatang(total) ?? 0n;
  if (n <= 0n || d <= 0n) return 0;
  return Number((n * 1000n) / d) / 10;
}

export function DashboardPage() {
  const { status: liffStatus, token, error: liffError } = useLiff();
  const { settings, status: settingsStatus } = useAppSettings();
  const [months, setMonths] = useState<Months>(6);
  const [data, setData] = useState<DashboardData | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [equationOpen, setEquationOpen] = useState(false);
  const [loading, setLoading] = useState(false);
  const requestGeneration = useRef(0);

  const load = useCallback(async () => {
    if (!token) return;
    const generation = ++requestGeneration.current;
    setLoading(true);
    setError(null);
    try {
      const [overview, accounts, categories, transactions] = await Promise.all([
        getOverview(token, months), getAccounts(token), getCategories(token), getTransactions(token),
      ]);
      if (generation === requestGeneration.current) setData({ overview, accounts, categories, transactions });
    } catch (e) {
      if (generation === requestGeneration.current) setError(e instanceof ApiError ? e.message : "โหลดภาพรวมไม่สำเร็จ");
    } finally {
      if (generation === requestGeneration.current) setLoading(false);
    }
  }, [token, months]);

  useEffect(() => {
    if (liffStatus !== "ready") return;
    let active = true;
    void Promise.resolve().then(() => { if (active) void load(); });
    return () => { active = false; requestGeneration.current += 1; };
  }, [liffStatus, load]);

  const categoryById = useMemo(() => Object.fromEntries((data?.categories ?? []).map((c) => [c.id, c])), [data?.categories]);
  const accountById = useMemo(() => Object.fromEntries((data?.accounts ?? []).map((a) => [a.id, a])), [data?.accounts]);
  const chart = useMemo(() => chartModel(data?.overview.history ?? []), [data?.overview.history]);
  const points = chart.points;

  if (liffStatus === "loading") return <ConnectingToLine />;
  if (liffStatus === "error") return <p role="alert" className="alert error-alert">เชื่อมต่อ LINE ไม่สำเร็จ: {liffError}</p>;
  if (!data && (loading || !error)) return <Loading />;
  if (!data && error) return <section className="page-state"><p role="alert" className="alert error-alert">{error}</p><button className="secondary-button" onClick={() => void load()}>ลองโหลดอีกครั้ง</button></section>;
  if (!data) return null;

  const { overview, accounts, transactions } = data;
  const assetAccounts = accounts.filter((account) => account.kind !== "debt");
  const debtAccounts = accounts.filter((account) => account.kind === "debt");
  const changePositive = overview.monthly_change === null || !overview.monthly_change.startsWith("-");
  const goal = parseBahtToSatang(overview.goal) ?? 0n;
  const netWorth = parseBahtToSatang(overview.net_worth) ?? 0n;
  const remaining = formatSatangAsBaht(goal > netWorth ? goal - netWorth : 0n);
  const progress = goal > 0n && netWorth > 0n ? Math.min(100, Number((netWorth * 1000n) / goal) / 10) : 0;
  const path = points.map((point, i) => `${i === 0 ? "M" : "L"}${point.x},${point.y}`).join(" ");
  const area = points.length ? `${path} L${points.at(-1)?.x},166 L${points[0].x},166 Z` : "";
  const recent = [...transactions].sort((a, b) => b.occurred_at.localeCompare(a.occurred_at)).slice(0, 5);

  return (
    <div className="overview-layout">
      <div className="main-column">
        <section className="panel net-panel" aria-labelledby="net-worth-title">
          <div className="net-head">
            <div>
              <p className="panel-label" id="net-worth-title">มูลค่าสินทรัพย์สุทธิ</p>
              <div className="net-amount"><span className="currency">฿</span><MoneyValue amount={overview.net_worth} /></div>
            </div>
            <span className="net-mark" aria-hidden="true"><Icon name="overview" size={21} /></span>
          </div>
          <div className="balance-split">
            <div className="balance-item"><i className="balance-dot" /><span>สินทรัพย์</span><strong>฿<MoneyValue amount={overview.assets} /></strong></div>
            <div className="balance-item"><i className="balance-dot debt" /><span>หนี้สิน</span><strong>฿<MoneyValue amount={overview.liabilities} /></strong></div>
            <div className="balance-item"><span>เปลี่ยนแปลงเดือนนี้</span><strong className={changePositive ? "positive" : "negative"}>
              {overview.monthly_change === null ? "—" : <>{changePositive ? "+" : ""}฿<MoneyValue amount={overview.monthly_change} /></>}
            </strong></div>
          </div>
          <div className="source-row">
            <span className="source-note">จากยอดสินทรัพย์ที่บันทึก ลบด้วยหนี้สิน</span>
            <button type="button" className="text-button" aria-expanded={equationOpen} onClick={() => setEquationOpen((v) => !v)}>
              ดูที่มาของยอด <span aria-hidden="true">{equationOpen ? "⌃" : "⌄"}</span>
            </button>
          </div>
          <div className={`equation ${equationOpen ? "open" : ""}`} aria-hidden={!equationOpen}>
            <div className="equation-inner"><div className="equation-content">
              <span>สินทรัพย์</span><strong>฿<MoneyValue amount={overview.assets} /></strong><span>−</span>
              <span>หนี้สิน</span><strong>฿<MoneyValue amount={overview.liabilities} /></strong><span>=</span>
              <strong>฿<MoneyValue amount={overview.net_worth} /></strong>
            </div></div>
          </div>
        </section>

        <section className="panel chart-panel" aria-labelledby="history-heading" aria-busy={loading}>
          <div className="section-head">
            <h2 id="history-heading">มูลค่าสินทรัพย์สุทธิ</h2>
            <div className="period-tabs" role="group" aria-label="ช่วงเวลาของกราฟ">
              {([3, 6, 12] as const).map((value) => <button key={value} type="button" aria-pressed={months === value} onClick={() => setMonths(value)}>{value === 12 ? "1ปี" : `${value}ด.`}</button>)}
            </div>
          </div>
          {error && <p role="alert" className="inline-error">{error}</p>}
          {loading ? <p className="chart-empty">กำลังอัปเดตข้อมูล…</p> : points.length === 0 ? (
            <p className="chart-empty">มีข้อมูลสินทรัพย์คงเหลืออยู่เมื่อมีการบันทึกยอดบัญชี</p>
          ) : (
            <div className="chart-wrap">
              <svg viewBox="0 0 440 190" role="img" aria-label={`มูลค่าสุทธิย้อนหลัง ${points.length} เดือนจากยอดที่บันทึกจริง`}>
                {[CHART_TOP, CHART_MID, CHART_BOTTOM].map((y) => <line key={y} x1="56" x2="426" y1={y} y2={y} className="chart-grid" />)}
                {settings.hide_balances || settingsStatus !== "ready" ? null : chart.axis.map(({ value, y }, index) => <text key={index} x="49" y={y + 4} textAnchor="end" className="chart-axis chart-value-axis">{compactAxisLabel(value, settings.show_decimals)}</text>)}
                <path d={area} className="chart-area" />
                <path d={path} className="chart-line" />
                {points.map((point) => <g key={point.month}>
                  <circle cx={point.x} cy={point.y} r="4" className="chart-point"><title>{settings.hide_balances || settingsStatus !== "ready" ? `${monthLabel(point.month)}: ซ่อนยอดเงิน` : `${monthLabel(point.month)}: ฿${point.net_worth}`}</title></circle>
                  <text x={point.x} y="184" textAnchor="middle" className="chart-axis">{monthLabel(point.month)}</text>
                </g>)}
              </svg>
            </div>
          )}
          <div className="goal-line">
            <div className="goal-copy">
              <strong>{goal > 0n ? <>เป้าหมาย ฿<MoneyValue amount={overview.goal} /></> : "ยังไม่ได้ตั้งเป้าหมาย"}</strong>
              <span>{goal > 0n ? <>อีก ฿<MoneyValue amount={remaining} /> ถึงเป้าหมาย</> : "ตั้งเป้าหมายเพื่อดูความคืบหน้า"}</span>
            </div>
            <Link className="text-button goal-edit" href="/settings#goal">{goal > 0n ? "แก้ไขเป้าหมาย" : "ตั้งเป้าหมาย"}</Link>
          </div>
          {goal > 0n && <div className="progress-track" role="progressbar" aria-label="ความคืบหน้าสู่เป้าหมาย" aria-valuemin={0} aria-valuemax={100} aria-valuenow={Math.round(progress)}><span style={{ "--progress": progress / 100 } as CSSProperties} /></div>}
          {overview.monthly_change === null && <p className="hint no-history-note">ยังไม่มีข้อมูลของเดือนก่อนหน้าเพื่อนำมาเปรียบเทียบ</p>}
          <div className="monthly-flow"><span>รายรับเดือนนี้ <strong>฿<MoneyValue amount={overview.income} /></strong></span><span>รายจ่ายเดือนนี้ <strong>฿<MoneyValue amount={overview.expense} /></strong></span></div>
        </section>

        <section className="panel list-panel" aria-labelledby="recent-heading">
          <div className="section-head"><h2 id="recent-heading">รายการล่าสุด</h2><Link className="text-button all-link" href="/transactions">ดูทั้งหมด →</Link></div>
          {recent.length === 0 ? <p className="empty-state">ยังไม่มีรายการ ลองเพิ่มรายการแรกจากปุ่ม “เพิ่มสลิป”</p> : (
            <ul className="transaction-list">{recent.map((transaction) => <TransactionRow key={transaction.id} transaction={transaction} categoryById={categoryById} accountById={accountById} />)}</ul>
          )}
        </section>
      </div>

      <aside className="side-column">
        <section className="panel allocation-panel" aria-labelledby="allocation-heading">
          <div className="section-head"><h2 id="allocation-heading">สินทรัพย์แยกตามช่องทาง</h2></div>
          <div className="allocation-total">สินทรัพย์รวม <span>฿<MoneyValue amount={overview.assets} /></span></div>
          {assetAccounts.length === 0 ? <p className="empty-state compact">ยังไม่มีบัญชีสินทรัพย์ <Link href="/savings">เพิ่มบัญชี</Link></p> : <>
            <div className="allocation-bar" role="img" aria-label="สัดส่วนสินทรัพย์ตามบัญชี">
              {assetAccounts.map((account) => <span key={account.id} className="allocation-segment" style={{ width: `${percent(account.balance, overview.assets)}%` }} />)}
            </div>
            <ul className="legend-list">{assetAccounts.map((account) => <li key={account.id} className="legend-item"><i className="legend-dot" /><span>{account.name}</span><strong>฿<MoneyValue amount={account.balance} /></strong></li>)}</ul>
          </>}
          {debtAccounts.length > 0 && <p className="callout-note">มีบัญชีหนี้สิน {debtAccounts.length} บัญชี รวมในยอดสุทธิแล้ว</p>}
          <p className="callout-note">ยอดสินทรัพย์เป็นมูลค่าที่บันทึกไว้ ไม่ได้อัปเดตราคาตลาดอัตโนมัติ</p>
        </section>
        <section className="privacy-note">การโอนระหว่างบัญชีเป็นการย้ายเงิน จึงไม่เพิ่มรายรับหรือมูลค่าสินทรัพย์สุทธิ</section>
      </aside>
    </div>
  );
}
