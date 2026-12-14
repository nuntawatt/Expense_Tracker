# Frontend API Guide (`curl`)

คู่มือทดสอบและเชื่อมต่อ API สำหรับทีม Frontend

- **Base URL:** `http://localhost:8080/api/v1`
- **Auth Header:** `Authorization: Bearer <token>` (ยกเว้น `/health`, `/signup`, `/signin`)
- **Format:** `application/json` (ยกเว้นอัปโหลดไฟล์ใช้ `multipart/form-data` field ชื่อ `file`)

## Quick Start

```bash
export BASE_URL="http://localhost:8080"

# 1. เช็คเซิร์ฟเวอร์
curl -s "$BASE_URL/health"
# -> {"status":"ok"}

# 2. เข้าสู่ระบบแล้วนำ data.token มาตั้งค่า
export TOKEN="<paste_token_here>"
```

## 1. Auth

> เงื่อนไข `signup`: `username` เป็นอังกฤษ/ตัวเลข 3–20 ตัว, `password` ≥ 8 ตัว มีตัวพิมพ์ใหญ่ + ตัวพิมพ์เล็ก + ตัวเลข (`signup` คืน `token` ให้ใช้ได้ทันทีเหมือน `signin`)

```bash
# สมัครสมาชิก
curl -s -X POST "$BASE_URL/api/v1/signup" \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser01","email":"test@example.com","password":"Password123","confirm_password":"Password123"}'

# เข้าสู่ระบบ
curl -s -X POST "$BASE_URL/api/v1/signin" \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"Password123"}'
```

<details>
<summary>ตัวอย่าง Response (<code>signup</code> / <code>signin</code>)</summary>

```json
{
  "message": "signin success",
  "data": {
    "user": {
      "id": "...",
      "name": "testuser01",
      "email": "test@example.com",
      "profile_url": "https://...",
      "role": "user"
    },
    "token": "eyJhbGciOi..."
  }
}
```

</details>

## 2. User

```bash
# ดูโปรไฟล์
curl -s "$BASE_URL/api/v1/profile" \
  -H "Authorization: Bearer $TOKEN"

# แก้ไขโปรไฟล์ (name: 3–100 ตัว)
curl -s -X PUT "$BASE_URL/api/v1/profile" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name":"New Name","profile_url":"https://example.com/avatar.png"}'

# ลบผู้ใช้ (เฉพาะ admin, user ทั่วไปได้ 403)
curl -s -X DELETE "$BASE_URL/api/v1/users/<user_id>" \
  -H "Authorization: Bearer $TOKEN"
```

## 3. Categories

> `name`: 2–100 ตัว, `type`: `"income"` หรือ `"expense"` (ลบไม่ได้ถ้ามีธุรกรรมใช้งานอยู่ จะได้ `409`)

```bash
# ดูทั้งหมด
curl -s "$BASE_URL/api/v1/categories" \
  -H "Authorization: Bearer $TOKEN"

# สร้างหมวดหมู่
curl -s -X POST "$BASE_URL/api/v1/categories" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name":"อาหาร","type":"expense"}'

# แก้ไขชื่อหมวดหมู่
curl -s -X PUT "$BASE_URL/api/v1/categories/<category_id>" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name":"อาหารและเครื่องดื่ม"}'

# ลบหมวดหมู่
curl -s -X DELETE "$BASE_URL/api/v1/categories/<category_id>" \
  -H "Authorization: Bearer $TOKEN"
```

## 4. Speech-to-Text (`POST /api/v1/speech-to-text`)

ถอดเสียงเป็นข้อความ (รองรับ `.mp3 .wav .m4a .mp4 .mpeg .mpga .webm .ogg .flac`, ไม่เกิน **25 MB**)

```bash
curl -s -X POST "$BASE_URL/api/v1/speech-to-text" \
  -H "Authorization: Bearer $TOKEN" \
  -F "file=@/path/to/voice.m4a"
```

```json
{
  "message": "speech transcribed successfully",
  "data": {
    "text": "จ่ายค่ากาแฟ 60 บาท",
    "language": "th",
    "language_probability": 0.98
  }
}
```

## 5. Extract Transaction (`POST /api/v1/transaction`)

สกัดยอดเงิน ประเภท และวันเวลาจากข้อความ (`text`: 1–10,000 ตัว — นำ `data.text` จากข้อ 4 มาใช้ต่อได้)

```bash
curl -s -X POST "$BASE_URL/api/v1/transaction" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"text":"จ่ายค่ากาแฟ 60 บาท"}'
```

```json
{
  "message": "transaction extraction success",
  "data": {
    "amount": "60.00",
    "transaction_type": "EXPENSE",
    "transaction_datetime": "2026-12-14T14:00:00",
    "description": "จ่ายค่ากาแฟ 60 บาท"
  }
}
```

## 6. Slip OCR (`POST /api/v1/slip`, `GET /api/v1/slip/:id`)

อัปโหลดสลิปเพื่ออ่านข้อมูลด้วย OCR (รองรับ `.jpg .jpeg .png .webp`, ไม่เกิน **10 MB**)

```bash
# อัปโหลดและอ่านสลิป (ถ้าส่ง .webp แล้วเจอ 415 ให้ต่อท้าย ;type=image/webp)
curl -s -X POST "$BASE_URL/api/v1/slip" \
  -H "Authorization: Bearer $TOKEN" \
  -F "file=@/path/to/slip.jpg"

# ดึงข้อมูลสลิปพร้อม image_url (presigned URL อายุ 1 ชั่วโมง)
curl -s "$BASE_URL/api/v1/slip/<slip_id>" \
  -H "Authorization: Bearer $TOKEN"
```

<details>
<summary>ตัวอย่าง Response ของ Slip</summary>

`POST /slip` (หาก OCR ล้มเหลว จะยังได้ HTTP `200` โดยมี `"ocr_status": "failed"` และ `"review_required": true`):

```json
{
  "message": "slip parsed successfully",
  "data": {
    "slip_id": "d3450fff-7381-4291-9098-c9dff81de2fc",
    "status": "pending",
    "ocr_status": "completed",
    "review_required": true,
    "message": "Slip requires user review",
    "amount": "2000",
    "transaction_datetime": "2026-11-22T15:53:00+07:00"
  }
}
```

`GET /slip/:id`:

```json
{
  "data": {
    "id": "d3450fff-7381-4291-9098-c9dff81de2fc",
    "status": "pending",
    "ocr_status": "completed",
    "image_url": "http://localhost:9000/...",
    "created_at": "2026-12-14T11:59:00Z"
  }
}
```

</details>

## Error Codes

| Status | ตัวอย่าง | สาเหตุ |
|---|---|---|
| `400` | `{"error": "..."}` | request หรือไฟล์ไม่ถูกต้อง |
| `401` | `{"message": "unauthorized"}` | ไม่มี token หรือ token หมดอายุ/ไม่ถูกต้อง |
| `403` | `{"error": "forbidden"}` | ไม่มีสิทธิ์เข้าถึง |
| `404` | `{"error": "... not found"}` | ไม่พบข้อมูล |
| `409` | `{"error": "email already exists"}` | ข้อมูลซ้ำหรือหมวดหมู่ถูกใช้งานอยู่ |
| `413` | `{"error": "... exceeds ..."}` | ไฟล์ใหญ่เกินกำหนด |
| `415` | `{"error": "unsupported ... format"}` | ประเภทไฟล์ไม่รองรับ |
| `422` | `{"error": "validation failed", "details": [...]}` | field ไม่ผ่านเงื่อนไข |
| `502` | `{"error": "AI service unavailable"}` | `ai-service` ไม่พร้อมใช้งาน |
