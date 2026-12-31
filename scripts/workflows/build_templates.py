#!/usr/bin/env python3
"""Build executable canvas snapshots for the bundled workflow catalog."""

from __future__ import annotations

import json
import re
from pathlib import Path


ROOT = Path(__file__).resolve().parents[2]
CATALOG = ROOT / "backend" / "builtin" / "omniboard" / "catalog.json"
OUTPUT = ROOT / "backend" / "builtin" / "omniboard" / "discover_catalog.json"
STAMP = "2026-12-30T00:00:00Z"
FORBIDDEN = re.compile(r"omniboard|aimerfeng|github\.com|mit\s*license|omniboard\.tv", re.IGNORECASE)
FEATURED = [
    "ai-storyboard-canvas",
    "ai-comic-drama",
    "ai-script-writing",
    "web-novel-adaptation",
    "short-video",
    "character-design",
    "worldbuilding-canvas",
    "film-director",
    "art-direction",
    "cinematography",
    "animation-pipeline",
    "storyboard-artist",
    "music-video",
    "gaming-trailer",
    "video-production",
    "video-editor",
    "dubbing-workflow",
    "voiceover-script",
    "sound-design",
    "video-subtitles",
    "vfx-shot-planning",
    "ecommerce-content",
    "product-launch",
    "marketing-content",
    "brand-storytelling",
    "copywriting",
    "fashion-content",
    "beauty-content",
    "knowledge-to-video",
    "language-learning-video",
]

AUDIO_SLUGS = {
    "sound-design",
    "voiceover-script",
}

VIDEO_SLUGS = {
    "accessible-video",
    "ai-comic-drama",
    "ai-storyboard-canvas",
    "animation-pipeline",
    "brand-storytelling",
    "case-study-video",
    "cinematography",
    "course-launch",
    "customer-testimonial",
    "developer-docs-video",
    "documentary-storytelling",
    "dubbing-workflow",
    "education-media",
    "employer-branding",
    "event-video",
    "film-director",
    "film-producer",
    "gaming-trailer",
    "government-explainer",
    "healthcare-education",
    "hr-recruiting-video",
    "insurance-explainer",
    "interview-to-video",
    "investor-pitch-video",
    "knowledge-to-video",
    "language-learning-video",
    "livestream-production",
    "marketing-content",
    "motion-graphics",
    "music-video",
    "online-course",
    "product-launch",
    "real-estate-video",
    "saas-demo-video",
    "science-communication",
    "short-video",
    "social-video",
    "storyboard-artist",
    "training-video",
    "ugc-content",
    "vfx-shot-planning",
    "video-editor",
    "video-production",
    "video-subtitles",
    "virtual-production",
    "webinar-content",
    "wedding-video",
    "youtube-production",
}

# These three snapshots were accepted first. Keep their copy and layout intact
# while the rest of the catalog is generated from the same executable contract.
EXECUTABLE_PILOTS = {
    "character-design": {
        "modality": "image",
        "title": "AI 角色设计工作流 · 可直接生成",
        "description": "直接填写角色文字设定并上传主体、风格参考图，选择图片模型和生成设置后即可生成角色图。",
        "tags": ["影视、动画与故事创作", "角色设计", "可直接生成"],
        "sortOrder": 33,
        "text": "银发女性角色，深蓝战术外套，站在雨夜霓虹街头，电影级写实光影，半身构图，细节清晰。",
        "prompt": "根据角色设定绘制一张高完成度角色概念图。突出轮廓、五官、服装材质和标志性配饰，保持人物比例自然。若提供参考图，沿用主体特征和指定的视觉风格。",
    },
    "short-video": {
        "modality": "video",
        "title": "短视频脚本与分镜 · 可直接生成",
        "description": "填写视频创意，上传角色或场景参考图，并可补充参考视频和参考音频，选择视频模型与设置后即可直接生成。",
        "tags": ["影视、动画与故事创作", "短视频", "可直接生成"],
        "sortOrder": 32,
        "text": "一位角色在雨夜霓虹街头行走，镜头缓慢推进，角色回头看向镜头，电影感光影，动作自然连贯。",
        "prompt": "按照 @[node:{text}] 拍摄一段连贯的短片。开场交代环境，中段跟随主体动作，结尾停留在关键细节。保持人物、光线和空间连续。若有参考，沿用图片中的主体和场景、视频的运镜和音频的节奏。",
    },
    "voiceover-script": {
        "modality": "audio",
        "title": "旁白脚本创作画布 · 可直接生成",
        "description": "填入旁白正文，选择音色和语速后生成配音。支持音频参考的模型还可使用声音样本。",
        "tags": ["视频制作、后期与声音", "旁白配音", "可直接生成"],
        "sortOrder": 31,
        "text": "天刚亮，第一班渡轮就离开了码头。城市还没醒，江面上已经有了今天的第一道光。",
        "prompt": "@[node:{text}]",
        "audioMuseMode": "voice",
    },
}


def body_of(markdown: str) -> str:
    if markdown.startswith("---"):
        parts = markdown.split("---", 2)
        if len(parts) == 3:
            return parts[2].lstrip("\r\n")
    return markdown


def section(markdown: str, heading: str) -> str:
    match = re.search(rf"(?ms)^## {re.escape(heading)}\s*\n(.*?)(?=^## |\Z)", markdown)
    return match.group(1).strip() if match else ""


def parse_skill(markdown: str) -> dict[str, object]:
    body = body_of(markdown)
    role_section = section(body, "角色")
    role = role_section.split("\n\n", 1)[0].strip() if role_section else ""
    step_matches = re.findall(r"(?m)^\d+\.\s+\*\*(.+?)\*\*(?:[：:]\s*(.*))?$", section(body, "执行步骤"))
    if len(step_matches) != 5:
        raise RuntimeError(f"workflow skill must contain five stages, got {len(step_matches)}")
    return {"role": role, "steps": [title.strip() for title, _ in step_matches]}


def text_node(node_id: str, title: str, content: str, x: float, y: float, width: float = 420, height: float = 280) -> dict:
    return {
        "id": node_id,
        "type": "text",
        "title": title,
        "createdAt": STAMP,
        "updatedAt": STAMP,
        "position": {"x": x, "y": y},
        "width": width,
        "height": height,
        "metadata": {"content": content, "textFormat": "markdown", "fontSize": 14},
    }


def upload_node(node_id: str, kind: str, title: str, x: float, y: float, width: float, height: float) -> dict:
    return {
        "id": node_id,
        "type": kind,
        "title": title,
        "createdAt": STAMP,
        "updatedAt": STAMP,
        "position": {"x": x, "y": y},
        "width": width,
        "height": height,
        "metadata": {"content": "", "status": "idle", "optionalReference": True},
    }


def generation_node(node_id: str, kind: str, title: str, prompt: str, x: float, y: float, width: float, height: float) -> dict:
    return {
        "id": node_id,
        "type": kind,
        "title": title,
        "createdAt": STAMP,
        "updatedAt": STAMP,
        "position": {"x": x, "y": y},
        "width": width,
        "height": height,
        "metadata": {"content": "", "prompt": prompt, "generationMode": kind, "status": "idle", "manualTitle": True, "executableTemplate": True},
    }


def connection(connection_id: str, source: str, target: str) -> dict:
    return {"id": connection_id, "fromNodeId": source, "toNodeId": target}


def sort_order_of(item: dict) -> int:
    if item["slug"] in FEATURED:
        return len(FEATURED) - FEATURED.index(item["slug"])
    return -int(item.get("sortOrder") or 0)


def modality_of(item: dict) -> str:
    if item["slug"] in AUDIO_SLUGS:
        return "audio"
    if item["slug"] in VIDEO_SLUGS:
        return "video"
    return "image"


def audience_of(item: dict) -> str:
    match = re.match(r"面向(.+?)的", item["publicDescription"])
    return match.group(1) if match else "内容创作者"


def goal_of(parsed: dict[str, object]) -> str:
    match = re.search(r'负责[“"](.+?)[”"]', str(parsed["role"]))
    return match.group(1) if match else ""


def executable_spec(item: dict, parsed: dict[str, object]) -> dict:
    pilot = EXECUTABLE_PILOTS.get(item["slug"])
    if pilot:
        return pilot

    modality = modality_of(item)
    title = item["publicTitle"]
    goal = goal_of(parsed) or title
    steps = list(parsed["steps"])
    audience = audience_of(item)
    step_flow = " → ".join(steps)
    focus = "、".join([steps[0], steps[2], steps[4]])
    if modality == "image":
        text = f"围绕「{title}」，为{audience}创作一张主题视觉图。核心目标：{goal}；重点体现{focus}。画面完整、细节清晰，可直接用于内容发布。"
        prompt = f"根据文字需求和已连接的参考图片，生成一张关于「{title}」的完整视觉成品。核心目标：{goal}；重点处理{focus}。保持主体、风格和构图一致，细节清晰，可直接使用。"
        description = f"直接填写{title}的文字需求，按需上传主体、风格或场景参考图，选择图片模型和生成设置后即可生成。"
    elif modality == "video":
        text = f"围绕「{title}」，为{audience}创作一段主题视频。核心目标：{goal}；按“{step_flow}”组织镜头。节奏清晰、主体连贯，可直接用于发布。"
        prompt = f"按照 @[node:{{text}}] 生成一段关于「{title}」的完整视频。核心目标：{goal}；按“{step_flow}”组织镜头和节奏。保持主体、场景、光线和动作连续，成片自然完整。"
        description = f"直接填写{title}的文字需求，按需上传角色、场景、参考视频或音频，选择视频模型和生成设置后即可生成。"
    else:
        text = f"围绕「{title}」，为{audience}创作一段主题音频。核心目标：{goal}；重点体现{focus}。声音自然、层次清晰，可直接使用。"
        prompt = f"根据以下声音设计需求生成完整音频：@[node:{{text}}]"
        description = f"直接填写{title}的文字需求，按需上传参考音色或声音样本，选择音频模型和生成设置后即可生成。"

    spec = {
        "modality": modality,
        "title": f"{title} · 可直接生成",
        "description": description,
        "tags": [item["categoryLabel"], title, "可直接生成"],
        "sortOrder": sort_order_of(item),
        "text": text,
        "prompt": prompt,
    }
    if modality == "audio":
        spec["audioMuseMode"] = "mix" if item["slug"] == "sound-design" else "voice"
    return spec


def build_executable_snapshot(item: dict, spec: dict) -> tuple[dict, int]:
    skill_id = item["skillId"]
    prefix = f"exec-{skill_id[3:]}"
    modality = spec["modality"]
    text_id = f"{prefix}-text-input"
    prompt = spec["prompt"].replace("{text}", text_id)
    nodes = [text_node(text_id, "① 文字输入｜可直接修改示例", spec["text"], 0, 0, 420, 280)]
    connections: list[dict] = []

    if modality == "image":
        image_one = f"{prefix}-image-ref-subject"
        image_two = f"{prefix}-image-ref-style"
        generate_id = f"{prefix}-image-generate"
        nodes.extend(
            [
                upload_node(image_one, "image", "② 上传主体参考图（可选）", 0, 320, 360, 280),
                upload_node(image_two, "image", "③ 上传风格参考图（可选）", 400, 320, 360, 280),
                generation_node(generate_id, "image", "④ 生成图片｜选择模型和设置后点击生成", prompt, 820, 120, 640, 480),
            ]
        )
        connections.extend(
            [
                connection(f"{prefix}-c-text-image", text_id, generate_id),
                connection(f"{prefix}-c-subject-image", image_one, generate_id),
                connection(f"{prefix}-c-style-image", image_two, generate_id),
            ]
        )
        viewport = {"x": 80, "y": 80, "k": 0.68}
    elif modality == "video":
        image_character = f"{prefix}-image-ref-character"
        image_scene = f"{prefix}-image-ref-scene"
        video_ref = f"{prefix}-video-ref"
        audio_ref = f"{prefix}-audio-ref"
        generate_id = f"{prefix}-video-generate"
        nodes.extend(
            [
                upload_node(image_character, "image", "② 上传角色 / 商品参考图（可选）", 0, 320, 360, 280),
                upload_node(image_scene, "image", "③ 上传场景 / 首帧参考图（可选）", 400, 320, 360, 280),
                upload_node(video_ref, "video", "④ 运镜 / 动作参考视频（可选）", 460, 0, 360, 230),
                upload_node(audio_ref, "audio", "⑤ 声音 / 音乐参考（可选）", 0, 660, 420, 180),
                generation_node(generate_id, "video", "⑥ 生成视频｜选择模型和设置后点击生成", prompt, 920, 180, 640, 440),
            ]
        )
        connections.extend(
            [
                connection(f"{prefix}-c-text-video", text_id, generate_id),
                connection(f"{prefix}-c-character-video", image_character, generate_id),
                connection(f"{prefix}-c-scene-video", image_scene, generate_id),
                connection(f"{prefix}-c-video-ref", video_ref, generate_id),
                connection(f"{prefix}-c-audio-ref", audio_ref, generate_id),
            ]
        )
        viewport = {"x": 80, "y": 80, "k": 0.62}
    else:
        audio_ref = f"{prefix}-audio-ref"
        generate_id = f"{prefix}-audio-generate"
        nodes.extend(
            [
                upload_node(audio_ref, "audio", "② 上传参考音色 / 声音样本（可选）", 0, 320, 360, 180),
                generation_node(generate_id, "audio", "③ 生成音频｜选择模型、音色和设置后点击生成", prompt, 500, 100, 540, 340),
            ]
        )
        connections.extend(
            [
                connection(f"{prefix}-c-text-audio", text_id, generate_id),
                connection(f"{prefix}-c-audio-ref", audio_ref, generate_id),
            ]
        )
        nodes[-1]["metadata"]["audioMuseMode"] = spec.get("audioMuseMode", "voice")
        viewport = {"x": 80, "y": 80, "k": 0.82}

    project = {
        "id": f"workflow-{skill_id}",
        "title": spec["title"],
        "createdAt": STAMP,
        "updatedAt": STAMP,
        "backgroundMode": "dots",
        "showImageInfo": False,
        "viewport": viewport,
        "connections": connections,
        "chatSessions": [],
        "activeChatId": None,
        "previsScenes": [],
        "nodes": nodes,
    }
    encoded = json.dumps(project, ensure_ascii=False, separators=(",", ":"))
    match = FORBIDDEN.search(encoded)
    if match:
        raise RuntimeError(f"{item['repo']} executable template contains forbidden text: {match.group(0)}")
    return project, len(nodes)


def main() -> None:
    catalog = json.loads(CATALOG.read_text(encoding="utf-8"))
    items = catalog.get("items") or []
    if len(items) != 100:
        raise RuntimeError(f"workflow catalog must contain 100 items, got {len(items)}")
    output_items = []
    modality_counts = {"image": 0, "video": 0, "audio": 0}
    for item in items:
        parsed = parse_skill(item["publicSkill"])
        spec = executable_spec(item, parsed)
        project, node_count = build_executable_snapshot(item, spec)
        modality_counts[spec["modality"]] += 1
        output_item = {
            "id": f"wfd-{item['skillId'][3:]}",
            "skillId": item["skillId"],
            "title": spec["title"],
            "description": spec["description"],
            "category": item["categoryLabel"],
            "tags": spec["tags"],
            "coverPath": item["coverPath"],
            "nodeCount": node_count,
            "snapshotPayloadJson": json.dumps(project, ensure_ascii=False, separators=(",", ":")),
            "sourceCanvasId": f"OmniBoard:{item['repo']}",
            "sortOrder": spec["sortOrder"],
            "executableTemplate": True,
        }
        if item["slug"] in EXECUTABLE_PILOTS:
            output_item["executablePilot"] = True
        output_items.append(output_item)
    OUTPUT.write_text(json.dumps({"version": 1, "items": output_items}, ensure_ascii=False, separators=(",", ":")), encoding="utf-8")
    print(f"built {len(output_items)} executable workflow templates; nodes={sorted({item['nodeCount'] for item in output_items})}; kinds={modality_counts}; bytes={OUTPUT.stat().st_size}")


if __name__ == "__main__":
    main()
