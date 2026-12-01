# keptang API

API ทุกเส้นทางใต้ `/api/` ต้องส่ง `Authorization: Bearer <LIFF ID token>` ตาม middleware ของ LINE LIFF และข้อมูลทุกชุดผูกกับผู้ใช้ที่ยืนยันตัวตนแล้ว จำนวนเงินส่งเป็น JSON string หน่วยบาท เช่น `"250.50"`; ห้ามส่งเป็น JSON number เพื่อหลีกเลี่ยงความคลาดเคลื่อนจาก float

Write endpoints รับ JSON object เดียวและปฏิเสธ JSON ต่อท้าย body เดียวกัน จำกัด body ทั่วไปที่ 64 KiB และ batch ที่ 1 MiB; batch ต้องมี 1 ถึง 30 รายการ

## บัญชีและยอดเงิน

`GET /api/accounts` ตอบ `{ "accounts": Account[] }` และ `POST /api/accounts` ตอบ `201 Account` โดยรับ `{ "name": "เงินสด", "kind": "cash", "balance": "125.50" }` ชนิดบัญชีที่รับได้คือ `cash`, `bank`, `stocks`, `funds`, `gold`, `other`, `debt` ชื่อจำเป็นและยาวไม่เกิน 80 ตัวอักษร ยอดตั้งต้นต้องไม่ติดลบ แต่ละยอดและผลรวมของสินทรัพย์ทั้งหมดกับหนี้สินทั้งหมดจำกัดที่ 9,007,199,254,740,991 สตางค์

`PUT /api/accounts/{id}` รับ body แบบเดียวกับการสร้างและตอบ `200 Account`; `DELETE /api/accounts/{id}` ตอบ `204` เมื่อสำเร็จ การลบบัญชีที่รายการอ้างถึงตอบ `409` และการเปลี่ยนบัญชีเงินสดหรือธนาคารที่มีรายการอ้างอิงให้เป็นชนิดอื่นตอบ `409` การเพิ่ม แก้ หรือลบบัญชีที่เปลี่ยนมูลค่าสุทธิจะเพิ่มเหตุการณ์ลงประวัติ ณ เวลาที่บันทึก โดยไม่ลบประวัติเดิม

`Account` คือ `{ "id": "uuid", "name": "เงินสด", "kind": "cash", "balance": "125.50" }` รายการที่ผูกบัญชีได้ใช้ได้เฉพาะบัญชี `cash` หรือ `bank` บัญชีต้องเป็นของผู้ใช้คนเดียวกับรายการ

## รายการและการโอน

`POST /api/transactions` สร้างรายการและตอบ `201 Transaction`; `GET /api/transactions` ตอบ `{ "transactions": Transaction[] }`; `GET /api/transactions/{id}` อ่านรายการ; `PUT /api/transactions/{id}` แก้รายการ; `DELETE /api/transactions/{id}` ลบรายการ `PUT` ที่ไม่ส่ง `source` จะคงค่าเดิมไว้

ตัวอย่าง body:

```json
{
  "occurred_at": "2026-10-25T10:30:00+07:00",
  "amount": "250.50",
  "direction": "expense",
  "category_id": null,
  "account_id": null,
  "counterparty_name": "ร้านอาหาร",
  "note": "มื้อกลางวัน",
  "source": "manual"
}
```

`direction` รับ `income`, `expense` หรือ `transfer`; `amount` ต้องมากกว่าศูนย์และไม่เกินขอบเขตที่ปลอดภัย `source` รับ `manual` หรือ `document` และค่าเริ่มต้นคือ `manual` รายรับและรายจ่ายอาจไม่ผูกบัญชีเพื่อรองรับรายการเดิม แต่รายการที่ไม่ผูกบัญชีไม่มีผลต่อยอดบัญชีหรือมูลค่าสุทธิ หมวดหมู่ต้องเป็นของผู้ใช้และชนิดต้องตรงกับทิศทางรายการ

รายการโอนต้องส่ง `account_id` และ `to_account_id` ซึ่งเป็นบัญชีเงินสดหรือธนาคารของผู้ใช้เดียวกันและต้องเป็นคนละบัญชี ห้ามส่ง `category_id` หรือ `remember_category` รายการรายรับ/รายจ่ายห้ามส่ง `to_account_id` การโอนย้ายยอดทั้งสองบัญชีใน transaction เดียวและไม่เปลี่ยนมูลค่าสุทธิ Export แสดงประเภทเป็น “โอนเงิน”

การสร้าง แก้ และลบรายการจะปรับยอดบัญชีและบันทึกเหตุการณ์มูลค่าสุทธิแบบ atomic ยอดสุดท้ายของทุกบัญชีต้องอยู่ระหว่างศูนย์กับขอบเขตที่ปลอดภัย การแก้รายการคำนวณผลต่างสุทธิจากค่าเดิมไปค่าใหม่ก่อนตรวจยอด จึงไม่ปฏิเสธการแก้บันทึกเพียงเพราะการย้อนยอดชั่วคราว การลบรายรับที่ทำให้บัญชีติดลบตอบ `409` และ rollback ทั้งหมด

## บันทึกหลายรายการจากร่าง

`POST /api/transactions/batch` รับ `{ "transactions": TransactionInput[] }` จำนวน 1 ถึง 30 รายการ และตอบ `201 { "transactions": Transaction[] }` ทั้งชุดบันทึกหรือ rollback ทั้งหมด รวมถึงการปรับยอดบัญชีและการจำกฎหมวดหมู่ แต่ละร่างตรวจยอดต่อจากผลของรายการก่อนหน้าในลำดับ array หากร่างใดไม่ผ่านจะไม่บันทึกรายการ ยอด หรือกฎใด ๆ

รายการใน batch ใช้ฟิลด์ transaction เดียวกับ POST ปกติ และเพิ่ม `remember_category: true|false` ได้ ฟิลด์นี้ใช้กับ POST/PUT รายการเดียวได้ด้วย และการบันทึกรายการกับกฎอยู่ใน transaction เดียวกัน เมื่อเป็น `true` ต้องเป็นรายรับหรือรายจ่าย มีชื่อคู่ค้าที่ไม่ว่างหลัง normalize และมีหมวดหมู่ที่เป็นของผู้ใช้และชนิดตรงกัน การจำกฎจะเพิ่มหรือแทนกฎของชื่อคู่ค้าแบบ normalize แล้วและทิศทางเดียวกัน กฎที่เรียนรู้จากรายการหลังสุดเป็นค่าปัจจุบัน

ระบบไม่มี OCR, อัปโหลดหรือจัดเก็บไฟล์ และไม่มีการเชื่อมต่อผู้ให้บริการการเงิน ค่า `source: "document"` ใช้ติดป้ายรายการที่ผู้ใช้ตรวจและส่งเข้ามาเองเท่านั้น

## การตั้งค่า

`GET /api/settings` ตอบ `{ "hide_balances": false, "show_decimals": true, "goal": "0.00" }` เมื่อยังไม่มีข้อมูลตั้งค่า `PUT /api/settings` เป็น full replacement และต้องส่งทั้งสามฟิลด์:

```json
{ "hide_balances": true, "show_decimals": false, "goal": "1000000.00" }
```

`goal` เป็นจำนวนบาทไม่ติดลบและมีขอบเขตเดียวกับยอดบัญชี

## กฎจำหมวดหมู่

`GET /api/category-rules` ตอบ `{ "rules": Rule[] }`; `POST /api/category-rules` สร้างและตอบ `201 Rule`; `PUT /api/category-rules/{id}` แก้และตอบ `200 Rule`; `DELETE /api/category-rules/{id}` ตอบ `204` กฎมีรูปแบบ `{ "id": "uuid", "counterparty_name": "ร้านอาหาร", "direction": "expense", "category_id": "uuid" }` body สำหรับสร้างหรือแก้ส่ง `counterparty_name`, `direction`, `category_id` โดยไม่ต้องส่ง `id`

ชื่อคู่ค้าถูก normalize เป็น Unicode NFC, trim และยุบ whitespace ต่อเนื่องเป็นช่องว่างเดียว ส่วน key เปรียบเทียบไม่แยกตัวพิมพ์ใหญ่เล็ก ชื่อแสดงผลยาวไม่เกิน 80 rune คู่ `ชื่อที่ normalize แล้ว + direction` ต้องไม่ซ้ำภายในผู้ใช้ กฎต้องอ้างถึงหมวดหมู่ของผู้ใช้และชนิดต้องตรงกับ direction การสร้างซ้ำตอบ `409`; id ที่ไม่มีหรือเป็นของผู้ใช้อื่นตอบ `404`

## ภาพรวมและประวัติ

`GET /api/overview?months=3|6|12` ตอบข้อมูลบัญชี การตั้งค่า และสรุปรายเดือนจาก PostgreSQL read-only repeatable-read snapshot เดียว หากไม่ระบุ `months` ใช้ 6 เดือน:

```json
{
  "assets": "462650.00",
  "liabilities": "220000.00",
  "net_worth": "242650.00",
  "monthly_change": null,
  "income": "46850.00",
  "expense": "925.00",
  "goal": "1000000.00",
  "history": [{ "month": "2026-10", "net_worth": "242650.00" }],
  "preferences": { "hide_balances": false, "show_decimals": true }
}
```

ยอดและผลรวมเป็น string หน่วยบาท มีทศนิยมสองตำแหน่ง ค่า `income` และ `expense` รวมรายการเดือนปัจจุบันตาม `occurred_at` ใน timezone ของผู้ใช้ รวมรายการเดิมที่ไม่ผูกบัญชี และไม่รวมรายการโอน ประวัติใช้เวลา `recorded_at` ตาม timezone ของผู้ใช้และบันทึกผลเปลี่ยนแปลงจากการแก้บัญชีหรือรายการ ณ เวลาที่แก้ ไม่ย้อนเหตุการณ์ไปตาม `occurred_at` แสดงเดือนตั้งแต่มีเหตุการณ์จริงครั้งแรกภายในช่วงที่ร้องขอจนถึงเดือนปัจจุบัน โดย carry-forward ยอดจากเหตุการณ์ก่อนช่วงได้ และไม่สร้างยอดย้อนหลังเดือนก่อนมีเหตุการณ์ ค่า `monthly_change` เป็นการเปลี่ยนจากยอดสิ้นเดือนก่อนหน้า หากไม่มีเหตุการณ์ก่อนเริ่มเดือนปัจจุบันจะเป็น `null`

## Endpoints เดิมที่ยังรองรับ

`GET /healthz` ไม่ต้องยืนยันตัวตนและตอบข้อความ `ok` ส่วน `GET /api/me` ต้องใช้ LIFF ID token และตอบ `{ "display_name": "ชื่อที่แสดง", "timezone": "Asia/Bangkok" }`

`GET /api/transactions` ตอบรายการล่าสุดไม่เกิน 200 รายการ เรียงตาม `occurred_at` ล่าสุดก่อน รองรับ query `from` และ `to` แบบ RFC3339: `from` รวมเวลาที่ระบุขึ้นไป (`occurred_at >= from`) และ `to` รวมเวลาที่ระบุลงมา (`occurred_at <= to`) ส่วน `GET /api/transactions/{id}` อ่านรายการจาก id โดยตรงและไม่ติดเพดาน 200

`GET /api/categories` ตอบ `{ "categories": Category[] }`; `POST /api/categories` รับ `{ "name": "อาหาร", "kind": "expense" }` และตอบ `201 { "id": "uuid", "name": "อาหาร", "kind": "expense" }` โดย `kind` รับ `income` หรือ `expense`

`PATCH /api/transactions/bulk` รับ `{ "ids": ["uuid"], "set": { "category_id": null, "note": "ข้อความ" } }` โดย `set` ต้องมี `category_id` (UUID หรือ `null` เพื่อล้างหมวดหมู่) และ/หรือ `note`; ตอบ `200 { "updated": 1 }` การแก้เป็น atomic ทั้งชุด ตรวจ ownership และชนิดหมวดหมู่ก่อน commit; id ซ้ำใน `ids` ถูกนับครั้งเดียว และหากมีรายการที่ไม่มีอยู่หรือไม่ใช่ของผู้ใช้จะ rollback ทั้งชุด

`GET /api/export?format=csv|xlsx` ใช้ query `from`/`to` แบบเดียวกับรายการและต้องมี LIFF ID token เช่นกัน ตอบเป็นไฟล์พร้อม `Content-Disposition: attachment; filename="keptang-YYYY-MM-DD.csv"` หรือ `.xlsx` ตามรูปแบบที่ขอ

## รหัสสถานะและข้อผิดพลาด

ข้อผิดพลาดจาก handler ตอบ `{ "error": "ข้อความ" }` โดยทั่วไป `400` หมายถึง JSON หรือค่าที่ไม่ถูกต้อง, `401` หมายถึงไม่มีผู้ใช้ที่ยืนยันตัวตน, `404` หมายถึง resource ไม่มีหรือเป็นของผู้ใช้อื่น, `409` หมายถึงยอดเงินไม่พอ ยอดรวมหรือ overflow เกินขอบเขต บัญชียังถูกอ้างถึง การเปลี่ยนชนิดบัญชีที่มีรายการอ้างถึง หรือกฎซ้ำ และ `500` หมายถึงความผิดพลาดภายในระบบ การปฏิเสธจาก auth middleware (เช่น token ขาดหรือใช้ไม่ได้) อาจตอบ `401` เป็นข้อความ `text/plain` แทน JSON

API เดิมสำหรับ `GET/POST /api/categories`, `PATCH /api/transactions/bulk` และ `GET /api/export?format=csv|xlsx` ยังคงใช้งานได้ การแก้แบบ bulk ยังคง atomic และตรวจ ownership กับชนิดหมวดหมู่ภายใน transaction
