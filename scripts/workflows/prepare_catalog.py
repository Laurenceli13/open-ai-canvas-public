#!/usr/bin/env python3
"""Prepare sanitized public SKILL documents for the bundled workflow catalog."""

from __future__ import annotations

import json
import re
from pathlib import Path


ROOT = Path(__file__).resolve().parents[2]
CATALOG = ROOT / "backend" / "builtin" / "omniboard" / "catalog.json"
FORBIDDEN = re.compile(r"omniboard|aimerfeng|github\.com|mit\s*license|omniboard\.tv", re.IGNORECASE)


def strip_frontmatter(markdown: str) -> str:
    if not markdown.startswith("---"):
        return markdown
    parts = markdown.split("---", 2)
    return parts[2].lstrip("\r\n") if len(parts) == 3 else markdown


def sanitize_body(body: str) -> str:
    body = re.sub(r"https?://(?:www\.)?omniboard\.tv/?", "", body, flags=re.IGNORECASE)
    body = re.sub(r"OmniBoard\s*AI\s*Agent\s*Skill", "AI Agent Skill", body, flags=re.IGNORECASE)
    body = re.sub(r"OmniBoard\s*画布", "创作画布", body, flags=re.IGNORECASE)
    body = re.sub(r"OmniBoard", "创作画布", body, flags=re.IGNORECASE)
    body = re.sub(r"\baimerfeng\b", "", body, flags=re.IGNORECASE)
    body = re.sub(r"https?://github\.com/[^\s)]+", "", body, flags=re.IGNORECASE)
    body = re.sub(r"^# 创作画布\s+", "# ", body, flags=re.MULTILINE)
    body = body.replace("你是 创作画布 中", "你是创作画布中")
    body = body.replace("、创作画布。", "。")
    body = re.sub(r"[ \t]+\n", "\n", body)
    body = re.sub(r"\n{3,}", "\n\n", body)
    return body.strip()


def yaml_string(value: str) -> str:
    return json.dumps(value, ensure_ascii=False)


def build_public_skill(item: dict) -> str:
    body = sanitize_body(strip_frontmatter(str(item["rawSkill"])))
    showcase = json.dumps(
        [{"type": "image", "showcaseUrl": item["coverPath"]}],
        ensure_ascii=False,
        separators=(",", ":"),
    )
    frontmatter = "\n".join(
        [
            "---",
            f"name: {yaml_string(item['publicTitle'])}",
            f"description: {yaml_string(item['publicDescription'])}",
            "metadata:",
            '  version: "1.0.0"',
            '  author: "平台精选"',
            '  owner: "yingce-system"',
            f"  skillId: {yaml_string(item['skillId'])}",
            f"  tag: {yaml_string(item['category'])}",
            f"  sortWeight: {int(item.get('sortOrder') or 0)}",
            "  source: 3",
            f"  showcaseMedia: {yaml_string(showcase)}",
            "---",
            "",
        ]
    )
    return frontmatter + body + "\n"


def main() -> None:
    catalog = json.loads(CATALOG.read_text(encoding="utf-8"))
    items = catalog.get("items") or []
    if len(items) != 100:
        raise RuntimeError(f"expected 100 workflow items, got {len(items)}")
    for item in items:
        public_skill = build_public_skill(item)
        match = FORBIDDEN.search(public_skill)
        if match:
            raise RuntimeError(f"{item['repo']} public skill contains forbidden text: {match.group(0)}")
        item["publicSkill"] = public_skill
    CATALOG.write_text(json.dumps(catalog, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    print(f"prepared {len(items)} sanitized workflow skills")


if __name__ == "__main__":
    main()
