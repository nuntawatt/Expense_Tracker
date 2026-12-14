FROM python:3.12-slim

WORKDIR /app

# System libraries required by OpenCV and PaddleOCR
RUN apt-get update && apt-get install -y --no-install-recommends \
    libgl1 \
    libglib2.0-0 \
    libgomp1 \
    && rm -rf /var/lib/apt/lists/*

ENV PYTHONDONTWRITEBYTECODE=1 \
    PYTHONUNBUFFERED=1

# Install locked dependencies
COPY requirements.lock .

RUN pip install \
    --no-cache-dir \
    --require-hashes \
    --only-binary :all: \
    -r requirements.lock \
    && useradd --create-home --uid 1000 appuser

COPY --chown=appuser:appuser app/ ./app/

USER appuser

EXPOSE 8000

CMD ["uvicorn", "app.main:app", "--host", "0.0.0.0", "--port", "8000"]
