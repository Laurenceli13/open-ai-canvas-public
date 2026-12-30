#!/usr/bin/env python3
"""Generate workflow cover images with ChatGPT2API and compress them to WebP."""

from __future__ import annotations

import argparse
import base64
import concurrent.futures
import io
import json
import os
import sys
import time
import urllib.error
import urllib.request
from pathlib import Path

from PIL import Image


ROOT = Path(__file__).resolve().parents[2]
DEFAULT_CATALOG = ROOT / "backend" / "builtin" / "omniboard" / "catalog.json"
DEFAULT_OUTPUT = ROOT / "web" / "public" / "discover" / "workflows"
DEFAULT_BASE_URL = "https://chatgpt2.linkofai.com/v1"
DEFAULT_MODEL = "gpt-image-2.6-sunburst"
TARGET_SIZE = (600, 800)
MAX_BYTES = 60 * 1024


def parse_args() -> argparse.Namespace:
    parser = argparse.ArgumentParser()
    parser.add_argument("--catalog", type=Path, default=DEFAULT_CATALOG)
    parser.add_argument("--output", type=Path, default=DEFAULT_OUTPUT)
    parser.add_argument("--base-url", default=os.getenv("CHATGPT2_BASE_URL", DEFAULT_BASE_URL))
    parser.add_argument("--model", default=os.getenv("CHATGPT2_IMAGE_MODEL", DEFAULT_MODEL))
    parser.add_argument("--workers", type=int, default=3)
    parser.add_argument("--limit", type=int, default=0)
    parser.add_argument("--slug", action="append", default=[])
    parser.add_argument("--force", action="store_true")
    parser.add_argument("--dry-run", action="store_true")
    return parser.parse_args()


def api_key() -> str:
    key = os.getenv("CHATGPT2_API_KEY", "").strip()
    if not key:
        raise RuntimeError("缺少环境变量 CHATGPT2_API_KEY")
    return key


def request_json(url: str, payload: dict, key: str, timeout: int = 240) -> dict:
    data = json.dumps(payload, ensure_ascii=False).encode("utf-8")
    request = urllib.request.Request(
        url,
        data=data,
        method="POST",
        headers={
            "Authorization": f"Bearer {key}",
            "Content-Type": "application/json",
            "Accept": "application/json",
        },
    )
    with urllib.request.urlopen(request, timeout=timeout) as response:
        body = response.read()
    return json.loads(body.decode("utf-8"))


def extract_image_bytes(payload: dict, key: str) -> bytes:
    candidates = payload.get("data")
    if isinstance(candidates, dict):
        candidates = candidates.get("data") or candidates.get("images")
    if not isinstance(candidates, list) or not candidates:
        raise RuntimeError("上游响应没有 data 图片")
    item = candidates[0] if isinstance(candidates[0], dict) else {}
    encoded = str(item.get("b64_json") or item.get("b64") or "").strip()
    if encoded:
        if encoded.startswith("data:"):
            encoded = encoded.split(",", 1)[1]
        return base64.b64decode(encoded)
    url = str(item.get("url") or payload.get("url") or "").strip()
    if not url:
        raise RuntimeError("上游响应缺少 b64_json 和 url")
    request = urllib.request.Request(url, headers={"Accept": "image/*"})
    with urllib.request.urlopen(request, timeout=180) as response:
        return response.read()


def encode_cover(raw: bytes) -> bytes:
    with Image.open(io.BytesIO(raw)) as source:
        image = source.convert("RGB")
        width, height = image.size
        target_ratio = TARGET_SIZE[0] / TARGET_SIZE[1]
        current_ratio = width / height
        if current_ratio > target_ratio:
            crop_width = int(height * target_ratio)
            left = (width - crop_width) // 2
            image = image.crop((left, 0, left + crop_width, height))
        elif current_ratio < target_ratio:
            crop_height = int(width / target_ratio)
            top = (height - crop_height) // 2
            image = image.crop((0, top, width, top + crop_height))
        image = image.resize(TARGET_SIZE, Image.Resampling.LANCZOS)
        for quality in (84, 80, 76, 72, 68, 64, 60, 56, 52, 48, 44, 40):
            output = io.BytesIO()
            image.save(output, format="WEBP", quality=quality, method=6, optimize=True)
            data = output.getvalue()
            if len(data) <= MAX_BYTES:
                return data
        raise RuntimeError(f"无法压缩到 {MAX_BYTES} 字节以内")


def generate_one(item: dict, args: argparse.Namespace, key: str) -> tuple[str, str]:
    slug = str(item["slug"])
    output = args.output / f"{slug}.webp"
    if output.exists() and not args.force:
        return slug, "skip"
    if args.dry_run:
        return slug, "dry-run"
    payload = {
        "model": args.model,
        "prompt": item["visualPrompt"],
        "n": 1,
        "size": "1024x1536",
        "quality": "high",
        "response_format": "b64_json",
        "output_format": "webp",
    }
    last_error: Exception | None = None
    for attempt in range(1, 4):
        try:
            response = request_json(f"{args.base_url.rstrip('/')}/images/generations", payload, key)
            raw = extract_image_bytes(response, key)
            cover = encode_cover(raw)
            output.parent.mkdir(parents=True, exist_ok=True)
            temporary = output.with_suffix(".webp.tmp")
            temporary.write_bytes(cover)
            temporary.replace(output)
            return slug, f"{len(cover) // 1024}KB"
        except (OSError, ValueError, RuntimeError, urllib.error.URLError) as error:
            last_error = error
            time.sleep(attempt * 3)
    raise RuntimeError(f"{slug} 生成失败：{last_error}")


def main() -> int:
    args = parse_args()
    catalog = json.loads(args.catalog.read_text(encoding="utf-8"))
    items = list(catalog.get("items") or [])
    if args.slug:
        wanted = set(args.slug)
        items = [item for item in items if item.get("slug") in wanted]
    if args.limit > 0:
        items = items[: args.limit]
    key = "" if args.dry_run else api_key()
    completed = 0
    failures: list[str] = []
    with concurrent.futures.ThreadPoolExecutor(max_workers=max(1, args.workers)) as pool:
        futures = {pool.submit(generate_one, item, args, key): item["slug"] for item in items}
        for future in concurrent.futures.as_completed(futures):
            slug = futures[future]
            try:
                _, status = future.result()
                completed += 1
                print(f"[{completed}/{len(items)}] {slug}: {status}", flush=True)
            except Exception as error:  # noqa: BLE001 - report each cover without stopping the batch
                failures.append(f"{slug}: {error}")
                print(f"[FAIL] {slug}: {error}", file=sys.stderr, flush=True)
    if failures:
        print("\n".join(failures), file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
