# Expense Tracker Backend

REST API สำหรับจัดการรายรับรายจ่ายส่วนบุคคล รองรับผู้ใช้งาน หมวดหมู่ ธุรกรรม และอ่านสลิปโอนเงินด้วย OCR (ผ่าน [ai-service](../ai-service/README.md))

## Tech Stack

| เทคโนโลยี | หน้าที่ |
|---|---|
| Go + Fiber v3 | REST API |
| GORM + PostgreSQL | ORM และฐานข้อมูล |
| Atlas | Database migration |
| MinIO | เก็บรูปสลิป |
| JWT | Authentication |

## API

Base path: `/api/v1` — endpoint ที่มี 🔒 ต้องส่ง header `Authorization: Bearer <token>`

| Method | Path | 🔒 | รายละเอียด |
|---|---|---|---|
| GET | `/health` (ไม่มี prefix) | | Health check |
| POST | `/signup` | | สมัครสมาชิก |
| POST | `/signin` | | เข้าสู่ระบบ |
| GET | `/profile` | 🔒 | ดูโปรไฟล์ |
| PUT | `/profile` | 🔒 | แก้ไขโปรไฟล์ |
| DELETE | `/users/:id` | 🔒 | ลบผู้ใช้ |
| GET | `/categories` | 🔒 | รายการหมวดหมู่ |
| POST | `/categories` | 🔒 | สร้างหมวดหมู่ |
| PUT | `/categories/:id` | 🔒 | แก้ไขหมวดหมู่ |
| DELETE | `/categories/:id` | 🔒 | ลบหมวดหมู่ |
| POST | `/transaction` | 🔒 | สร้างธุรกรรมจากข้อความ (ผ่าน AI) |
| POST | `/slip` | 🔒 | อัปโหลดสลิป (multipart) |

### Slip Flow

```text
อัปโหลด → ตรวจไฟล์ → เก็บใน MinIO → OCR (ai-service) → ตรวจผล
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
