from decimal import Decimal
from typing import Iterable, Sequence

from app.services.ocr.types import OCRLine
from app.services.parsers.base import BaseSlipParser, ParsedSlip
from app.services.parsers.normalizer import (
    AMOUNT_PATTERN,
    extract_amounts,
    normalize_thai_datetime,
)


FEE_LABEL = "ค่าธรรมเนียม"
PAYMENT_CHANNEL_LABEL = "ช่องทางการชำระเงิน"
AMOUNT_LABELS = (
    "ยอดชำระทั้งหมด",
    "จำนวนเงิน",
    "จำนวน",
    "ยอดเงิน",
    "โอนเงิน",
)
SUCCESS_WORDS = ("โอนเงินสำเร็จ", "ทำรายการสำเร็จ", "ชำระเงินสำเร็จ")
FAILED_WORDS = ("ทำรายการไม่สำเร็จ", "ไม่สำเร็จ", "รายการล้มเหลว")
MERCHANT_EXCLUDED_MARKERS = ("truemoney", "ช่องทาง", "ยอด", "วันที่", "หมายเลข")
TRUEMONEY_PROVIDER = "TRUEMONEY"


class CommonSlipParser(BaseSlipParser):
    """Shared parsing rules; provider parsers override metadata."""

    def parse(self, lines: Sequence[OCRLine]) -> ParsedSlip:
        texts = self.texts(lines)
        confidence: dict[str, float] = {}

        def mark(field: str, index: int | None) -> None:
            if index is not None and 0 <= index < len(lines):
                confidence[field] = lines[index].confidence

        sender, sender_index = self.next_value(texts, "จาก")
        receiver, receiver_index = self.next_value(texts, "ไปยัง")
        payment_channel, channel_index = self._payment_channel(texts)
        amount, amount_index, fee, fee_index = self._amounts(lines, texts)
        transaction_datetime, datetime_index = self._datetime(lines)

        for field, index in (
            ("sender", sender_index),
            ("receiver", receiver_index),
            ("amount", amount_index),
            ("fee", fee_index),
            ("transaction_datetime", datetime_index),
            ("payment_channel", channel_index),
        ):
            mark(field, index)

        merchant = None
        if self.provider == TRUEMONEY_PROVIDER:
            transaction_type = "PAYMENT"
            merchant, merchant_index = self._merchant(texts)
            mark("merchant", merchant_index)
        else:
            transaction_type = "TRANSFER"

        return ParsedSlip(
            provider=self.provider,
            bank=self.bank,
            transaction_type=transaction_type,
            status=self._status(texts),
            sender=sender,
            receiver=receiver,
            merchant=merchant,
            payment_channel=payment_channel,
            amount=amount,
            fee=fee,
            transaction_datetime=transaction_datetime,
            field_confidence=confidence,
        )

    def _payment_channel(self, texts: list[str]) -> tuple[str | None, int | None]:
        for index, text in enumerate(texts):
            if PAYMENT_CHANNEL_LABEL not in text:
                continue
            value, offset = self.next_value(texts[index:], PAYMENT_CHANNEL_LABEL)
            if offset is None:
                return value, None
            return value, offset + index
        return None, None

    @staticmethod
    def _status(texts: list[str]) -> str | None:
        joined = " ".join(texts)
        if any(word in joined for word in SUCCESS_WORDS):
            return "SUCCESS"
        if any(word in joined for word in FAILED_WORDS):
            return "FAILED"
        return None

    @staticmethod
    def _merchant(texts: list[str]) -> tuple[str | None, int | None]:
        for index, text in enumerate(texts[:5]):
            if text and not any(
                marker in text for marker in MERCHANT_EXCLUDED_MARKERS
            ):
                return text, index
        return None, None

    def _amounts(
        self, lines: Sequence[OCRLine], texts: list[str]
    ) -> tuple[Decimal | None, int | None, Decimal | None, int | None]:
        fee, fee_index = self._find_fee(texts)
        used: set[int] = set() if fee_index is None else {fee_index}

        amount, amount_index = self._find_labeled_amount(texts, used)
        if amount is None:
            amount, amount_index = self._first_amount(
                texts,
                (index for index, text in enumerate(texts) if FEE_LABEL not in text),
                used,
            )

        return amount, amount_index, fee, fee_index

    @staticmethod
    def _first_amount(
        texts: list[str],
        indexes: Iterable[int],
        used: set[int] | None = None,
    ) -> tuple[Decimal | None, int | None]:
        """Return the first amount found among the given line indexes."""
        used = used or set()
        for index in indexes:
            if index in used:
                continue
            values = extract_amounts(texts[index])
            if values:
                return values[0], index
        return None, None

    def _find_fee(self, texts: list[str]) -> tuple[Decimal | None, int | None]:
        for index, text in enumerate(texts):
            if FEE_LABEL not in text:
                continue
            if AMOUNT_PATTERN.search(text):
                return extract_amounts(text)[0], index
            fee, fee_index = self._first_amount(
                texts, range(index + 1, min(index + 3, len(texts)))
            )
            if fee is not None:
                return fee, fee_index
        return None, None

    @staticmethod
    def _find_amount_label_index(texts: list[str]) -> int | None:
        for label in AMOUNT_LABELS:
            index = next(
                (i for i, text in enumerate(texts) if label in text), None
            )
            if index is not None:
                return index
        return None

    def _find_labeled_amount(
        self, texts: list[str], used: set[int]
    ) -> tuple[Decimal | None, int | None]:
        target_index = self._find_amount_label_index(texts)
        if target_index is None:
            return None, None

        # Prefer inline and following values, then check a preceding value.
        candidates = list(range(target_index, min(target_index + 3, len(texts))))
        candidates += list(range(target_index - 1, max(-1, target_index - 3), -1))
        return self._first_amount(texts, candidates, used)

    @staticmethod
    def _datetime(lines: Sequence[OCRLine]):
        for index, line in enumerate(lines):
            value = normalize_thai_datetime(line.text)
            if value is not None:
                return value, index
        return None, None
