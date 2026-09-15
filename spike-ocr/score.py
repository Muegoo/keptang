"""เทียบข้อความดิบจาก OCR กับ labels.csv แล้วสรุปเป็นตารางต่อแหล่งที่มา

คำถามที่ตอบ: ในข้อความดิบที่ engine อ่านออกมา มี "ยอดเงิน" กับ "ชื่อคู่ค้า" โผล่ไหม
ยังไม่ได้พยายามดึงค่าออกมา (นั่นเป็นงานของ slip-reader) — แค่ดูว่าวัตถุดิบพอไหม

วิธีใช้:
    .venv/bin/python score.py            # ทุก engine ที่มีผลใน out/
    .venv/bin/python score.py tesseract  # engine เดียว
"""

import csv
import re
import sys
from collections import defaultdict
from pathlib import Path

HERE = Path(__file__).parent
LABELS_PATH = HERE.parent / "example-slip" / "labels.csv"
OUT_DIR = HERE / "out"


def load_labels():
    with LABELS_PATH.open(encoding="utf-8") as f:
        return list(csv.DictReader(f))


def normalize(text):
    """ตัดช่องว่างทิ้งทั้งหมด — OCR มักเว้นวรรคผิดที่ในภาษาไทย"""
    return re.sub(r"\s+", "", text)


def amount_variants(amount):
    """คืนรูปแบบตัวเลขที่ยอมรับได้ เช่น 29311.00 → {"29,311.00", "29311.00", "29311"}"""
    value = float(amount)
    variants = {f"{value:,.2f}", f"{value:.2f}"}
    if value == int(value):
        variants.add(f"{int(value):,}")
        variants.add(str(int(value)))
    # OCR ทั้งสองตัวอ่านจุลภาคเป็นจุดบ่อย (31,700.00 → 31.700.00)
    # slip-reader ต้อง normalize ตรงนี้อยู่แล้ว จึงนับว่าเจอ
    variants |= {v.replace(",", ".") for v in variants}
    return variants


def amount_found(amount, text):
    return any(v in text for v in amount_variants(amount))


def counterparty_found(name, text):
    """ถือว่าพบถ้าชื่อทั้งชื่อ หรืออย่างน้อยครึ่งหนึ่งของคำในชื่อ โผล่ในข้อความ"""
    if normalize(name) in text:
        return True
    words = [w for w in re.split(r"[\s()]+", name) if len(w) >= 3]
    if not words:
        return False
    hits = sum(1 for w in words if w in text)
    return hits * 2 >= len(words)


def score_engine(engine, labels):
    engine_dir = OUT_DIR / engine
    per_source = defaultdict(lambda: {"n": 0, "amount": 0, "name": 0})
    misses = []
    negatives_with_amount = 0

    for row in labels:
        text_path = engine_dir / (row["file"] + ".txt")
        if not text_path.exists():
            continue
        text = normalize(text_path.read_text(encoding="utf-8"))

        if row["is_slip"] != "yes":
            # รูปที่ไม่ใช่สลิป: อยากรู้ว่า OCR เห็นตัวเลขหน้าตาเหมือนเงินไหม (false positive)
            if re.search(r"\d+\.\d\d", text):
                negatives_with_amount += 1
            continue

        stats = per_source[row["source"]]
        stats["n"] += 1
        got_amount = amount_found(row["amount"], text)
        got_name = counterparty_found(row["counterparty"], text)
        stats["amount"] += got_amount
        stats["name"] += got_name
        if not (got_amount and got_name):
            misses.append((row["file"], row["source"], got_amount, got_name))

    return per_source, misses, negatives_with_amount


def print_report(engine, per_source, misses, negatives_with_amount):
    print(f"\n## {engine}\n")
    print(f"| แหล่งที่มา | ใบ | เจอยอด | เจอชื่อ |")
    print(f"|---|---|---|---|")
    total = {"n": 0, "amount": 0, "name": 0}
    for source in sorted(per_source):
        s = per_source[source]
        print(f"| {source} | {s['n']} | {s['amount']}/{s['n']} | {s['name']}/{s['n']} |")
        for key in total:
            total[key] += s[key]
    print(f"| **รวม** | {total['n']} | **{total['amount']}/{total['n']}** "
          f"| **{total['name']}/{total['n']}** |")
    print(f"\nรูปที่ไม่ใช่สลิปแต่ OCR เห็นตัวเลขหน้าตาเหมือนเงิน: {negatives_with_amount}")

    if misses:
        print(f"\nพลาด ({len(misses)}):")
        for file, source, got_amount, got_name in misses:
            what = []
            if not got_amount:
                what.append("ยอด")
            if not got_name:
                what.append("ชื่อ")
            print(f"- {file} ({source}): ไม่เจอ{'+'.join(what)}")


def main():
    labels = load_labels()
    engines = sys.argv[1:] or sorted(
        p.name for p in OUT_DIR.iterdir() if p.is_dir() and p.name != "prepared"
    )
    for engine in engines:
        print_report(engine, *score_engine(engine, labels))


if __name__ == "__main__":
    main()
