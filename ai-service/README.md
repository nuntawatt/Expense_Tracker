# AI Service

FastAPI service for the expense tracker: slip OCR, speech-to-text, and transaction extraction from Thai text.

## Setup

```bash
python -m venv .venv
source .venv/bin/activate
pip install -r requirements.txt
uvicorn app.main:app --reload
```

Swagger UI: http://localhost:8000/docs

## Endpoints

| Method | Path | Description |
| --- | --- | --- |
| GET | `/health` | Health check |
| POST | `/api/v1/slips/parse` | Parse a slip image (jpg, png, webp; max 10 MB) |
| POST | `/api/v1/speech/transcribe` | Transcribe audio (max 25 MB) |
| POST | `/api/v1/transactions/extract` | Extract amount, type, and date from text |

## Configuration

| Env var | Default |
| --- | --- |
| `APP_NAME` | `Expense Tracker AI Service` |
| `SPEECH_MODEL_SIZE` | `large-v3-turbo` |
| `SPEECH_DEVICE` | `cpu` |
| `SPEECH_COMPUTE_TYPE` | `int8` |

## Tests

```bash
pytest
```
