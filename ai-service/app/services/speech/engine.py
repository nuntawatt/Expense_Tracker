from dataclasses import dataclass
from pathlib import Path

from faster_whisper import WhisperModel


@dataclass(frozen=True, slots=True)
class SpeechResult:
    """Stores speech transcription results."""

    text: str
    language: str | None = None
    language_probability: float | None = None


class SpeechEngine:
    """Handles speech-to-text transcription."""

    def __init__(
        self,
        model_size: str = "large-v3-turbo",
        device: str = "cpu",
        compute_type: str = "int8",
    ) -> None:
        self.model = WhisperModel(
            model_size,
            device=device,
            compute_type=compute_type,
        )

    def transcribe(self, audio_path: str | Path) -> SpeechResult:
        path = Path(audio_path)

        if not path.is_file():
            raise FileNotFoundError(f"Audio file not found: {path}")

        segments, info = self.model.transcribe(
            str(path),
            language="th",
            beam_size=5,
            vad_filter=True,
        )

        text = " ".join(
            segment.text.strip()
            for segment in segments
            if segment.text.strip()
        )

        return SpeechResult(
            text=text,
            language=info.language,
            language_probability=info.language_probability,
        )
