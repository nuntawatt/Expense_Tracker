from collections.abc import Sequence

from app.services.ocr.types import OCRLine


class ProviderDetector:
    """Identifies the slip provider independently from its settlement bank."""

    PROVIDER_MARKERS = (
        ("TRUEMONEY", ("truemoney", "ทรูมันนี่")),
        ("MAKE", ("make", "make by kbank")),
        ("DIME", ("dime!", "dime", "ime!", "โดย ธ.เกียรตินาคินภัทร", "เกียรตินาคินภัทร")),
        ("KRUNGTHAI", ("กรุงไทย", "krungthai")),
        ("KASIKORN", ("กสิกรไทย", "kbank", "kasikorn")),
        ("SCB", ("ไทยพาณิชย์", "scb")),
        ("KRUNGSRI", ("กรุงศรี", "krungsri")),
        ("BANGKOK_BANK", ("กรุงเทพ", "bangkok bank")),
        ("TTB", ("ทีเอ็มบีธนชาต", "ttb", "ทหารไทยธนชาต")),
        ("GSB", ("ออมสิน", "government savings bank")),
        ("UOB", ("uob", "ยูโอบี")),
    )

    def detect(self, lines: Sequence[OCRLine]) -> str | None:
        texts = [line.text.casefold().strip() for line in lines]
        joined = " ".join(texts)

        # Wallet/app brands take precedence over the underlying bank.
        for provider in ("TRUEMONEY", "MAKE", "DIME"):
            markers = dict(self.PROVIDER_MARKERS)[provider]
            if any(marker in joined for marker in markers):
                return provider

        for provider, markers in self.PROVIDER_MARKERS[3:]:
            if any(marker in joined for marker in markers):
                return provider

        return None
