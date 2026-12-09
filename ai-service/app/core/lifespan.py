from contextlib import asynccontextmanager

from fastapi import FastAPI

from app.core.config import settings
from app.services.extraction_service import ExtractionService
from app.services.ocr.engine import OCREngine
from app.services.ocr_service import OCRService
from app.services.speech.engine import SpeechEngine
from app.services.speech_service import SpeechService


@asynccontextmanager
async def lifespan(app: FastAPI):
    ocr_engine = OCREngine()
    ocr_engine.initialize()

    app.state.ocr_service = OCRService(ocr_engine)
    app.state.extraction_service = ExtractionService()
    app.state.speech_service = SpeechService(
        SpeechEngine(
            model_size=settings.speech_model_size,
            device=settings.speech_device,
            compute_type=settings.speech_compute_type,
        )
    )

    try:
        yield
    finally:
        app.state.ocr_service = None
        app.state.speech_service = None
        app.state.extraction_service = None
