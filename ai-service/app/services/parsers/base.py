from abc import ABC, abstractmethod
from dataclasses import dataclass, field
from datetime import datetime
from decimal import Decimal
from typing import Sequence

from app.services.ocr.types import OCRLine


@dataclass(frozen=True, slots=True)
class ParsedSlip:
    """Normalized information extracted from a payment slip."""

    provider: str | None = None
    bank: str | None = None
    transaction_type: str | None = None
    status: str | None = None
    sender: str | None = None
    receiver: str | None = None
    merchant: str | None = None
    payment_channel: str | None = None
    amount: Decimal | None = None
    fee: Decimal | None = None
    transaction_datetime: datetime | None = None
    field_confidence: dict[str, float] = field(default_factory=dict)


class BaseSlipParser(ABC):
    """Common contract and extraction helpers for slip parsers."""

    provider: str | None = None
    bank: str | None = None

    @abstractmethod
    def parse(self, lines: Sequence[OCRLine]) -> ParsedSlip:
        raise NotImplementedError

    @staticmethod
    def texts(lines: Sequence[OCRLine]) -> list[str]:
        return [line.text.strip() for line in lines]

    @staticmethod
    def next_value(texts: list[str], label: str) -> tuple[str | None, int | None]:
        for index, text in enumerate(texts):
            if label in text:
                inline = text.replace(label, "", 1).strip(" :：=-")
                if inline:
                    return inline, index
                if index + 1 < len(texts):
                    value = texts[index + 1].strip()
                    if value:
                        return value, index + 1
        return None, None
