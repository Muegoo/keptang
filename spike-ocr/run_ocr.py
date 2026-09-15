"""รัน OCR ทุกรูปใน example-slip/ แล้วดัมพ์ข้อความดิบลง out/<engine>/<ชื่อไฟล์>.txt

นี่คือโค้ด spike (โค้ดทิ้ง) — ตอบคำถามเดียวว่า OCR อ่านสลิปไทยออกไหม
ไม่ได้ออกแบบให้เอาไปใช้ต่อในโปรดักชัน

วิธีใช้:
    .venv/bin/python run_ocr.py tesseract
    .venv/bin/python run_ocr.py paddle

จำกัดหน่วยความจำ (ค่าตั้งต้น 4096 MB) และจำนวน thread (ค่าตั้งต้น 4):
    MAX_MEMORY_MB=3000 CPU_THREADS=2 .venv/bin/python run_ocr.py paddle

ถ้าพีคหน่วยความจำเกินเพดาน สคริปต์จะหยุดเองหลังรูปที่ทำอยู่เสร็จ
รันซ้ำคำสั่งเดิมจะทำต่อจากรูปที่ยังไม่มีผลใน out/ ไม่เริ่มใหม่ตั้งแต่ต้น
"""

import os
import resource
import subprocess
import sys
import time
from pathlib import Path

from PIL import Image, ImageOps

HERE = Path(__file__).parent
SLIP_DIR = HERE.parent / "example-slip"
OUT_DIR = HERE / "out"
TESSDATA_DIR = HERE / "tessdata"

# รูปจากกล้อง 13MB (8064px) ทำให้ OCR ช้ามากโดยไม่จำเป็น — ย่อให้ด้านยาวไม่เกินนี้
MAX_SIDE = 2000

IMAGE_SUFFIXES = {".jpg", ".jpeg", ".png"}

# PaddleOCR ตัว server det เคยกินหน่วยความจำจนระบบฆ่า process ทิ้ง
# จึงคุมไว้สองชั้น: จำกัด thread ตั้งแต่ก่อนโหลดไลบรารี และเช็คพีคหลังทุกรูป
MAX_MEMORY_MB = int(os.environ.get("MAX_MEMORY_MB", "4096"))
CPU_THREADS = os.environ.get("CPU_THREADS", "4")
os.environ.setdefault("OMP_NUM_THREADS", CPU_THREADS)
os.environ.setdefault("PADDLE_PDX_DISABLE_MODEL_SOURCE_CHECK", "True")


def peak_memory_mb():
    # macOS คืน ru_maxrss เป็น byte ส่วน Linux คืนเป็น KB
    peak = resource.getrusage(resource.RUSAGE_SELF).ru_maxrss
    if sys.platform == "darwin":
        return peak / (1024 * 1024)
    return peak / 1024


def list_images():
    return sorted(
        p for p in SLIP_DIR.iterdir() if p.suffix.lower() in IMAGE_SUFFIXES
    )


def prepare_image(path):
    """เปิดรูป หมุนตาม EXIF และย่อถ้าใหญ่เกิน คืน path ของรูปที่เตรียมแล้ว"""
    prepared_dir = OUT_DIR / "prepared"
    prepared_dir.mkdir(parents=True, exist_ok=True)
    out = prepared_dir / (path.stem + ".png")
    if out.exists():
        return out

    image = Image.open(path)
    image = ImageOps.exif_transpose(image).convert("RGB")
    if max(image.size) > MAX_SIDE:
        image.thumbnail((MAX_SIDE, MAX_SIDE))
    image.save(out)
    return out


def run_tesseract(image_path):
    # psm 6 = มองทั้งรูปเป็นบล็อกข้อความเดียว เหมาะกับสลิปที่จัดเป็นบรรทัด ๆ
    command = [
        "tesseract",
        str(image_path),
        "-",
        "-l", "tha+eng",
        "--tessdata-dir", str(TESSDATA_DIR),
        "--psm", "6",
    ]
    result = subprocess.run(command, capture_output=True, text=True, check=True)
    return result.stdout


_paddle = None


def run_paddle(image_path):
    global _paddle
    if _paddle is None:
        from paddleocr import PaddleOCR

        # ระบุชื่อโมเดลทั้งคู่ให้ชัด: ถ้าระบุแค่ detection แล้วปล่อย lang="th" เฉย ๆ
        # PaddleOCR 3.7 จะเงียบ ๆ สลับ recognition ไปเป็นโมเดลที่ไม่รู้จักภาษาไทย
        # ส่วน detection ใช้ตัว mobile เพราะตัว server บน CPU ช้ากว่า ~50 เท่า (146s vs 2.5s ต่อรูป)
        # โดยยังอ่านยอดบนสลิป K PLUS ได้เหมือนกัน
        # ปิดตัวแก้เอียง/แก้หมุนไว้ก่อน — สลิปเป็น screenshot ตรง ๆ อยู่แล้ว
        _paddle = PaddleOCR(
            text_detection_model_name="PP-OCRv5_mobile_det",
            text_recognition_model_name="th_PP-OCRv5_mobile_rec",
            cpu_threads=int(CPU_THREADS),
            use_doc_orientation_classify=False,
            use_doc_unwarping=False,
            use_textline_orientation=False,
        )
    results = _paddle.predict(str(image_path))
    lines = []
    for page in results:
        lines.extend(page["rec_texts"])
    return "\n".join(lines)


ENGINES = {"tesseract": run_tesseract, "paddle": run_paddle}


def main():
    if len(sys.argv) != 2 or sys.argv[1] not in ENGINES:
        print(f"usage: run_ocr.py <{'|'.join(ENGINES)}>")
        sys.exit(1)

    engine_name = sys.argv[1]
    run = ENGINES[engine_name]
    out_dir = OUT_DIR / engine_name
    out_dir.mkdir(parents=True, exist_ok=True)

    images = list_images()
    done = 0
    total_seconds = 0.0
    for image in images:
        out_path = out_dir / (image.name + ".txt")
        if out_path.exists():
            continue

        prepared = prepare_image(image)
        started = time.time()
        text = run(prepared)
        elapsed = time.time() - started
        total_seconds += elapsed
        done += 1

        out_path.write_text(text, encoding="utf-8")
        peak = peak_memory_mb()
        print(f"{image.name:40s} {elapsed:5.1f}s  {len(text):5d} chars  peak {peak:,.0f} MB")

        if peak > MAX_MEMORY_MB:
            print(f"\nหยุด: พีคหน่วยความจำ {peak:,.0f} MB เกินเพดาน {MAX_MEMORY_MB} MB "
                  f"(ทำไป {done} รูป รันคำสั่งเดิมซ้ำเพื่อทำต่อ)")
            sys.exit(2)

    if done == 0:
        print(f"{engine_name}: ทุกรูปมีผลอยู่แล้วใน {out_dir}")
        return
    print(f"\n{engine_name}: {done} images, {total_seconds:.1f}s total, "
          f"{total_seconds / done:.1f}s avg, peak {peak_memory_mb():,.0f} MB")


if __name__ == "__main__":
    main()
