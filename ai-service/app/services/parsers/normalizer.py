import re
from datetime import datetime, timedelta
from decimal import Decimal, InvalidOperation

THAI_MONTHS = {
    "ม.ค.": 1, "มกราคม": 1,
    "ก.พ.": 2, "กุมภาพันธ์": 2,
    "มี.ค.": 3, "มีนาคม": 3,
    "เม.ย.": 4, "เมษายน": 4,
    "พ.ค.": 5, "พฤษภาคม": 5,
    "มิ.ย.": 6, "มิถุนายน": 6,
    "ก.ค.": 7, "กรกฎาคม": 7,
    "ส.ค.": 8, "สิงหาคม": 8,
    "ก.ย.": 9, "กันยายน": 9,
    "ต.ค.": 10, "ตุลาคม": 10,
    "พ.ย.": 11, "พฤศจิกายน": 11,
    "ธ.ค.": 12, "ธันวาคม": 12,
}

AMOUNT_PATTERN = re.compile(
    r"(?<![\d.])(?:฿\s*|\$\s*)?"
    r"(\d{1,3}(?:,\d{3})+|\d+)"
    r"(?:\.(\d{1,2}))?"
    r"(?![\d.])"
)

DATETIME_PATTERN = re.compile(
    r"(\d{1,2})\s*"
    r"(ม\.ค\.|ก\.พ\.|มี\.ค\.|เม\.ย\.|พ\.ค\.|มิ\.ย\.|"
    r"ก\.ค\.|ส\.ค\.|ก\.ย\.|ต\.ค\.|พ\.ย\.|ธ\.ค\.|"
    r"มกราคม|กุมภาพันธ์|มีนาคม|เมษายน|พฤษภาคม|มิถุนายน|"
    r"กรกฎาคม|สิงหาคม|กันยายน|ตุลาคม|พฤศจิกายน|ธันวาคม)"
    r"\s*(\d{4})\s*[-–]?\s*"
    r"(\d{1,2}):(\d{2})(?::(\d{2}))?"
)


def normalize_amount(value: str) -> Decimal | None:
    """Converts a currency string to Decimal."""
    match = AMOUNT_PATTERN.search(value.replace(" ", ""))
    if not match:
        return None
    try:
        return Decimal(f"{match.group(1).replace(',', '')}.{match.group(2)}")
    except InvalidOperation:
        return None


def extract_amounts(text: str) -> list[Decimal]:
    values = []
    for match in AMOUNT_PATTERN.finditer(text):
        try:
            values.append(
                Decimal(f"{match.group(1).replace(',', '')}.{match.group(2)}")
            )
        except InvalidOperation:
            continue
    return values


def normalize_thai_datetime(
    value: str, 
    reference: datetime | None = None
) -> datetime | None:
    """Parses Thai Buddhist-calendar dates and common OCR separators."""
    
    reference = reference or datetime.now()
    
    relative_dates = {
        "เมื่อวานซืน": 2,
        "เมื่อวาน": 1,
        "วันนี้": 0,
    }
    
    for keyword, days in relative_dates.items():
        if keyword in value:
            target_date = reference.date() - timedelta(days=days)
            return datetime.combine(target_date, datetime.min.time())
        
        
    match = DATETIME_PATTERN.search(value)
    if not match:
        return None

    day, month_text, year, hour, minute, second = match.groups()
    month = THAI_MONTHS.get(month_text)
    if month is None:
        return None

    year = int(year)
    if year >= 2400:
        year -= 543

    try:
        return datetime(
            year=year,
            month=month,
            day=int(day),
            hour=int(hour),
            minute=int(minute),
            second=int(second or 0),
        )
    except ValueError:
        return None
