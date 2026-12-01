# keptang frontend

> Status: in active development — frontend ใช้ API ของ `keptang/backend` สำหรับบัญชี รายการ และภาพรวมการเงิน

เว็บแอป Next.js ที่รันเป็น LIFF (LINE Front-end Framework) ให้ผู้ใช้จัดการบัญชีและหมวดหมู่
บันทึก/แก้/ลบรายรับ รายจ่าย และการโอน พร้อมดูภาพรวมสินทรัพย์สุทธิ คิวภาพสลิปมีไว้ดูตัวอย่าง
ในเครื่องและกรอกข้อมูลด้วยตนเองเท่านั้น — ไม่มี OCR และไม่มีการอัปโหลดหรือจัดเก็บภาพ

## สร้าง LIFF app ใน LINE Developers Console

ถ้ายังไม่มี LIFF app ต้องสร้างก่อนถึงจะทดสอบล็อกอินจริงได้ (ขั้นตอนนี้ทำครั้งเดียว):

1. เปิด [LINE Developers Console](https://developers.line.biz/console/) แล้วสร้าง **Provider** ใหม่
   (หรือใช้ตัวที่มีอยู่แล้ว)
2. ในหน้า Provider กด **Create a new channel** เลือก **LINE Login**
3. กรอกข้อมูล channel ตามที่ระบบถาม (ชื่อ, หมวดหมู่, ฯลฯ) — Channel ID ที่ได้ตรงนี้คือค่าที่
   backend ใช้เป็น `LINE_CHANNEL_ID`
4. เข้าไปที่ channel ที่สร้าง แล้วเปิดแท็บ **LIFF** กด **Add**
5. ตั้งค่า:
   - **Size**: `full` หรือ `tall` (แนะนำ `full` เพราะแอปนี้มีหลายหน้า)
   - **Endpoint URL**: URL ของเว็บที่เปิดออกอินเทอร์เน็ตได้ (ดูหัวข้อ ngrok ด้านล่าง — ตอนสร้างครั้งแรก
     ใส่ placeholder ไปก่อนแล้วค่อยแก้ทีหลังได้)
   - **Scope**: เลือก `profile` และ `openid` อย่างน้อย
6. บันทึกแล้วคัดลอก **LIFF ID** ที่ได้ (รูปแบบ `1234567890-AbCdEfGh`) — นี่คือค่าที่ frontend ใช้เป็น
   `NEXT_PUBLIC_LIFF_ID`

## ตั้งค่า

```sh
cp .env.example .env.local
```

แก้ `.env.local`:

```
NEXT_PUBLIC_LIFF_ID=<LIFF ID จากขั้นตอนด้านบน>
NEXT_PUBLIC_API_BASE_URL=http://localhost:8080
```

ถ้ารันผ่าน `docker compose up` จาก root ของ `keptang/` แทน ให้ตั้งค่าเดียวกันนี้ใน `keptang/.env`
ที่ root ด้วย (`NEXT_PUBLIC_LIFF_ID`, `NEXT_PUBLIC_API_BASE_URL`) — Next.js ฝังตัวแปรพวกนี้ลง
client bundle ตอน build เท่านั้น ไม่ใช่ตอน container รัน จึงต้องส่งผ่าน Docker build arg ที่อ่านจาก
`.env` ที่ root ไม่ใช่ `.env.local` (ดู `docker-compose.yml`)

## รันในเครื่องนอก Docker

```sh
npm install
npm run dev
```

เปิด `http://localhost:3000` ได้ แต่ `liff.login()`/`liff.getIDToken()` จะไม่ทำงานสมบูรณ์
เพราะ LIFF ต้องเปิดผ่าน LIFF URL จริง (ดูหัวข้อถัดไป)

## ทดสอบ login flow จริงผ่าน ngrok

LIFF ทำงานเต็มรูปแบบได้เฉพาะตอนเปิดผ่าน `https://liff.line.me/{liffId}` เท่านั้น ไม่ว่าจะเปิดใน
แอป LINE หรือเบราว์เซอร์ปกติก็ตาม ต้อง tunnel เครื่องออกอินเทอร์เน็ตก่อน:

```sh
# เทอร์มินัลแยก ให้ backend กับ frontend รันอยู่แล้ว (docker compose up -d --build)
ngrok http 3000
```

เอา URL ที่ ngrok ให้มา (เช่น `https://abcd1234.ngrok-free.app`) ไปตั้งเป็น **Endpoint URL** ของ
LIFF app ใน LINE Developers Console (แก้ทุกครั้งที่ ngrok URL เปลี่ยน — ฟรีแพลนของ ngrok ได้ URL
ใหม่ทุกครั้งที่รันใหม่) แล้วเปิด `https://liff.line.me/{liffId}` ในแอป LINE บนมือถือ

> **หมายเหตุ**: backend ต้องเข้าถึงได้จากอินเทอร์เน็ตด้วยถ้าจะทดสอบจากมือถือจริง (ไม่ใช่แค่
> `localhost:8080`) — ถ้า `NEXT_PUBLIC_API_BASE_URL` ยังชี้ไป `localhost` เบราว์เซอร์บนมือถือจะต่อ
> ไม่ติด ต้อง tunnel backend ด้วยอีก URL หนึ่งแล้วอัปเดตค่านี้ (แล้ว rebuild image ใหม่เพราะเป็น
> ค่าที่ถูกฝังตอน build) หรือใช้ ngrok ตัวเดียวกันแบบ multi-tunnel

## รันเทสต์

```sh
npm test
```

เทสต์อัตโนมัติครอบคลุมการคำนวณเงินแบบ satang, API wrappers, LIFF, การตรวจรายการแบบ batch
และพฤติกรรมคิวตรวจสลิป ส่วน layout และ flow ข้ามหน้าจอควรตรวจในเบราว์เซอร์/มือถือด้วย

## หน้าจอ

| Path | ทำอะไร |
|---|---|
| `/` | ภาพรวมยอดสินทรัพย์ หนี้สิน มูลค่าสุทธิ ประวัติที่บันทึกจริง เป้าหมาย และรายการล่าสุด |
| `/transactions` | ค้นหาและกรองรายรับ รายจ่าย และโอน; filter วันที่, แก้หลายรายการ, ลบ และ export CSV/Excel; แสดงสูงสุด 200 รายการต่อครั้ง |
| `/transactions/new` | เพิ่มรายการด้วยตนเองหรือแนบภาพไว้ดูตัวอย่าง; ตรวจและบันทึกหลายรายการแบบ atomic batch |
| `/transactions/{id}/edit` | แก้รายการโดยคงบัญชีและสถานะการผูกบัญชีเดิม |
| `/savings` | เพิ่ม แก้ไข และลบบัญชีเงินสด ธนาคาร หุ้น กองทุน ทองคำ สินทรัพย์อื่น และหนี้สิน |
| `/settings` | ซ่อนยอด ตั้งค่าทศนิยม เป้าหมาย และจัดการความจำหมวดหมู่; ลิงก์ไปหน้าหมวดหมู่ |
| `/categories` | ดูและเพิ่มหมวดหมู่รายรับ/รายจ่าย |

ยอดบัญชีเป็นมูลค่าปัจจุบันที่ผู้ใช้กรอกเอง รายการใหม่ที่ผูกบัญชีเงินสดหรือธนาคารจะปรับยอดนั้น
ส่วนรายการเก่าที่ไม่ผูกบัญชีคงเป็นข้อมูลบันทึกบัญชีและไม่ถูกผูกหรือปรับยอดย้อนหลัง การโอนย้ายยอด
ระหว่างบัญชีไม่ถือเป็นรายรับหรือรายจ่าย ภาพสลิปเก็บเป็น preview ชั่วคราวในหน้าเว็บเท่านั้น

## สถาปัตยกรรม

เบราว์เซอร์เรียก Go API ของ `keptang/backend` ตรง ๆ ข้าม origin ด้วย
`Authorization: Bearer <LIFF ID token>` ไม่มี Next.js server proxy คั่นกลาง — ไม่มี
state-management library (Redux/React Query ฯลฯ) ใช้ `useState`/`useEffect` ธรรมดา เพราะแอปมี
ไม่กี่หน้าและ mutation ไม่ซับซ้อน สัญญา API ฉบับเต็มอยู่ที่ [`../docs/api.md`](../docs/api.md)

`userId`/`user_id` ไม่มีทางเข้ามาในโค้ด frontend เลย — ตัวตนมาจาก LIFF ID token ที่ backend
ตรวจลายเซ็นแล้วเท่านั้น ตรงกับที่ backend เขียนไว้ว่าห้ามเชื่อ client
