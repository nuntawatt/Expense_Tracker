from datetime import datetime
from decimal import Decimal

from app.services.extraction.transaction import TransactionExtractor


def test_extract_expense_amount():
    result = TransactionExtractor().extract("จ่ายค่าอาหาร 250.00 บาท")

    assert result.amount == Decimal("250.00")
    assert result.transaction_type == "EXPENSE"
    assert result.description == "จ่ายค่าอาหาร 250.00 บาท"


def test_extract_income():
    result = TransactionExtractor().extract("ได้รับเงิน 1,500.00 บาท")

    assert result.amount == Decimal("1500.00")
    assert result.transaction_type == "INCOME"


def test_extract_thai_datetime():
    result = TransactionExtractor().extract("ซื้อของ 100.00 บาท วันที่ 05 ธ.ค. 2569 - 13:20")

    assert result.transaction_datetime == datetime(2026, 12, 5, 13, 20)
