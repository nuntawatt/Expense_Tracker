from pathlib import Path
from typing import Annotated

import anyio
from fastapi import APIRouter, File, HTTPException, Request, UploadFile
from starlette.concurrency import run_in_threadpool

from app.schemas.slip import SlipParseResponse


router = APIRouter(prefix="/slips", tags=["Slips"])

MAX_FILE_SIZE = 10 * 1024 * 1024
ALLOWED_CONTENT_TYPES = {
    "image/jpeg": {".jpg", ".jpeg"},
    "image/png": {".png"},
    "image/webp": {".webp"},
}


@router.post(
    "/parse",
    responses={
        400: {"description": "Uploaded file is empty or could not be processed."},
        413: {"description": "File size exceeds 10 MB."},
        415: {"description": "Unsupported image format."},
        500: {"description": "Failed to process the uploaded image."},
        503: {"description": "OCR service is not initialized."},
    },
)
async def parse_slip(
    request: Request,
    file: Annotated[UploadFile, File()],
) -> SlipParseResponse:
    try:
        suffix = Path(file.filename or "").suffix.lower()
        allowed_extensions = ALLOWED_CONTENT_TYPES.get(file.content_type or "")
        if allowed_extensions is None or suffix not in allowed_extensions:
            raise HTTPException(
                status_code=415,
                detail="Unsupported image format.",
            )

        content = await file.read(MAX_FILE_SIZE + 1)
        if not content:
            raise HTTPException(status_code=400, detail="Uploaded file is empty.")
        if len(content) > MAX_FILE_SIZE:
            raise HTTPException(status_code=413, detail="File size exceeds 10 MB.")

        service = getattr(request.app.state, "ocr_service", None)
        if service is None:
            raise HTTPException(
                status_code=503,
                detail="OCR service is not initialized.",
            )

        async with anyio.NamedTemporaryFile(suffix=suffix) as temp_file:
            await temp_file.write(content)
            await temp_file.flush()
            result = await run_in_threadpool(service.parse_slip, temp_file.name)

        return SlipParseResponse(
            provider=result.provider,
            bank=result.bank,
            transaction_type=result.transaction_type,
            status=result.status,
            sender=result.sender,
            receiver=result.receiver,
            merchant=result.merchant,
            payment_channel=result.payment_channel,
            amount=result.amount,
            fee=result.fee,
            transaction_datetime=result.transaction_datetime,
            field_confidence=result.field_confidence,
        )
    except HTTPException:
        raise
    except FileNotFoundError:
        raise HTTPException(
            status_code=400,
            detail="Image file could not be processed.",
        ) from None
    except Exception:
        raise HTTPException(
            status_code=500,
            detail="Failed to process the uploaded image.",
        ) from None
    finally:
        await file.close()
