#!/usr/bin/env python3
"""Generate deterministic 600x800 WebP covers for Agent blueprint templates."""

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


def font(size: int, bold: bool = False) -> ImageFont.FreeTypeFont | ImageFont.ImageFont:
    path = FONT_BOLD if bold else FONT_REGULAR
    return ImageFont.truetype(str(path), size) if path.exists() else ImageFont.load_default()


def mix(a: tuple[int, int, int], b: tuple[int, int, int], amount: float) -> tuple[int, int, int]:
    return tuple(round(a[i] * (1 - amount) + b[i] * amount) for i in range(3))


def wrap(text: str, draw: ImageDraw.ImageDraw, face: ImageFont.ImageFont, max_width: int, max_lines: int) -> list[str]:
    lines: list[str] = []
    current = ""
    for char in text:
        candidate = current + char
        if current and draw.textlength(candidate, font=face) > max_width:
            lines.append(current)
            current = char
            if len(lines) == max_lines - 1:
                break
        else:
            current = candidate
    remainder_index = sum(len(line) for line in lines)
    if len(lines) < max_lines and remainder_index < len(text):
        tail = text[remainder_index:]
        while tail and draw.textlength(tail + "…", font=face) > max_width:
            tail = tail[:-1]
        lines.append((tail + "…") if len(lines) == max_lines - 1 and remainder_index + len(tail) < len(text) else tail)
    return lines[:max_lines]


def accent_for(item_id: str) -> tuple[int, int, int]:
    hue = int(hashlib.sha256(item_id.encode()).hexdigest()[:4], 16) / 0xFFFF
    red, green, blue = colorsys.hsv_to_rgb(hue, 0.68, 1.0)
    return round(red * 255), round(green * 255), round(blue * 255)


def render_cover(item: dict, output_dir: Path) -> None:
    snapshot = json.loads(item["snapshotPayloadJson"])
    nodes = snapshot["nodes"]
    connections = snapshot["connections"]
    accent = accent_for(item["id"])
    base_top = (8, 18, 34)
    base_bottom = (15, 30, 52)
    image = Image.new("RGBA", (WIDTH, HEIGHT), (*base_top, 255))
    pixels = image.load()
    for y in range(HEIGHT):
        ratio = y / (HEIGHT - 1)
        color = mix(base_top, base_bottom, ratio)
        for x in range(WIDTH):
            pixels[x, y] = (*color, 255)

    overlay = Image.new("RGBA", image.size, (0, 0, 0, 0))
    draw = ImageDraw.Draw(overlay)
    for x in range(0, WIDTH, 30):
        draw.line((x, 0, x, HEIGHT), fill=(255, 255, 255, 7), width=1)
    for y in range(0, HEIGHT, 30):
        draw.line((0, y, WIDTH, y), fill=(255, 255, 255, 7), width=1)
    draw.ellipse((-120, 120, 250, 490), fill=(*accent, 36))
    draw.ellipse((360, -150, 760, 250), fill=(*accent, 24))
    image = Image.alpha_composite(image, overlay)
    draw = ImageDraw.Draw(image)

    draw.rounded_rectangle((36, 34, 244, 66), radius=16, fill=(*accent, 48), outline=(*accent, 130), width=1)
    draw.text((50, 41), "MINEAGENT · BLUEPRINT", font=font(13, True), fill=(235, 245, 255, 255))
    framework = item["tags"][2].upper() if len(item["tags"]) > 2 else "CUSTOM"
    draw.text((WIDTH - 44, 42), framework, font=font(13, True), fill=(190, 210, 230, 255), anchor="ra")

    title = item["title"].replace(" · 编排蓝图", "")
    title_lines = wrap(title, draw, font(35, True), WIDTH - 72, 2)
    title_y = 94
    for line in title_lines:
        draw.text((36, title_y), line, font=font(35, True), fill=(248, 251, 255, 255))
        title_y += 46
    draw.text((38, title_y + 6), "Agent 编排蓝图 · 可预览与复刻", font=font(15), fill=(166, 190, 214, 255))
    draw.text((38, title_y + 33), f"{item['nodeCount']} 个节点 · 保留原始拓扑与关键配置", font=font(14), fill=(126, 151, 177, 255))

    graph_top, graph_bottom = title_y + 78, 716
    graph_left, graph_right = 38, WIDTH - 38
    ordered_nodes = sorted(nodes, key=lambda node: (node["position"]["x"], node["position"]["y"]))
    columns = 4 if len(nodes) >= 7 else 3
    rows = (len(nodes) + columns - 1) // columns
    box_w, box_h = 108, 54
    horizontal_step = (graph_right - graph_left - box_w) / max(columns - 1, 1)
    vertical_step = (graph_bottom - graph_top - box_h) / max(rows - 1, 1)
    mapped: dict[str, tuple[float, float]] = {}
    for index, node in enumerate(ordered_nodes):
        row, column = divmod(index, columns)
        px = graph_left + box_w / 2 + column * horizontal_step
        py = graph_top + box_h / 2 + row * vertical_step
        mapped[node["id"]] = (px, py)

    graph_layer = Image.new("RGBA", image.size, (0, 0, 0, 0))
    graph_draw = ImageDraw.Draw(graph_layer)
    for connection in connections:
        start = mapped[connection["fromNodeId"]]
        end = mapped[connection["toNodeId"]]
        graph_draw.line((*start, *end), fill=(*accent, 125), width=2)
    for node in nodes:
        center_x, center_y = mapped[node["id"]]
        left, top = center_x - box_w / 2, center_y - box_h / 2
        graph_draw.rounded_rectangle((left, top, left + box_w, top + box_h), radius=12, fill=(12, 26, 44, 225), outline=(*accent, 155), width=1)
        label = node["title"].split(" · ")[0]
        while graph_draw.textlength(label, font=font(11, True)) > box_w - 12 and len(label) > 2:
            label = label[:-2] + "…"
        graph_draw.text((center_x, center_y - 1), label, font=font(11, True), fill=(241, 247, 255, 255), anchor="mm")
    image = Image.alpha_composite(image, graph_layer)
    draw = ImageDraw.Draw(image)

    draw.line((36, 738, WIDTH - 36, 738), fill=(*accent, 90), width=1)
    draw.text((36, 752), "结构与配置参考 · 不在影策画布中直接运行 Python / 工具链", font=font(13), fill=(170, 191, 213, 255))
    draw.text((36, 777), "Source: YT-Proteus-bot/MineAgent-Templates", font=font(11), fill=(104, 129, 153, 255))

    output_dir.mkdir(parents=True, exist_ok=True)
    output_path = output_dir / Path(item["coverPath"]).name
    image.convert("RGB").save(output_path, "WEBP", quality=88, method=6)


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--catalog", type=Path, default=DEFAULT_CATALOG)
    parser.add_argument("--output", type=Path, default=DEFAULT_OUTPUT)
    args = parser.parse_args()
    catalog = json.loads(args.catalog.read_text(encoding="utf-8"))
    for item in catalog["items"]:
        render_cover(item, args.output)
    print(f"generated {len(catalog['items'])} Agent blueprint covers in {args.output}")


if __name__ == "__main__":
    main()
