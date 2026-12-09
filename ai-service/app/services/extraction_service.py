from app.services.extraction.transaction import (
    ExtractedTransaction,
    TransactionExtractor,
)


class ExtractionService:
    """Application service for extracting transaction fields from text."""

    def __init__(self, extractor: TransactionExtractor | None = None) -> None:
        self.extractor = extractor or TransactionExtractor()

    def extract(self, text: str) -> ExtractedTransaction:
        return self.extractor.extract(text)
