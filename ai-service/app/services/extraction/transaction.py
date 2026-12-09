from dataclasses import dataclass
from datetime import datetime
from decimal import Decimal

from app.services.parsers.normalizer import AMOUNT_PATTERN, normalize_thai_datetime


@dataclass(frozen=True, slots=True)
class ExtractedTransaction:
    amount: Decimal | None = None
    transaction_type: str | None = None
    transaction_datetime: datetime | None = None
    description: str | None = None


class TransactionExtractor:
    """Extracts basic transaction fields from OCR or speech text."""

    INCOME_MARKERS = ("รับเงิน", "ได้รับ", "เงินเข้า", "รายรับ")
    EXPENSE_MARKERS = ("จ่าย", "ชำระ", "ซื้อ", "โอนเงิน", "รายจ่าย")

    def extract(self, text: str) -> ExtractedTransaction:
        normalized = " ".join(text.split())
        amount = self._extract_amount(normalized)
        transaction_type = self._extract_type(normalized)
        transaction_datetime = normalize_thai_datetime(normalized)

        return ExtractedTransaction(
            amount=amount,
            transaction_type=transaction_type,
            transaction_datetime=transaction_datetime,
            description=normalized or None,
        )

    @staticmethod
    def _extract_amount(text: str) -> Decimal | None:
        match = AMOUNT_PATTERN.search(text)

        if not match:
            return None

        integer = match.group(1).replace(",", "")
        decimal = match.group(2) or "00"

        return Decimal(
            f"{integer}.{decimal.ljust(2, '0')}"
        )

    def _extract_type(self, text: str) -> str | None:
        if any(marker in text for marker in self.INCOME_MARKERS):
            return "INCOME"
        if any(marker in text for marker in self.EXPENSE_MARKERS):
            return "EXPENSE"
        return None
