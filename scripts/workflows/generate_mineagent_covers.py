#!/usr/bin/env python3
"""Generate 600x800 WebP covers for executable MineAgent media templates."""

from __future__ import annotations

import argparse
import colorsys
import hashlib
import json
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont


ROOT = Path(__file__).resolve().parents[2]
DEFAULT_CATALOG = ROOT / "backend" / "builtin" / "mineagent" / "discover_catalog.json"
DEFAULT_OUTPUT = ROOT / "web" / "public" / "discover" / "workflows"
WIDTH, HEIGHT = 600, 800
FONT_REGULAR = Path(r"C:\Windows\Fonts\msyh.ttc")
FONT_BOLD = Path(r"C:\Windows\Fonts\msyhbd.ttc")
MODALITY_COLOR = {
    "image": (56, 189, 248),
    "video": (167, 139, 250),
    "audio": (52, 211, 153),
}
MODALITY_LABEL = {"image": "IMAGE", "video": "VIDEO", "audio": "AUDIO"}


def font(size: int, bold: bool = False) -> ImageFont.FreeTypeFont | ImageFont.ImageFont:
    path = FONT_BOLD if bold else FONT_REGULAR
    return ImageFont.truetype(str(path), size) if path.exists() else ImageFont.load_default()


def mix(a: tuple[int, int, int], b: tuple[int, int, int], amount: float) -> tuple[int, int, int]:
    return tuple(round(a[i] * (1 - amount) + b[i] * amount) for i in range(3))


def wrap(text: str, draw: ImageDraw.ImageDraw, face: ImageFont.ImageFont, max_width: int, max_lines: int) -> list[str]:
    lines: list[str] = []
    current = ""
    index = 0
    while index < len(text) and len(lines) < max_lines:
        candidate = current + text[index]
        if current and draw.textlength(candidate, font=face) > max_width:
            lines.append(current)
            current = ""
            continue
        current = candidate
        index += 1
    if len(lines) < max_lines and current:
        lines.append(current)
    if index < len(text):
        tail = lines[-1]
        while tail and draw.textlength(tail + "…", font=face) > max_width:
            tail = tail[:-1]
        lines[-1] = tail + "…"
    return lines


def render_media_panel(draw: ImageDraw.ImageDraw, modality: str, accent: tuple[int, int, int], seed: str) -> None:
    panel = (42, 345, 558, 676)
    draw.rounded_rectangle(panel, radius=28, fill=(10, 24, 43, 232), outline=(*accent, 125), width=2)
    draw.rounded_rectangle((66, 370, 210, 398), radius=14, fill=(*accent, 42))
    draw.text((80, 376), f"{MODALITY_LABEL[modality]} OUTPUT", font=font(12, True), fill=(235, 246, 255, 255))

    if modality == "image":
        blocks = [
            (82, 445, 204, 510, "INPUT"),
            (238, 435, 362, 520, "MODEL"),
            (398, 445, 518, 510, "OUTPUT"),
        ]
        for index, (left, top, right, bottom, label) in enumerate(blocks):
            draw.rounded_rectangle((left, top, right, bottom), radius=16, fill=(17, 39, 65, 255), outline=(*accent, 150), width=1)
            draw.text(((left + right) / 2, (top + bottom) / 2), label, font=font(13, True), fill=(232, 245, 255, 255), anchor="mm")
            if index < len(blocks) - 1:
                start_x = right + 4
                end_x = blocks[index + 1][0] - 4
                draw.line((start_x, 478, end_x, 478), fill=(*accent, 190), width=3)
                draw.polygon([(end_x, 478), (end_x - 9, 472), (end_x - 9, 484)], fill=(*accent, 220))
        for offset in range(3):
            draw.rounded_rectangle((94 + offset * 144, 560, 220 + offset * 144, 635), radius=12, fill=(18, 41, 68, 255), outline=(255, 255, 255, 26), width=1)
            for line in range(3):
                y = 578 + line * 14
                draw.rounded_rectangle((108 + offset * 144, y, 182 + offset * 144 - line * 12, y + 5), radius=2, fill=(*accent, 95 + offset * 25))
    elif modality == "video":
        frames = [(76, 444, 226, 552), (226, 444, 376, 552), (376, 444, 526, 552)]
        for index, frame in enumerate(frames):
            draw.rounded_rectangle(frame, radius=16, fill=(17, 38, 64, 255), outline=(*accent, 145), width=2)
            draw.ellipse((frame[0] + 57, frame[1] + 33, frame[0] + 89, frame[1] + 65), fill=(*accent, 85))
            draw.polygon([(frame[0] + 68, frame[1] + 40), (frame[0] + 68, frame[1] + 59), (frame[0] + 83, frame[1] + 49)], fill=(245, 248, 255, 255))
            draw.text((frame[0] + 16, frame[1] + 78), f"0{index + 1}", font=font(12, True), fill=(190, 207, 226, 255))
        draw.line((72, 594, 528, 594), fill=(255, 255, 255, 28), width=4)
        progress = 120 + int(hashlib.sha256(seed.encode()).hexdigest()[:2], 16) % 260
        draw.line((72, 594, 72 + progress, 594), fill=(*accent, 230), width=4)
        draw.ellipse((67 + progress, 586, 83 + progress, 602), fill=(245, 248, 255, 255))
    else:
        center_y = 506
        digest = hashlib.sha256(seed.encode()).digest()
        for index in range(25):
            x = 78 + index * 18
            amplitude = 18 + (digest[index % len(digest)] % 66)
            if index in {11, 12, 13}:
                amplitude = 86
            draw.rounded_rectangle((x, center_y - amplitude, x + 8, center_y + amplitude), radius=4, fill=(*accent, 120 + (index % 4) * 25))
        draw.ellipse((252, 412, 348, 508), fill=(*accent, 48), outline=(*accent, 150), width=2)
        draw.rounded_rectangle((281, 440, 303, 477), radius=11, fill=(230, 245, 255, 255))
        draw.arc((268, 455, 316, 495), 0, 180, fill=(230, 245, 255, 255), width=5)
        draw.line((294, 492, 294, 507), fill=(230, 245, 255, 255), width=5)
        draw.line((278, 507, 310, 507), fill=(230, 245, 255, 255), width=5)

    draw.text((72, 644), "文字输入  +  可选参考素材  →  直接生成", font=font(13), fill=(172, 194, 217, 255))


def render_cover(item: dict, output_dir: Path) -> None:
    snapshot = json.loads(item["snapshotPayloadJson"])
    generation = next(node for node in snapshot["nodes"] if (node.get("metadata") or {}).get("executableTemplate"))
    modality = str(generation["metadata"]["generationMode"])
    accent = MODALITY_COLOR[modality]
    image = Image.new("RGBA", (WIDTH, HEIGHT), (8, 18, 34, 255))
    pixels = image.load()
    top = mix((8, 18, 34), accent, 0.08)
    bottom = mix((12, 27, 48), accent, 0.12)
    for y in range(HEIGHT):
        color = mix(top, bottom, y / (HEIGHT - 1))
        for x in range(WIDTH):
            pixels[x, y] = (*color, 255)

    overlay = Image.new("RGBA", image.size, (0, 0, 0, 0))
    draw = ImageDraw.Draw(overlay)
    for x in range(0, WIDTH, 30):
        draw.line((x, 0, x, HEIGHT), fill=(255, 255, 255, 6), width=1)
    for y in range(0, HEIGHT, 30):
        draw.line((0, y, WIDTH, y), fill=(255, 255, 255, 6), width=1)
    draw.ellipse((-110, 80, 260, 450), fill=(*accent, 34))
    draw.ellipse((360, -130, 760, 270), fill=(*accent, 28))
    image = Image.alpha_composite(image, overlay)
    draw = ImageDraw.Draw(image)

    draw.rounded_rectangle((36, 34, 264, 66), radius=16, fill=(*accent, 45), outline=(*accent, 125), width=1)
    draw.text((50, 41), "AGENT WORKFLOW · MEDIA", font=font(13, True), fill=(235, 245, 255, 255))
    draw.rounded_rectangle((454, 34, 564, 66), radius=16, fill=(*accent, 76), outline=(*accent, 150), width=1)
    draw.text((509, 50), MODALITY_LABEL[modality], font=font(13, True), fill=(250, 252, 255, 255), anchor="mm")

    title = item["title"].replace(" · 可直接生成", "")
    lines = wrap(title, draw, font(35, True), WIDTH - 72, 2)
    y = 102
    for line in lines:
        draw.text((36, y), line, font=font(35, True), fill=(248, 251, 255, 255))
        y += 46
    draw.text((38, y + 8), "可直接生成", font=font(17, True), fill=(*accent, 255))
    draw.text((154, y + 11), "文字输入 · 可选参考 · 真实连线", font=font(14), fill=(166, 188, 212, 255))

    render_media_panel(draw, modality, accent, item["id"])
    draw.line((36, 724, WIDTH - 36, 724), fill=(*accent, 85), width=1)
    draw.text((36, 742), "影策发现广场 · 选择模型与设置后点击生成", font=font(13), fill=(172, 192, 214, 255))
    draw.text((36, 770), "Theme adapted from YT-Proteus-bot/MineAgent-Templates", font=font(11), fill=(102, 126, 150, 255))

    output_dir.mkdir(parents=True, exist_ok=True)
    image.convert("RGB").save(output_dir / Path(item["coverPath"]).name, "WEBP", quality=88, method=6)


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--catalog", type=Path, default=DEFAULT_CATALOG)
    parser.add_argument("--output", type=Path, default=DEFAULT_OUTPUT)
    args = parser.parse_args()
    catalog = json.loads(args.catalog.read_text(encoding="utf-8"))
    for item in catalog["items"]:
        render_cover(item, args.output)
    print(f"generated {len(catalog['items'])} executable MineAgent media covers in {args.output}")


if __name__ == "__main__":
    main()
