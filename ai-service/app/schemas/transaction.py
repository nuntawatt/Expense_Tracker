from datetime import datetime
from decimal import Decimal

from pydantic import BaseModel, ConfigDict, Field


class TransactionExtractionRequest(BaseModel):
    text: str = Field(min_length=1, max_length=10_000)


class TransactionExtractionResponse(BaseModel):
    model_config = ConfigDict(json_encoders={Decimal: str})

    amount: Decimal | None = None
    transaction_type: str | None = None
    transaction_datetime: datetime | None = None
    description: str | None = None
