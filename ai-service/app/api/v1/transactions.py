from fastapi import APIRouter, HTTPException, Request

from app.schemas.transaction import (
    TransactionExtractionRequest,
    TransactionExtractionResponse,
)


router = APIRouter(prefix="/transactions", tags=["Transactions"])


@router.post(
    "/extract",
    responses={
        503: {"description": "Transaction extraction service is not initialized."},
    },
)
async def extract_transaction(
    payload: TransactionExtractionRequest,
    request: Request,
) -> TransactionExtractionResponse:
    service = getattr(request.app.state, "extraction_service", None)
    if service is None:
        raise HTTPException(
            status_code=503,
            detail="Transaction extraction service is not initialized.",
        )

    result = service.extract(payload.text)
    return TransactionExtractionResponse(
        amount=result.amount,
        transaction_type=result.transaction_type,
        transaction_datetime=result.transaction_datetime,
        description=result.description,
    )
