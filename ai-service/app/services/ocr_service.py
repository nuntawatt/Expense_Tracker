from pathlib import Path

from app.services.ocr.engine import OCREngine
from app.services.ocr.parser import ParsedSlip, SlipParser


class OCRService:
    """Coordinates image OCR and slip parsing."""

    def __init__(
        self,
        engine: OCREngine,
        parser: SlipParser | None = None,
    ) -> None:
        self.engine = engine
        self.parser = parser or SlipParser()

    def parse_slip(self, image_path: str | Path) -> ParsedSlip:
        lines = self.engine.predict(image_path)
        return self.parser.parse(lines)
