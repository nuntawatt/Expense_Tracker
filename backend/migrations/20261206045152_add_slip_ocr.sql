-- Rename verification_status to status
ALTER TABLE "slips"
RENAME COLUMN "verification_status" TO "status";

-- Add OCR fields
ALTER TABLE "slips"
ADD COLUMN "ocr_status" character varying(20) NOT NULL DEFAULT 'pending',
ADD COLUMN "ocr_text" text NULL,
ADD COLUMN "ocr_data" jsonb NULL,
ADD COLUMN "ocr_processed_at" timestamptz NULL,
ADD COLUMN "ocr_error" text NULL;
