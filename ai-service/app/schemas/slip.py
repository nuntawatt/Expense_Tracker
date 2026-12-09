from datetime import datetime
from decimal import Decimal

from pydantic import BaseModel, ConfigDict, Field


class SlipParseResponse(BaseModel):
    model_config = ConfigDict(json_encoders={Decimal: str})
    
    provider: str | None = None
    bank: str | None = None
    transaction_type: str | None = None
    status: str | None = None
    sender: str | None = None
    receiver: str | None = None
    merchant: str | None = None
    payment_channel: str | None = None
    amount: Decimal | None = None
    fee: Decimal | None = None
    transaction_datetime: datetime | None = None
    field_confidence: dict[str, float] = Field(default_factory=dict)
