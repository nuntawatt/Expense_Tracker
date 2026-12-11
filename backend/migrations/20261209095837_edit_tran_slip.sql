-- Remove unused OCR columns
ALTER TABLE "slips"
    DROP COLUMN "ocr_text",
    DROP COLUMN "ocr_data";

-- Add document metadata
ALTER TABLE "slips"
    ADD COLUMN "document_type" VARCHAR(30)
        NOT NULL DEFAULT 'bank_slip',
    ADD COLUMN "mime_type" VARCHAR(100) NULL;

-- Remove default after backfilling existing records.
ALTER TABLE "slips"
    ALTER COLUMN "document_type" DROP DEFAULT;