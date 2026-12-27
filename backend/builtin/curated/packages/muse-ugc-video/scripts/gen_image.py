"""用 Gemini API 生图，默认模型 Nano Banana Pro。只用 Python 标准库。

用法（在项目文件夹里运行）：
  python3 gen_image.py --prompt-file ref/master_prompt.txt -n 3 -o ref/master.png
  python3 gen_image.py --prompt-file prompts/A01_frame.txt -r ref/master.png -r ref/product.png -o frames/A01.png

参数：
  --prompt / --prompt-file   提示词，二选一
  -r                         参考图，可以写多次，顺序就是提示词里「第一张、第二张参考图」的顺序
  -o                         输出路径；-n 大于 1 时自动加 _1、_2 后缀
  -n                         出几张，默认 1，多张会同时生成
  --aspect                   比例，默认 9:16
  --size                     清晰度 1K / 2K / 4K，默认 2K

配置（环境变量或 ~/.muse-ugc/.env）：
  GEMINI_API_KEY      必填
  GEMINI_BASE_URL     可选，兼容 Gemini 接口格式的其他地址，默认 Google 官方
  GEMINI_IMAGE_MODEL  可选，默认 gemini-3-pro-image-preview（Nano Banana Pro）
"""
import argparse
import base64
import concurrent.futures
import json
import mimetypes
import pathlib
import sys
import time
import urllib.error
import urllib.request

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parent))
from common import require, setting  # noqa: E402

DEFAULT_BASE = "https://generativelanguage.googleapis.com"
DEFAULT_MODEL = "gemini-3-pro-image-preview"
EXT_BY_MIME = {"image/png": ".png", "image/jpeg": ".jpg", "image/webp": ".webp"}


def build_body(prompt, refs, aspect, size):
    parts = []
    for ref in refs:
        mime = mimetypes.guess_type(ref)[0] or "image/png"
        data = base64.b64encode(pathlib.Path(ref).read_bytes()).decode()
        parts.append({"inline_data": {"mime_type": mime, "data": data}})
    parts.append({"text": prompt})
    return {
        "contents": [{"parts": parts}],
        "generationConfig": {
            "responseModalities": ["IMAGE"],
            "imageConfig": {"aspectRatio": aspect, "imageSize": size},
        },
    }


def call(body):
    key = require("GEMINI_API_KEY", "去 Google AI Studio 创建 API Key")
    base = setting("GEMINI_BASE_URL", DEFAULT_BASE).rstrip("/")
    model = setting("GEMINI_IMAGE_MODEL", DEFAULT_MODEL)
    req = urllib.request.Request(
        f"{base}/v1beta/models/{model}:generateContent",
        data=json.dumps(body).encode(),
        headers={"x-goog-api-key": key, "Content-Type": "application/json"},
    )
    with urllib.request.urlopen(req, timeout=300) as resp:
        return json.load(resp)


def extract_image(result):
    texts = []
    for cand in result.get("candidates", []):
        for part in cand.get("content", {}).get("parts", []):
            inline = part.get("inlineData") or part.get("inline_data")
            if inline and inline.get("data"):
                mime = inline.get("mimeType") or inline.get("mime_type") or "image/png"
                return base64.b64decode(inline["data"]), mime
            if part.get("text"):
                texts.append(part["text"])
    reason = result.get("promptFeedback") or [c.get("finishReason") for c in result.get("candidates", [])]
    raise RuntimeError(f"没有返回图片。模型说明：{' '.join(texts)[:300]}；原因：{reason}")


def generate_one(body, out_path, retries=2):
    for attempt in range(retries + 1):
        try:
            data, mime = extract_image(call(body))
            out = out_path.with_suffix(EXT_BY_MIME.get(mime, out_path.suffix))
            out.parent.mkdir(parents=True, exist_ok=True)
            tmp = out.with_suffix(out.suffix + ".part")
            tmp.write_bytes(data)
            tmp.replace(out)
            return out
        except urllib.error.HTTPError as e:
            detail = e.read().decode(errors="replace")[:300]
            if e.code in (401, 403):
                raise SystemExit(f"鉴权失败（{e.code}）：检查 GEMINI_API_KEY，或者账户是否已开通付费。{detail}")
            err = f"HTTP {e.code}: {detail}"
        except Exception as e:  # noqa: BLE001
            err = str(e)
        if attempt < retries:
            print(f"{out_path.name} 第 {attempt + 1} 次失败，重试：{err}", flush=True)
            time.sleep(5 * (attempt + 1))
    raise RuntimeError(f"{out_path.name} 生成失败：{err}")


def main():
    p = argparse.ArgumentParser(description="用 Gemini API 生图（默认 Nano Banana Pro）")
    g = p.add_mutually_exclusive_group(required=True)
    g.add_argument("--prompt")
    g.add_argument("--prompt-file")
    p.add_argument("-r", "--ref", action="append", default=[])
    p.add_argument("-o", "--output", required=True)
    p.add_argument("-n", type=int, default=1)
    p.add_argument("--aspect", default="9:16")
    p.add_argument("--size", default="2K")
    a = p.parse_args()

    prompt = a.prompt if a.prompt else pathlib.Path(a.prompt_file).read_text(encoding="utf-8").strip()
    for ref in a.ref:
        if not pathlib.Path(ref).exists():
            raise SystemExit(f"参考图不存在：{ref}")
    body = build_body(prompt, a.ref, a.aspect, a.size)

    out = pathlib.Path(a.output)
    targets = [out] if a.n == 1 else [out.with_name(f"{out.stem}_{i}{out.suffix}") for i in range(1, a.n + 1)]
    failed = 0
    with concurrent.futures.ThreadPoolExecutor(max_workers=min(a.n, 4)) as pool:
        futures = {pool.submit(generate_one, body, t): t for t in targets}
        for f in concurrent.futures.as_completed(futures):
            try:
                print("已保存", f.result(), flush=True)
            except Exception as e:  # noqa: BLE001
                failed += 1
                print(e, file=sys.stderr, flush=True)
    if failed:
        raise SystemExit(f"{failed} 张没生成出来")


if __name__ == "__main__":
    main()
