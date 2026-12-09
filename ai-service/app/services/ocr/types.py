from dataclasses import dataclass


@dataclass(frozen=True, slots=True)
class OCRLine:
    """Stores recognized text and confidence."""

    text: str
    confidence: float
