from pathlib import Path
from paddleocr import PaddleOCR
from PIL import Image
import json
import sys
import time

# ==========================================
# Configuration
# ==========================================

BASE_DIR = Path(__file__).resolve().parent

IMAGE_PATH = BASE_DIR / "receipts" / "testv2.png"

OUTPUT_DIR = BASE_DIR.parent / "outputs"


# ==========================================
# Logging
# ==========================================

def log(message: str):
    print(message, flush=True)


# ==========================================
# Image Validation
# ==========================================

def validate_image():
    log("[1/5] Checking image...")

    if not IMAGE_PATH.exists():
        raise FileNotFoundError(
            f"Image not found: {IMAGE_PATH}"
        )

    with Image.open(IMAGE_PATH) as image:
        width, height = image.size

        log(f"Image: {IMAGE_PATH.name}")
        log(f"Image dimensions: {width} x {height}")
        log(f"Image format: {image.format}")

        # จำกัดด้านที่ยาวที่สุดไม่เกิน 1200 pixels
        image.thumbnail((1200, 1200))

        resized_path = OUTPUT_DIR / "test_resized.jpeg"
        OUTPUT_DIR.mkdir(parents=True, exist_ok=True)

        image.convert("RGB").save(
            resized_path,
            format="JPEG",
            quality=90
        )

    log(f"Resized image saved: {resized_path}")

    return resized_path


# ==========================================
# Initialize OCR
# ==========================================

def initialize_ocr():
    log("[2/5] Loading PaddleOCR model...")

    start_time = time.time()

    ocr = PaddleOCR(
        lang="th",
        ocr_version="PP-OCRv5",

        # Lightweight detection model
        text_detection_model_name="PP-OCRv5_mobile_det",

        # Thai recognition model
        text_recognition_model_name="th_PP-OCRv5_mobile_rec",

        device="cpu",

        use_doc_orientation_classify=False,
        use_doc_unwarping=False,
        use_textline_orientation=False,
    )

    log(
        f"Model ready in {time.time() - start_time:.2f}s"
    )

    return ocr


# ==========================================
# OCR Prediction
# ==========================================

def run_ocr(ocr, image_path: Path):
    log("[3/5] Running OCR prediction...")

    start_time = time.time()

    results = ocr.predict(str(image_path))

    log(
        f"Prediction completed in {time.time() - start_time:.2f}s"
    )

    return results


# ==========================================
# Extract OCR Results
# ==========================================

def extract_results(results):
    log("[4/5] Extracting recognized text...")

    extracted_data = []

    for index, result in enumerate(results, start=1):
        data = result.json

        res = data.get("res", {})

        texts = res.get("rec_texts", [])
        scores = res.get("rec_scores", [])

        for text, score in zip(texts, scores):
            extracted_data.append({
                "text": text,
                "confidence": float(score),
            })

    return extracted_data


# ==========================================
# Save Results
# ==========================================

def save_results(extracted_data):
    log("[5/5] Saving OCR results...")

    OUTPUT_DIR.mkdir(parents=True, exist_ok=True)

    output_file = OUTPUT_DIR / "slip_ocr_result.json"

    with output_file.open("w", encoding="utf-8") as file:
        json.dump(
            extracted_data,
            file,
            ensure_ascii=False,
            indent=2
        )

    log(f"Results saved: {output_file}")

    log("\n========== OCR TEXT ==========")

    for index, item in enumerate(extracted_data, start=1):
        print(
            f"{index}. {item['text']} "
            f"(confidence: {item['confidence']:.4f})",
            flush=True
        )


# ==========================================
# Main
# ==========================================

def main():
    try:
        resized_image = validate_image()

        ocr = initialize_ocr()

        results = run_ocr(
            ocr,
            resized_image
        )

        extracted_data = extract_results(results)

        save_results(extracted_data)

        log("\nOCR completed successfully!")

    except Exception as error:
        log(f"\nOCR Error: {error}")
        raise


if __name__ == "__main__":
    main()
