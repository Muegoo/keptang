# keptang

> ชื่อมาจากคำว่า **เก็บตัง** — เก็บสลิปให้ แล้วเงินก็ถูกเก็บบันทึกไปด้วย

> Status: in active development — Phase 1 (บันทึกมือ + export, backend และ LIFF frontend) ใช้งานได้
> ส่วนสแกนสลิปยังไม่มี

ระบบบันทึกรายรับรายจ่ายที่ออกแบบมาให้คนที่ใช้จ่ายผ่านการโอนเงินเป็นหลัก
เป้าหมายปลายทางคือแชร์สลิปเข้าไปแล้วระบบอ่านยอดกับชื่อให้เอง

## สถานะฟีเจอร์

| ฟีเจอร์ | สถานะ |
|---|---|
| ล็อกอินด้วย LINE (ตรวจ ID token ฝั่ง server) | ✅ |
| หมวดหมู่ — ชุดตั้งต้น + เพิ่มเอง | ✅ |
| บันทึก / แก้ / ลบรายการ | ✅ |
| แก้หลายรายการพร้อมกัน | ✅ |
| export CSV และ Excel | ✅ |
| หน้าจอ LIFF | ✅ |
| สแกนสลิป | ⬜ ยังไม่เริ่ม |
| หนี้ / งบ / dashboard / เป้าหมาย | ⬜ ยังไม่เริ่ม |

## รันในเครื่อง

```sh
cp .env.example .env      # แล้วเติม LINE_CHANNEL_ID และ NEXT_PUBLIC_LIFF_ID
docker compose up --build
curl http://localhost:8080/healthz
curl http://localhost:3000
```

`NEXT_PUBLIC_LIFF_ID` ต้องเป็น LIFF ID จริงจาก LINE Developers Console ถึงจะล็อกอินผ่าน LIFF ได้
จริง — ดูขั้นตอนสร้าง LIFF app แบบละเอียดและวิธีทดสอบผ่าน ngrok ใน [`frontend/README.md`](frontend/README.md)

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

ทุกเส้นทางใต้ `/api` ต้องส่ง `Authorization: Bearer <LIFF ID token>`

| Method | Path | ทำอะไร |
|---|---|---|
| GET | `/healthz` | ตรวจว่าบริการยังอยู่ (ไม่ต้องล็อกอิน) |
| GET | `/api/me` | ข้อมูลผู้ใช้ปัจจุบัน |
| GET | `/api/categories` | รายการหมวดหมู่ |
| POST | `/api/categories` | สร้างหมวดหมู่ |
| GET | `/api/transactions` | รายการ (สูงสุด 200 รายการล่าสุด) รองรับ `?from=&to=` แบบ RFC3339 |
| POST | `/api/transactions` | บันทึกรายการ |
| GET | `/api/transactions/{id}` | รายการเดียวจาก id (ไม่ติดลิมิต 200 ของ list) |
| PUT | `/api/transactions/{id}` | แก้รายการ |
| DELETE | `/api/transactions/{id}` | ลบรายการ |
| PATCH | `/api/transactions/bulk` | แก้หลายรายการพร้อมกัน |
| GET | `/api/export` | ดาวน์โหลดไฟล์ `?format=csv` หรือ `?format=xlsx` |

**จำนวนเงินรับส่งเป็นข้อความเสมอ** เช่น `"250.50"` ไม่ใช่ตัวเลข
เพราะตัวเลขทศนิยมใน JSON ถูกอ่านเป็น float ซึ่งทำให้ค่าเพี้ยน
ภายในระบบเก็บเป็นจำนวนเต็มหน่วยสตางค์ตลอด

## หมายเหตุด้านความปลอดภัย

- `userId` ที่ client ส่งมาไม่เคยถูกเชื่อ — ตัวตนมาจาก LIFF ID token ที่ตรวจลายเซ็นแล้วเท่านั้น
- ทุก query กรองด้วย `user_id` เสมอ และมีเทสต์พิสูจน์ว่าอ่านหรือแก้ข้อมูลข้ามผู้ใช้ไม่ได้ รวมถึง `category_id` ที่ผูกกับรายการ — ต้องเป็นของผู้ใช้คนเดียวกันเสมอ ไม่ว่าจะสร้าง แก้ทีละรายการ หรือแก้หลายรายการพร้อมกัน
- การแก้หลายรายการเป็นแบบทั้งหมดหรือไม่ทำเลย มี id ของคนอื่นปนมาแม้ตัวเดียวก็ยกเลิกทั้งชุด
- `kind` ของหมวดหมู่ต้องตรงกับ `direction` ของรายการเสมอ บังคับที่ชั้น store ทุกเส้นทางที่เขียนข้อมูล
  (สร้าง / แก้ทีละรายการ / แก้หลายรายการ) ไม่ใช่แค่กรองตัวเลือกใน UI ซึ่งเลี่ยงได้
