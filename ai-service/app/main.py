from fastapi import FastAPI

from app.api.v1.slips import router as slips_router
from app.api.v1.transactions import router as transactions_router
from app.api.v1.speech import router as speech_router
from app.core.config import settings
from app.core.lifespan import lifespan


API_V1_PREFIX = "/api/v1"

app = FastAPI(
    title=settings.app_name,
    description="OCR and speech services for expense tracking.",
    version="1.0.0",
    lifespan=lifespan,
)

app.include_router(slips_router, prefix=API_V1_PREFIX)
app.include_router(speech_router, prefix=API_V1_PREFIX)
app.include_router(transactions_router, prefix=API_V1_PREFIX)


@app.get("/health")
async def health_check() -> dict[str, str]:
    return {"status": "ok"}
