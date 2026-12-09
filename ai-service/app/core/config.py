import os
from dataclasses import dataclass


@dataclass(frozen=True, slots=True)
class Settings:
    app_name: str = "Expense Tracker AI Service"
    speech_model_size: str = "large-v3-turbo"
    speech_device: str = "cpu"
    speech_compute_type: str = "int8"

    @classmethod
    def from_environment(cls) -> "Settings":
        defaults = cls()
        return cls(
            app_name=os.getenv("APP_NAME", defaults.app_name),
            speech_model_size=os.getenv(
                "SPEECH_MODEL_SIZE", defaults.speech_model_size
            ),
            speech_device=os.getenv("SPEECH_DEVICE", defaults.speech_device),
            speech_compute_type=os.getenv(
                "SPEECH_COMPUTE_TYPE", defaults.speech_compute_type
            ),
        )


settings = Settings.from_environment()
