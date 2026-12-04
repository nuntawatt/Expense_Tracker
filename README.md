# Expense Tracker Backend

ระบบ Backend สำหรับจัดการรายรับและรายจ่ายส่วนบุคคล พัฒนาด้วย Go และ PostgreSQL รองรับการจัดการผู้ใช้งาน หมวดหมู่ รายการธุรกรรม และสลิปการโอนเงิน

## Tech Stack

- **Go** — ภาษาในการพัฒนา Backend
- **Fiber v3** — Web Framework สำหรับสร้าง REST API
- **GORM** — ORM สำหรับจัดการฐานข้อมูล
- **PostgreSQL** — ฐานข้อมูลหลัก
- **Atlas** — จัดการ Database Migration
- **JWT** — จัดการ Authentication

## Prerequisites

ติดตั้งเครื่องมือเหล่านี้ก่อนเริ่มใช้งาน

| เครื่องมือ | หน้าที่ |
|---|---|
| Go | ใช้พัฒนาและรัน Backend |
| PostgreSQL | ฐานข้อมูล |
| Docker | ใช้รันฐานข้อมูลชั่วคราวสำหรับ Atlas |
| Atlas CLI | จัดการ Migration |
| Git | จัดการ Source Code |

ตรวจสอบการติดตั้ง:

```bash
go version
psql --version
docker --version
atlas version
```

## Install Dependencies

ดาวน์โหลด Package ที่โปรเจกต์ใช้งานจาก `go.mod`

```bash
go mod download
```

ตรวจสอบและจัดระเบียบ Dependencies:

```bash
go mod tidy
```

## Atlas Migration

โปรเจกต์ใช้ Atlas สำหรับจัดการ Database Migration โดยใช้ GORM Models เป็นแหล่งข้อมูล Schema

### 1. ติดตั้ง Atlas

สำหรับ macOS:

```bash
brew install ariga/tap/atlas
```

ตรวจสอบเวอร์ชัน:

```bash
atlas version
```

### 2. เตรียม Environment Variables

โหลดค่าจากไฟล์ `.env` เข้าสู่ Terminal ก่อนใช้คำสั่ง Atlas

```bash
set -a
source .env
set +a
```

### 3. สร้าง Migration

เมื่อมีการเปลี่ยนแปลง GORM Models ให้สร้าง Migration ด้วยคำสั่ง:

```bash
atlas migrate diff <migration_name> --env local
```

ตัวอย่าง:

```bash
atlas migrate diff init_schema --env local
```

Atlas จะเปรียบเทียบ Schema และสร้างไฟล์ SQL Migration ไว้ในโฟลเดอร์ `migrations/`

### 4. อัปเดต Migration Checksum

หลังสร้างหรือแก้ไขไฟล์ Migration ให้รัน:

```bash
atlas migrate hash --env local
```

คำสั่งนี้ใช้สร้างหรืออัปเดต Checksum เพื่อตรวจสอบความถูกต้องของไฟล์ Migration

### 5. ตรวจสอบ Migration

```bash
atlas migrate validate --env local
```

ใช้ตรวจสอบว่าไฟล์ Migration ตรงกับ Checksum มั้ย

### 6. ตรวจสอบสถานะ Migration

```bash
atlas migrate status --env local
```

แสดงรายการ Migration ที่รอ Apply และ Migration ที่ถูก Apply ไปแล้ว

### 7. Apply Migration

```bash
atlas migrate apply --env local
```

นำ SQL Migration ที่ยังไม่ได้ Apply ไปสร้างหรือแก้ไขโครงสร้างใน PostgreSQL

> ควรตรวจสอบไฟล์ SQL ก่อน Apply ทุกครั้ง

## Run Application

รัน Backend Server ด้วยคำสั่ง:

```bash
go run .
```

## Useful Go Commands

| คำสั่ง | รายละเอียด |
|---|---|
| `go run .` | รันโปรเจกต์ |
| `go build .` | Build โปรแกรม |
| `go test ./...` | ทดสอบทุก Package |
| `go test -v ./...` | ทดสอบพร้อมแสดงรายละเอียด |
| `go mod download` | ดาวน์โหลด Dependencies |
| `go mod tidy` | จัดระเบียบ Dependencies |
| `gofmt -w .` | จัดรูปแบบ Go Code |

## Development Workflow

ลำดับการทำงานเมื่อต้องการเพิ่มหรือแก้ไขโครงสร้างฐานข้อมูล:

1. แก้ไข GORM Models
2. สร้าง Migration ด้วย `atlas migrate diff`
3. ตรวจสอบ SQL ที่ Atlas สร้างขึ้น
4. อัปเดต Checksum ด้วย `atlas migrate hash`
5. ตรวจสอบ Migration ด้วย `atlas migrate validate`
6. ตรวจสอบสถานะด้วย `atlas migrate status`
7. Apply Migration ด้วย `atlas migrate apply`

**หมายเหตุ:** Custom Constraints และ Indexes ที่เพิ่มเองใน Migration ต้องถูกสะท้อนใน Atlas Source Schema ด้วย เพื่อป้องกันการเปลี่ยนแปลงที่ไม่ต้องการใน Migration ครั้งถัดไป

