# การ Deploy Keptang ขึ้น Cloudflare

## 1. Frontend (`frontend/` บน Cloudflare Workers — ฟรี $0/เดือน)

โปรเจคตั้งค่า `frontend/wrangler.jsonc` ให้เสิร์ฟ SvelteKit static SPA (`build/`) พร้อม `single-page-application` fallback สำหรับ deep routes (`/summary`, `/pockets`, `/settings`, `/transactions/*`) เรียบร้อยแล้ว

### วิธี Deploy จากเครื่องด้วย API Token ชั่วคราว

1. สร้าง API Token ใน Cloudflare Dashboard → **My Profile → API Tokens → Create Token**:
   - ใช้ template **Edit Cloudflare Workers** (หรือกำหนดสิทธิ์เฉพาะ `Account > Workers Scripts: Edit`)
   - ตั้งวันหมดอายุ (TTL) เป็นแบบชั่วคราวตามต้องการ
2. ส่งออกตัวแปรในเทอร์มินัลแล้ว deploy:
   - `export CLOUDFLARE_API_TOKEN=...`
   - `export CLOUDFLARE_ACCOUNT_ID=...` (คัดลอกจากหน้า Workers & Pages → Account ID)
   - *(ไม่บังคับ ถ้าจะต่อ Backend จริง)* ตั้ง `VITE_LIFF_ID` และ `VITE_API_BASE_URL`
   - รัน `cd frontend && npm run deploy`

### วิธี Deploy อัตโนมัติผ่าน GitHub Actions

ตั้งค่าใน GitHub Repository → **Settings → Secrets and variables → Actions**:
- **Secrets:** `CLOUDFLARE_API_TOKEN`, `CLOUDFLARE_ACCOUNT_ID`
- **Variables (ไม่บังคับ):** `VITE_LIFF_ID`, `VITE_API_BASE_URL`

เมื่อตั้งครบแล้ว Workflow `.github/workflows/deploy-frontend.yml` จะ build และ deploy อัตโนมัติเมื่อ push การแก้ไขใน `frontend/` ขึ้น `main` (หรือกดรันมือผ่าน `workflow_dispatch`)

---

## 2. Backend (`backend/`) + OCR ภายใต้งบ $5/เดือน

- **Frontend:** Cloudflare Workers Free (`$0/เดือน`)
- **Backend Go API + PostgreSQL 16 (+ PaddleOCR):** รันด้วย `docker compose up -d --build` บน VPS 4 GB RAM (~`$4.5–$5/เดือน`) และเชื่อมออกอินเทอร์เน็ตด้วย **Cloudflare Tunnel (`cloudflared`, ฟรี)** เพื่อให้ได้ HTTPS สำหรับ LINE LIFF โดยไม่ต้องเปิด port บน VPS
- **AI ตรวจสลิป (Cloudflare Workers AI):** ตั้ง `CF_ACCOUNT_ID`, `CF_API_TOKEN` (สิทธิ์ `Workers AI: Read`) และ `CF_AI_MODEL=@cf/google/gemma-3-12b-it` ใน `.env` ของ `backend` — ใช้โควตาฟรี `10,000 Neurons/วัน` (~150–170 สลิป/วัน)
