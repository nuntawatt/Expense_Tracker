# Frontend API Testing Guide (`curl`)

คู่มือสำหรับทดสอบ API ของ Expense Tracker Backend ด้วย `curl`

## ตั้งค่าตัวแปรเริ่มต้น

```bash
export BASE_URL="http://localhost:8080"
```

---

## 1. Health Check

```bash
curl -s "$BASE_URL/health"
```

```json
{"status":"ok"}
```

---

## 2. Auth

### สมัครสมาชิก (`POST /api/v1/signup`)

- `username`: ตัวอักษรภาษาอังกฤษหรือตัวเลข 3–20 ตัว (`alphanum`)
- `password`: อย่างน้อย 8 ตัว ต้องมีทั้งตัวพิมพ์ใหญ่ ตัวพิมพ์เล็ก และตัวเลข

```bash
curl -s -X POST "$BASE_URL/api/v1/signup" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser01",
    "email": "test@example.com",
    "password": "Password123",
    "confirm_password": "Password123"
  }'
```

### เข้าสู่ระบบ (`POST /api/v1/signin`)

```bash
curl -s -X POST "$BASE_URL/api/v1/signin" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "Password123"
  }'
```

นำ `data.token` มาเก็บในตัวแปรสำหรับเรียก endpoint ที่ต้องใช้ JWT:

```bash
export TOKEN="<paste_token_here>"
```

---

## 3. User

### ดูโปรไฟล์ (`GET /api/v1/profile`)

```bash
curl -s "$BASE_URL/api/v1/profile" \
  -H "Authorization: Bearer $TOKEN"
```

### แก้ไขโปรไฟล์ (`PUT /api/v1/profile`)

- `name`: 3–100 ตัวอักษร

```bash
curl -s -X PUT "$BASE_URL/api/v1/profile" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "New Name",
    "profile_url": "https://example.com/avatar.png"
  }'
```

### ลบผู้ใช้ (`DELETE /api/v1/users/:id`)

> เฉพาะผู้ใช้ที่มี role `admin` (ผู้ใช้ทั่วไปจะได้ `403 forbidden`)

```bash
curl -s -X DELETE "$BASE_URL/api/v1/users/<user_id>" \
  -H "Authorization: Bearer $TOKEN"
```

---

## 4. Categories

- `name`: 2–100 ตัวอักษร
- `type`: `income` หรือ `expense`

### ดูหมวดหมู่ทั้งหมด (`GET /api/v1/categories`)

```bash
curl -s "$BASE_URL/api/v1/categories" \
  -H "Authorization: Bearer $TOKEN"
```

### สร้างหมวดหมู่ (`POST /api/v1/categories`)

```bash
curl -s -X POST "$BASE_URL/api/v1/categories" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "อาหาร",
    "type": "expense"
  }'
```

### แก้ไขหมวดหมู่ (`PUT /api/v1/categories/:id`)

```bash
curl -s -X PUT "$BASE_URL/api/v1/categories/<category_id>" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "อาหารและเครื่องดื่ม"
  }'
```

### ลบหมวดหมู่ (`DELETE /api/v1/categories/:id`)

```bash
curl -s -X DELETE "$BASE_URL/api/v1/categories/<category_id>" \
  -H "Authorization: Bearer $TOKEN"
```

---

## 5. Speech-to-Text (`POST /api/v1/speech-to-text`)

- Content-Type: `multipart/form-data`, field: `file`
- นามสกุลที่รองรับ: `.mp3`, `.wav`, `.m4a`, `.mp4`, `.mpeg`, `.mpga`, `.webm`, `.ogg`, `.flac` (ไม่เกิน 25 MB)

```bash
curl -s -X POST "$BASE_URL/api/v1/speech-to-text" \
  -H "Authorization: Bearer $TOKEN" \
  -F "file=@/path/to/voice.m4a"
```

ตัวอย่าง response:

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

---

## 6. Transaction Extraction (`POST /api/v1/transaction`)

- `text`: 1–10,000 ตัวอักษร (นำ `data.text` จาก `/speech-to-text` มาส่งต่อได้)

```bash
curl -s -X POST "$BASE_URL/api/v1/transaction" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "text": "จ่ายค่ากาแฟ 60 บาท"
  }'
```

ตัวอย่าง response:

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

---

## 7. Slip

### อัปโหลดและอ่านสลิป (`POST /api/v1/slip`)

- Content-Type: `multipart/form-data`, field: `file`
- นามสกุลที่รองรับ: `.jpg`, `.jpeg`, `.png`, `.webp` (ไม่เกิน 10 MB)

```bash
curl -s -X POST "$BASE_URL/api/v1/slip" \
  -H "Authorization: Bearer $TOKEN" \
  -F "file=@/path/to/slip.jpg"
```

> หากส่งไฟล์ `.webp` แล้วเจอ `415` ให้ระบุ MIME type เพิ่มด้วย `-F "file=@/path/to/slip.webp;type=image/webp"`

ตัวอย่าง response:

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

> หาก OCR ล้มเหลว จะยังได้ HTTP `200` โดยมี `"ocr_status": "failed"` และ `"review_required": true`

### ดึงข้อมูลสลิปและลิงก์รูปภาพ (`GET /api/v1/slip/:id`)

```bash
curl -s "$BASE_URL/api/v1/slip/<slip_id>" \
  -H "Authorization: Bearer $TOKEN"
```

ตัวอย่าง response (`image_url` เป็น presigned URL มีอายุ 1 ชั่วโมง):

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

---

## Error Responses

| Status | รูปแบบตัวอย่าง | ความหมาย |
|---|---|---|
| `400` | `{"error": "invalid request body"}` | ข้อมูล/ไฟล์ไม่ถูกต้อง |
| `401` | `{"message": "unauthorized"}` / `{"error": "..."}` | ไม่มี token หรือ token ไม่ถูกต้อง |
| `403` | `{"error": "forbidden"}` | ไม่มีสิทธิ์ใช้งาน |
| `404` | `{"error": "... not found"}` | ไม่พบข้อมูล |
| `409` | `{"error": "email already exists"}` | ข้อมูลซ้ำหรือถูกใช้งานอยู่ |
| `413` | `{"error": "... exceeds ..."}` | ไฟล์ใหญ่เกินกำหนด |
| `415` | `{"error": "unsupported ... format"}` | ประเภทไฟล์ไม่รองรับ |
| `422` | `{"error": "validation failed", "details": [...]}` | field ไม่ผ่าน validation |
| `502` | `{"error": "AI service unavailable"}` | ติดต่อ `ai-service` ไม่ได้ |
