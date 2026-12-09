from pathlib import Path
from typing import Annotated

import anyio
from fastapi import APIRouter, File, HTTPException, Request, UploadFile
from starlette.concurrency import run_in_threadpool

from app.schemas.speech import SpeechTranscriptionResponse


router = APIRouter(prefix="/speech", tags=["Speech"])

MAX_AUDIO_SIZE = 25 * 1024 * 1024
ALLOWED_AUDIO_EXTENSIONS = {
    ".mp3", ".wav", ".m4a", ".mp4", ".mpeg", ".mpga", ".webm", ".ogg", ".flac"
}


@router.post(
    "/transcribe",
    responses={
        400: {"description": "Uploaded audio is empty or could not be processed."},
        413: {"description": "Audio file exceeds 25 MB."},
        415: {"description": "Unsupported audio format."},
        500: {"description": "Failed to transcribe the uploaded audio."},
        503: {"description": "Speech service is not initialized."},
    },
)
async def transcribe_audio(
    request: Request,
    file: Annotated[UploadFile, File()],
) -> SpeechTranscriptionResponse:
    try:
        suffix = Path(file.filename or "").suffix.lower()
        if suffix not in ALLOWED_AUDIO_EXTENSIONS:
            raise HTTPException(
                status_code=415,
                detail="Unsupported audio format.",
            )

        content = await file.read(MAX_AUDIO_SIZE + 1)
        if not content:
            raise HTTPException(status_code=400, detail="Uploaded audio is empty.")
        if len(content) > MAX_AUDIO_SIZE:
            raise HTTPException(status_code=413, detail="Audio file exceeds 25 MB.")

        service = getattr(request.app.state, "speech_service", None)
        if service is None:
            raise HTTPException(
                status_code=503,
                detail="Speech service is not initialized.",
            )

        async with anyio.NamedTemporaryFile(suffix=suffix) as temp_file:
            await temp_file.write(content)
            await temp_file.flush()
            result = await run_in_threadpool(
                service.transcribe, temp_file.name
            )

        return SpeechTranscriptionResponse(
            text=result.text,
            language=result.language,
            language_probability=result.language_probability,
        )
    except HTTPException:
        raise
    except FileNotFoundError:
        raise HTTPException(
            status_code=400,
            detail="Audio file could not be processed.",
        ) from None
    except Exception:
        raise HTTPException(
            status_code=500,
            detail="Failed to transcribe the uploaded audio.",
        ) from None
    finally:
        await file.close()
