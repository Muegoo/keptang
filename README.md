# keptang

> ชื่อมาจากคำว่า **เก็บตัง** — เก็บสลิปให้ แล้วเงินก็ถูกเก็บบันทึกไปด้วย

> Status: in active development — `frontend/` ใช้ UI หลักบน SvelteKit (ปัจจุบันแสดงข้อมูลตัวอย่างในหน่วยความจำเบราว์เซอร์ ยังไม่ต่อกับ `backend/` Go API) ส่วน Next.js frontend และงานออกแบบรุ่นก่อนหน้าถูกเก็บไว้ใน `archive/`

ระบบบันทึกรายรับรายจ่ายที่ออกแบบมาให้คนที่ใช้จ่ายผ่านการโอนเงินเป็นหลัก
UI หลักใน [`frontend/`](frontend/README.md) รองรับการทดลองอ่านสลิปผ่านตัวช่วย OCR ในเครื่อง (`cmd/slip-preview`) และบันทึกเป็นข้อมูลตัวอย่างในเบราว์เซอร์ ส่วน Go API ใน `backend/` พร้อมรองรับ LINE LIFF auth, บัญชี, รายการ และ export แล้ว

## รันในเครื่อง

### รัน UI หลัก (SvelteKit)

```sh
cd frontend
npm install
npm run dev
```

เปิดที่ `http://localhost:5173` ดูรายละเอียดการรันคู่กับตัวช่วยอ่านสลิป OCR ใน [`frontend/README.md`](frontend/README.md)

### รันทั้งชุดผ่าน Docker Compose

```sh
cp .env.example .env      # เติม LINE_CHANNEL_ID สำหรับ backend API
docker compose up --build
curl http://localhost:8080/healthz
curl http://localhost:3000
```

> งาน Next.js LIFF เดิมและไฟล์ออกแบบรุ่นก่อนหน้าเก็บไว้ใน `archive/` (ดูวิธีตั้งค่า LIFF เดิมได้ใน [`archive/frontend-nextjs/README.md`](archive/frontend-nextjs/README.md))

### Build กับ source ของ slip-reader ในเครื่อง

กำหนด `SLIP_READER_CONTEXT` เป็นโฟลเดอร์ source ของ slip-reader แล้ว build API ด้วย Compose overlay นี้
หลัง build ให้ recreate API container ด้วย overlay เดิมเพื่อให้ใช้ image ใหม่:

```sh
SLIP_READER_CONTEXT=../slip-reader docker compose -f docker-compose.yml -f docker-compose.local-slip-reader.yml build api
SLIP_READER_CONTEXT=../slip-reader docker compose -f docker-compose.yml -f docker-compose.local-slip-reader.yml up -d --no-deps api
```

## รันเทสต์

```sh
docker compose up -d db
cd backend
export TEST_DATABASE_URL='postgres://keptang:keptang@localhost:5432/keptang_test?sslmode=disable'
go test -p 1 ./...
```

เทสต์ที่ต้องใช้ฐานข้อมูลจะถูกข้ามถ้าไม่ได้ตั้ง `TEST_DATABASE_URL`

เทสต์ของ frontend: `cd frontend && npm test`

## ตั้ง rich menu ให้ LINE OA เปิดแอป

เมนูด้านล่างแชทของ LINE Official Account ที่กดแล้วเปิด LIFF ตั้งด้วยคำสั่ง `richmenu`
เป็นงานตั้งค่าครั้งเดียว ทำจากเครื่องของผู้ดูแล ไม่ใช่ endpoint ใน API

> **ใช้ channel คนละตัว**: `LINE_CHANNEL_ACCESS_TOKEN` มาจาก **Messaging API channel**
> (LINE Official Account) ส่วน `LINE_CHANNEL_ID` ที่เซิร์ฟเวอร์ใช้ตรวจ ID token มาจาก
> **LINE Login channel** — คนละ channel กัน สลับกันแล้วจะได้ error ว่า token ไม่ถูกต้อง

```sh
cd backend
export LINE_CHANNEL_ACCESS_TOKEN=...          # จาก Messaging API channel
export NEXT_PUBLIC_LIFF_ID=1234567890-AbCdEf  # หรือใส่ผ่าน -liff-id

# ปุ่มเดียวเต็มรูป เปิดหน้าแรกของแอป
go run ./cmd/richmenu create -image menu.png

# สามปุ่ม: รายการ / บันทึกใหม่ / หมวดหมู่ (เปิด LIFF คนละหน้า)
go run ./cmd/richmenu create -image menu.png -layout three

go run ./cmd/richmenu list                    # ดูเมนูที่มีอยู่
go run ./cmd/richmenu delete -id richmenu-xxx # ลบเมนูเก่า
```

ขนาดรูปมาตรฐานคือ `2500x1686` (เต็ม) หรือ `2500x843` (ครึ่ง) ปรับด้วย `-width`/`-height`
รองรับ `.png` และ `.jpg` เท่านั้น ส่วนกฎเรื่องขนาดและน้ำหนักไฟล์ปล่อยให้ LINE เป็นผู้ตรวจ
แล้วคำสั่งจะแสดงข้อความที่ LINE ตอบกลับมาตรง ๆ — จะได้ไม่มีกฎสองชุดที่เพี้ยนจากกัน

ถ้าอัปโหลดรูปไม่สำเร็จ คำสั่งจะลบเมนูเปล่าที่สร้างค้างไว้ให้เอง ไม่ทิ้งขยะกินโควตาของ OA

## API

ทุกเส้นทางใต้ `/api` ต้องส่ง `Authorization: Bearer <LIFF ID token>` รายละเอียด endpoint,
payload และข้อจำกัดอยู่ใน [`docs/api.md`](docs/api.md) จำนวนเงินรับส่งเป็นข้อความ เช่น `"250.50"`
และคำนวณด้วยจำนวนเต็มหน่วยสตางค์เพื่อรักษาความแม่นยำ

## บัญชีและยอดสุทธิ

กรอกยอดคงเหลือปัจจุบันเป็นยอดตั้งต้น รายการใหม่ที่ผูกกับบัญชีเงินสดหรือธนาคารจะปรับยอดบัญชี
โดยอัตโนมัติ ส่วนรายการเดิมที่ไม่มีบัญชีจะไม่ถูกผูกย้อนหลังหรือเปลี่ยนยอดให้เอง สินทรัพย์และหนี้สิน
ใช้มูลค่าที่ผู้ใช้บันทึก ไม่ได้อัปเดตราคาตลาดอัตโนมัติ และมูลค่าสินทรัพย์สุทธิคำนวณจากสินทรัพย์
ลบหนี้สิน

## หมายเหตุด้านความปลอดภัย

- `userId` ที่ client ส่งมาไม่เคยถูกเชื่อ — ตัวตนมาจาก LIFF ID token ที่ตรวจลายเซ็นแล้วเท่านั้น
- ทุก query กรองด้วย `user_id` เสมอ และมีเทสต์พิสูจน์ว่าอ่านหรือแก้ข้อมูลข้ามผู้ใช้ไม่ได้ รวมถึง `category_id` ที่ผูกกับรายการ — ต้องเป็นของผู้ใช้คนเดียวกันเสมอ ไม่ว่าจะสร้าง แก้ทีละรายการ หรือแก้หลายรายการพร้อมกัน
- การแก้หลายรายการเป็นแบบทั้งหมดหรือไม่ทำเลย มี id ของคนอื่นปนมาแม้ตัวเดียวก็ยกเลิกทั้งชุด
- `kind` ของหมวดหมู่ต้องตรงกับ `direction` ของรายการเสมอ บังคับที่ชั้น store ทุกเส้นทางที่เขียนข้อมูล
  (สร้าง / แก้ทีละรายการ / แก้หลายรายการ) ไม่ใช่แค่กรองตัวเลือกใน UI ซึ่งเลี่ยงได้
