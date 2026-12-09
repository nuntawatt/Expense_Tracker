from datetime import datetime
from decimal import Decimal

from pydantic import BaseModel, Field


class TransactionExtractionRequest(BaseModel):
    text: str = Field(
        min_length=1,
        max_length=10_000,
        description="Thai text from speech or OCR to extract a transaction from.",
        examples=["วันนี้จ่ายค่าข้าวกลางวัน 120 บาท"],
    )


class TransactionExtractionResponse(BaseModel):
    amount: Decimal | None = None
    transaction_type: str | None = None
    transaction_datetime: datetime | None = None
    description: str | None = None
