from decimal import Decimal
from typing import Sequence

from app.services.ocr.types import OCRLine
from app.services.parsers.base import BaseSlipParser, ParsedSlip
from app.services.parsers.normalizer import (
    AMOUNT_PATTERN,
    extract_amounts,
    normalize_thai_datetime,
)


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

        merchant = None
        merchant_index = None
        payment_channel = None
        channel_index = None

        for index, text in enumerate(texts):
            if "ช่องทางการชำระเงิน" in text:
                payment_channel, channel_index = self.next_value(
                    texts[index:], "ช่องทางการชำระเงิน"
                )
                if channel_index is not None:
                    channel_index += index
                break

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

        joined = " ".join(texts)
        status = None
        if any(word in joined for word in ("โอนเงินสำเร็จ", "ทำรายการสำเร็จ", "ชำระเงินสำเร็จ")):
            status = "SUCCESS"
        elif any(word in joined for word in ("ทำรายการไม่สำเร็จ", "ไม่สำเร็จ", "รายการล้มเหลว")):
            status = "FAILED"

        transaction_type = "PAYMENT" if self.provider == "TRUEMONEY" else "TRANSFER"
        if self.provider == "TRUEMONEY":
            for index, text in enumerate(texts[:5]):
                if text and not any(
                    marker in text for marker in ("truemoney", "ช่องทาง", "ยอด", "วันที่", "หมายเลข")
                ):
                    merchant = text
                    merchant_index = index
                    break
            mark("merchant", merchant_index)

        return ParsedSlip(
            provider=self.provider,
            bank=self.bank,
            transaction_type=transaction_type,
            status=status,
            sender=sender,
            receiver=receiver,
            merchant=merchant,
            payment_channel=payment_channel,
            amount=amount,
            fee=fee,
            transaction_datetime=transaction_datetime,
            field_confidence=confidence,
        )

    def _amounts(
        self, lines: Sequence[OCRLine], texts: list[str]
    ) -> tuple[Decimal | None, int | None, Decimal | None, int | None]:
        fee = None
        fee_index = None
        amount = None
        amount_index = None
        used: set[int] = set()

        for index, text in enumerate(texts):
            if "ค่าธรรมเนียม" not in text:
                continue
            matches = list(AMOUNT_PATTERN.finditer(text))
            if matches:
                fee = extract_amounts(text)[0]
                fee_index = index
            else:
                for candidate in range(index + 1, min(index + 3, len(texts))):
                    values = extract_amounts(texts[candidate])
                    if values:
                        fee, fee_index = values[0], candidate
                        break
            if fee is not None:
                used.add(fee_index)
                break

        labels = (
            "ยอดชำระทั้งหมด",
            "จำนวนเงิน",
            "จำนวน",
            "ยอดเงิน",
            "โอนเงิน",
        )
        target_index = None
        for label in labels:
            for index, text in enumerate(texts):
                if label in text:
                    target_index = index
                    break
            if target_index is not None:
                break

        if target_index is not None:
            # Prefer inline and following values, then check a preceding value.
            candidates = list(range(target_index, min(target_index + 3, len(texts))))
            candidates += list(range(target_index - 1, max(-1, target_index - 3), -1))
            for candidate in candidates:
                if candidate in used:
                    continue
                values = extract_amounts(texts[candidate])
                if values:
                    amount, amount_index = values[0], candidate
                    break

        if amount is None:
            for index, text in enumerate(texts):
                if index in used or "ค่าธรรมเนียม" in text:
                    continue
                values = extract_amounts(text)
                if values:
                    amount, amount_index = values[0], index
                    break

        return amount, amount_index, fee, fee_index

    @staticmethod
    def _datetime(lines: Sequence[OCRLine]):
        for index, line in enumerate(lines):
            value = normalize_thai_datetime(line.text)
            if value is not None:
                return value, index
        return None, None
