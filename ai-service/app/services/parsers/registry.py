from collections.abc import Sequence

from app.services.ocr.types import OCRLine
from app.services.parsers.base import BaseSlipParser, ParsedSlip
from app.services.parsers.slips import (
    BangkokBankParser,
    DimeParser,
    GSBParser,
    KasikornParser,
    KrungsriParser,
    KrungthaiParser,
    MakeParser,
    TrueMoneyParser,
    SCBParser,
    TTBParser,
    UOBParser,
)


class ParserRegistry:
    """Maps detected providers to their parser implementations."""

    def __init__(self) -> None:
        self._parsers: dict[str, BaseSlipParser] = {
            parser.provider: parser
            for parser in (
                BangkokBankParser(),
                DimeParser(),
                GSBParser(),
                KasikornParser(),
                KrungsriParser(),
                KrungthaiParser(),
                MakeParser(),
                TrueMoneyParser(),
                SCBParser(),
                TTBParser(),
                UOBParser(),
            )
        }

    def register(self, provider: str, parser: BaseSlipParser) -> None:
        if not provider:
            raise ValueError("Provider must not be empty.")
        self._parsers[provider.upper()] = parser

    def get(self, provider: str | None) -> BaseSlipParser | None:
        if provider is None:
            return None
        return self._parsers.get(provider.upper())

    def parse(
        self, provider: str | None, lines: Sequence[OCRLine]
    ) -> ParsedSlip:
        parser = self.get(provider)
        if parser is None:
            return ParsedSlip()
        return parser.parse(lines)
