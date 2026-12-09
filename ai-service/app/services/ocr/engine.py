from __future__ import annotations

from pathlib import Path
from threading import Lock
from typing import Any

from app.services.ocr.types import OCRLine


class OCREngine:
    """Handles OCR processing."""

    def __init__(self) -> None:
        self._ocr: PaddleOCR | None = None
        self._lock = Lock()

    def initialize(self) -> None:
        """Loads the OCR model."""

        with self._lock:
            if self._ocr is not None:
                return

            try:
                from paddleocr import PaddleOCR
            except ImportError as exc:
                raise RuntimeError(
                    "OCR requires paddleocr. Install project requirements first."
                ) from exc

            self._ocr = PaddleOCR(
                text_detection_model_name="PP-OCRv5_mobile_det",
                text_recognition_model_name="th_PP-OCRv5_mobile_rec",
                device="cpu",
                use_doc_orientation_classify=False,
                use_doc_unwarping=False,
                use_textline_orientation=False,
            )

    def predict(self, image_path: str | Path) -> list[OCRLine]:
        """Extracts text from an image."""

        path = Path(image_path)

        if not path.is_file():
            raise FileNotFoundError(f"Image not found: {path}")

        with self._lock:
            if self._ocr is None:
                raise RuntimeError(
                    "OCR engine is not initialized. Call initialize() first."
                )

            results = self._ocr.predict(input=str(path))

        return self._parse_results(results)

    @staticmethod
    def _parse_results(results: Any) -> list[OCRLine]:
        """Normalizes OCR results."""

        if not results:
            return []

        lines: list[OCRLine] = []

        for result in results:
            result_json = result.json

            if not isinstance(result_json, dict):
                raise ValueError("Unexpected PaddleOCR result format.")

            data = result_json.get("res", result_json)

            if not isinstance(data, dict):
                raise ValueError("Unexpected PaddleOCR result data.")

            texts = data.get("rec_texts") or []
            scores = data.get("rec_scores") or []

            if len(texts) != len(scores):
                raise ValueError(
                    "OCR text and confidence counts do not match."
                )

            for text, score in zip(texts, scores):
                normalized_text = str(text).strip()

                if not normalized_text:
                    continue

                lines.append(
                    OCRLine(
                        text=normalized_text,
                        confidence=float(score),
                    )
                )

        return lines
