from pydantic import BaseModel


class SpeechTranscriptionResponse(BaseModel):
    text: str
    language: str | None = None
    language_probability: float | None = None
