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

ตัวอย่างคำสั่ง `curl` สำหรับทดสอบทุก endpoint ดูได้ที่ [FRONTEND.md](FRONTEND.md)

| Method | Path | Auth | รายละเอียด |
|---|---|---|---|
| GET | `/health` | | Health check (ไม่มี prefix) |
| POST | `/signup` | | สมัครสมาชิก |
| POST | `/signin` | | เข้าสู่ระบบ |
| GET | `/profile` | y | ดูโปรไฟล์ |
| PUT | `/profile` | y | แก้ไขโปรไฟล์ |
| DELETE | `/users/:id` | y | ลบผู้ใช้ |
| GET | `/categories` | y | รายการหมวดหมู่ |
| POST | `/categories` | y | สร้างหมวดหมู่ |
| PUT | `/categories/:id` | y | แก้ไขหมวดหมู่ |
| DELETE | `/categories/:id` | y | ลบหมวดหมู่ |
| POST | `/transaction` | y | สกัดข้อมูลธุรกรรมจากข้อความ (ผ่าน AI) |
| POST | `/speech-to-text` | y | ถอดเสียงเป็นข้อความ (multipart, ผ่าน AI) |
| POST | `/slip` | y | อัปโหลดและอ่านสลิป (multipart, ผ่าน AI) |
| GET | `/slip/:id` | y | ดึงข้อมูลสลิปและลิงก์รูปภาพ |

### Flows

**Slip** (`POST /slip`)

```text
อัปโหลดรูป (field: file, ≤ 10 MB) -> ตรวจไฟล์ -> เก็บใน MinIO -> OCR (ai-service) -> ตรวจผล
```

**Speech-to-Text** (`POST /speech-to-text`)

```text
อัปโหลดเสียง (field: file, ≤ 25 MB) -> ตรวจไฟล์ -> ถอดเสียง (ai-service) -> ข้อความ (text)
```

**Transaction** (`POST /transaction`)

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
