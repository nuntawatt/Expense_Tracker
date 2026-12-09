from collections.abc import Sequence

from app.services.ocr.types import OCRLine
from app.services.parsers.base import ParsedSlip
from app.services.parsers.registry import ParserRegistry
from app.services.providers.detector import ProviderDetector


class SlipParser:
    """Backward-compatible facade for provider detection and parsing."""

    def __init__(
        self,
        detector: ProviderDetector | None = None,
        registry: ParserRegistry | None = None,
    ) -> None:
        self.detector = detector or ProviderDetector()
        self.registry = registry or ParserRegistry()

    def parse(self, lines: Sequence[OCRLine]) -> ParsedSlip:
        provider = self.detector.detect(lines)
        return self.registry.parse(provider, lines)


__all__ = ["ParsedSlip", "SlipParser"]
