class AIServiceError(Exception):
    """Base exception for AI service errors."""


class OCRProcessingError(AIServiceError):
    """Raised when image OCR processing fails."""


class SpeechProcessingError(AIServiceError):
    """Raised when speech transcription fails."""


class UnsupportedProviderError(AIServiceError):
    """Raised when no parser is registered for a provider."""
