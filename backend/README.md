# Expense Tracker Backend

REST API สำหรับจัดการรายรับรายจ่ายส่วนบุคคล รองรับผู้ใช้งาน หมวดหมู่ ธุรกรรม ถอดเสียง และอ่านสลิปโอนเงินด้วย OCR ผ่าน ai-service

## Tech Stack

| เทคโนโลยี | หน้าที่ |
|---|---|
| Go + Fiber v3 | REST API |
| GORM + PostgreSQL | ORM และฐานข้อมูล |
| Atlas | Database migration |
| MinIO | เก็บรูปสลิป |
| JWT | Authentication |

## API

Base path: `/api/v1` — endpoint ที่มี `y` ต้องส่ง header `Authorization: Bearer <token>`

| Method | Endpoint | Auth | รายละเอียด |
|---|---|---|---|
| GET | `/health` | | Health check |
| POST | `/api/v1/signup` | | สมัครสมาชิก |
| POST | `/api/v1/signin` | | เข้าสู่ระบบ |
| GET | `/api/v1/profile` | y | ดูโปรไฟล์ |
| PUT | `/api/v1/profile` | y | แก้ไขโปรไฟล์ |
| DELETE | `/api/v1/users/:id` | y | ลบผู้ใช้ (เฉพาะ admin) |
| GET | `/api/v1/categories` | y | รายการหมวดหมู่ |
| POST | `/api/v1/categories` | y | สร้างหมวดหมู่ |
| PUT | `/api/v1/categories/:id` | y | แก้ไขหมวดหมู่ |
| DELETE | `/api/v1/categories/:id` | y | ลบหมวดหมู่ |
| POST | `/api/v1/transaction` | y | สกัดข้อมูลธุรกรรมจากข้อความ (ผ่าน AI) |
| POST | `/api/v1/speech-to-text` | y | ถอดเสียงเป็นข้อความ (multipart, ผ่าน AI) |
| POST | `/api/v1/slip` | y | อัปโหลดและอ่านสลิป (multipart, ผ่าน AI) |
| GET | `/api/v1/slip/:id` | y | ดึงข้อมูลสลิปและลิงก์รูปภาพ |

### Flows

**Slip** (`POST /api/v1/slip`)

```text
อัปโหลดรูป (field: file, ≤ 10 MB) -> ตรวจไฟล์ -> เก็บใน MinIO -> OCR (ai-service) -> ตรวจผล
```

**Speech-to-Text** (`POST /api/v1/speech-to-text`)

```text
อัปโหลดเสียง (field: file, ≤ 25 MB, มีนามสกุลไฟล์) -> ตรวจไฟล์ -> ถอดเสียง (ai-service) -> ข้อความ (text)
```

**Transaction** (`POST /api/v1/transaction`)

```text
ส่งข้อความ (text) -> ตรวจข้อมูล -> สกัดรายการ (ai-service) -> ข้อมูลธุรกรรม
```

## Database Migration

Atlas เปรียบเทียบ GORM models กับไฟล์ใน `migrations/` แล้วสร้าง SQL ให้

```bash
set -a; source .env; set +a

atlas migrate diff <name> --env local   # สร้าง migration จากการแก้ models
atlas migrate validate --env local      # ตรวจไฟล์กับ checksum
atlas migrate status --env local        # ดูสถานะ
atlas migrate apply --env local         # apply
```

## Development

```bash
go build ./...       # build
go vet ./...         # ตรวจโค้ด
go test ./...        # ทดสอบ
gofmt -l .           # หาไฟล์ที่ยังไม่ได้ format
```
