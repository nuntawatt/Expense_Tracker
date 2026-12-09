from datetime import datetime
from decimal import Decimal

import pytest

from app.services.ocr.types import OCRLine
from app.services.ocr.parser import SlipParser


def lines(*texts: str) -> list[OCRLine]:
    return [OCRLine(text, 0.95) for text in texts]


def test_parse_krungthai_slip():
    result = SlipParser().parse(lines(
        "จาก", "ผู้โอน", "กรุงไทย", "ไปยัง", "ร้านค้า",
        "100.00 บาท", "จำนวนเงิน", "ค่าธรรมเนียม", "0.00 บาท",
        "05 ธ.ค. 2569 - 13:20",
    ))

    assert result.provider == "KRUNGTHAI"
    assert result.bank == "KRUNGTHAI"
    assert result.receiver == "ร้านค้า"
    assert result.amount == Decimal("100.00")
    assert result.fee == Decimal("0.00")
    assert result.transaction_datetime == datetime(2026, 12, 5, 13, 20)


def test_parse_empty_lines():
    result = SlipParser().parse([])
    assert result.provider is None
    assert result.bank is None
    assert result.amount is None
    assert result.field_confidence == {}


def test_parse_missing_amount():
    result = SlipParser().parse(lines(
        "กรุงไทย", "จำนวนเงิน", "ค่าธรรมเนียม", "0.00 บาท"
    ))
    assert result.amount is None
    assert result.fee == Decimal("0.00")


def test_parse_missing_fee():
    result = SlipParser().parse(lines(
        "กรุงไทย", "100.00 บาท", "จำนวนเงิน", "ค่าธรรมเนียม"
    ))
    assert result.amount == Decimal("100.00")
    assert result.fee is None


def test_parse_invalid_date():
    result = SlipParser().parse(lines("กรุงไทย", "31 ก.พ. 2569 - 13:20"))
    assert result.transaction_datetime is None


def test_parse_unknown_provider():
    result = SlipParser().parse(lines("ธนาคารที่ไม่รองรับ"))
    assert result.provider is None
    assert result.bank is None


def test_parse_dime_transfer_slip():
    result = SlipParser().parse(lines(
        "โอนเงิน", "2,000.00 บาท", "ค่าธรรมเนียม 0.00 บาท",
        "จาก", "นาย มานพ เวียนเทียน", "ไปยัง", "นายมานพ เวียนเทียน",
        "22 พ.ย. 2569-15:53 น.", "ime!",
        "โดย ธ.เกียรตินาคินภัทร",
    ))

    assert result.provider == "DIME"
    assert result.bank == "KIATNAKIN_PHATRA"
    assert result.amount == Decimal("2000.00")
    assert result.fee == Decimal("0.00")
    assert result.transaction_datetime == datetime(2026, 11, 22, 15, 53)


def test_parse_make_slip():
    result = SlipParser().parse(lines(
        "make", "โอนเงินสำเร็จ", "18 พ.ย.2569 18:59", "by KBank",
        "ผู้โอน", "xxx", "ผู้รับ", "นันทวัฒน์", "Prompt Pay=",
        "จำนวน", "40.00 บาท", "ค่าธรรมเนียม", "0.00 บาท",
    ))

    assert result.provider == "MAKE"
    assert result.bank == "KASIKORNBANK"
    assert result.status == "SUCCESS"
    assert result.amount == Decimal("40.00")
    assert result.fee == Decimal("0.00")
    assert result.transaction_datetime == datetime(2026, 11, 18, 18, 59)


def test_parse_truemoney_payment():
    result = SlipParser().parse(lines(
        "truemoney", "ร้านค้าตัวอย่าง", "$756.00",
        "ช่องทางการชำระเงิน", "Ascend Pay Next 1331",
        "วันที่ทำรายการ", "09 ต.ค. 2569 21:18:54",
        "ยอดชำระทั้งหมด", "$756.00",
    ))

    assert result.provider == "TRUEMONEY"
    assert result.transaction_type == "PAYMENT"
    assert result.merchant == "ร้านค้าตัวอย่าง"
    assert result.payment_channel == "Ascend Pay Next 1331"
    assert result.amount == Decimal("756.00")
    assert result.fee is None
    assert result.transaction_datetime == datetime(2026, 10, 9, 21, 18, 54)


@pytest.mark.parametrize(
    ("text", "expected"),
    [
        ("100.00 บาท", Decimal("100.00")),
        ("12,500.50 บาท", Decimal("12500.50")),
        ("$756.00", Decimal("756.00")),
    ],
)
def test_normalize_amount(text, expected):
    from app.services.parsers.normalizer import normalize_amount
    assert normalize_amount(text) == expected
