# spike-ocr — โค้ดทิ้ง

Spike 1 วันเพื่อตอบคำถามเดียว: *OCR อ่านยอดเงินกับชื่อคู่ค้าจากสลิปไทยออกไหม และ PaddleOCR กับ Tesseract อันไหนดีกว่า*

ผลและการตัดสินใจอยู่ที่ `docs/superpowers/specs/2026-09-14-ocr-spike-result.md` ใน repo วางแผน (private)

เป็น Python เพราะ PaddleOCR ไม่มี binding ภาษาอื่นที่ใช้ได้ — ยกเว้นจากกฎ tech stack ใน `AGENTS.md` ข้อ 2
เฉพาะโค้ดชุดนี้ ห้ามเอาไปใช้ต่อใน `slip-reader` หรือ `keptang` จริง

## รัน

```sh
python3 -m venv .venv
.venv/bin/pip install paddlepaddle paddleocr pillow
curl -sSL -o tessdata/tha.traineddata https://github.com/tesseract-ocr/tessdata_best/raw/main/tha.traineddata
curl -sSL -o tessdata/eng.traineddata https://github.com/tesseract-ocr/tessdata_best/raw/main/eng.traineddata

.venv/bin/python run_ocr.py tesseract   # ต้องมี tesseract 5 ในเครื่อง
.venv/bin/python run_ocr.py paddle
MAX_MEMORY_MB=3000 CPU_THREADS=2 .venv/bin/python run_ocr.py paddle   # จำกัดหน่วยความจำ/thread (ค่าตั้งต้น 4096 MB / 4)
.venv/bin/python score.py               # เทียบกับ ../example-slip/labels.csv
```

รอบ mobile (ค่าตั้งต้น) พีคที่ ~2.4 GB ถ้าเกินเพดานสคริปต์หยุดเองหลังรูปที่ทำอยู่ รันซ้ำแล้วทำต่อจากที่ค้าง

`../example-slip/` และ `out/` มีชื่อ/เลขบัญชีจริง — gitignored ทั้งคู่
