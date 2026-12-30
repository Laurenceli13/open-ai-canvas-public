#!/usr/bin/env python3
"""Build full-depth canvas snapshots for the bundled workflow catalog."""

from __future__ import annotations

import json
import re
from pathlib import Path


ROOT = Path(__file__).resolve().parents[2]
CATALOG = ROOT / "backend" / "builtin" / "omniboard" / "catalog.json"
OUTPUT = ROOT / "backend" / "builtin" / "omniboard" / "discover_catalog.json"
STAMP = "2026-12-30T00:00:00Z"
FORBIDDEN = re.compile(r"omniboard|aimerfeng|github\.com|mit\s*license|omniboard\.tv", re.IGNORECASE)
FRAME_COLORS = ["blue", "green", "violet", "amber", "rose"]
CATEGORY_MEDIA = {
    "film": ("image", "video"),
    "video-audio": ("video", "audio"),
    "commerce": ("image", "video"),
    "education": ("image", "audio"),
    "enterprise": ("image", "video"),
    "architecture": ("image", "video"),
    "strategy": ("image",),
    "workflow": ("image",),
}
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

EXECUTABLE_PILOTS = {
    "character-design": {
        "modality": "image",
        "title": "AI 角色设计工作流 · 可直接生成",
        "description": "直接填写角色文字设定并上传主体、风格参考图，选择图片模型和生成设置后即可生成角色图。",
        "tags": ["影视、动画与故事创作", "角色设计", "可直接生成"],
        "sortOrder": 33,
        "text": "银发女性角色，深蓝战术外套，站在雨夜霓虹街头，电影级写实光影，半身构图，细节清晰。",
    },
    "short-video": {
        "modality": "video",
        "title": "短视频脚本与分镜 · 可直接生成",
        "description": "填写视频创意，上传角色或场景参考图，并可补充参考视频和参考音频，选择视频模型与设置后即可直接生成。",
        "tags": ["影视、动画与故事创作", "短视频", "可直接生成"],
        "sortOrder": 32,
        "text": "一位角色在雨夜霓虹街头行走，镜头缓慢推进，角色回头看向镜头，电影感光影，动作自然连贯。",
    },
    "voiceover-script": {
        "modality": "audio",
        "title": "旁白脚本创作画布 · 可直接生成",
        "description": "填入旁白正文，选择音色和语速后生成配音。支持音频参考的模型还可使用声音样本。",
        "tags": ["视频制作、后期与声音", "旁白配音", "可直接生成"],
        "sortOrder": 31,
        "text": "天刚亮，第一班渡轮就离开了码头。城市还没醒，江面上已经有了今天的第一道光。",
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


def bullets(text: str) -> list[str]:
    return [re.sub(r"^[-*]\s+", "", line).strip() for line in text.splitlines() if re.match(r"^\s*[-*]\s+", line)]


def numbered(text: str) -> list[str]:
    return [re.sub(r"^\d+\.\s*", "", line).strip() for line in text.splitlines() if re.match(r"^\s*\d+\.\s+", line)]


def parse_skill(markdown: str) -> dict[str, list[str] | str]:
    body = body_of(markdown)
    role_section = section(body, "角色")
    role = role_section.split("\n\n", 1)[0].strip() if role_section else ""
    step_matches = re.findall(r"(?m)^\d+\.\s+\*\*(.+?)\*\*(?:[：:]\s*(.*))?$", section(body, "执行步骤"))
    if len(step_matches) != 5:
        raise RuntimeError(f"workflow skill must contain five stages, got {len(step_matches)}")
    steps = [title.strip() for title, _ in step_matches]
    step_details = [detail.strip() or "明确本阶段的输入、产出、风险和待确认问题。" for _, detail in step_matches]
    return {
        "role": role,
        "triggers": bullets(section(body, "触发条件")),
        "inputs": numbered(section(body, "输入")),
        "steps": steps,
        "stepDetails": step_details,
        "principles": bullets(section(body, "执行步骤")),
        "outputs": numbered(section(body, "输出契约")),
        "completion": bullets(section(body, "完成标准")),
    }


def text_node(node_id: str, title: str, content: str, x: float, y: float, width: float = 320, height: float = 280, parent_id: str = "") -> dict:
    node = {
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
    if parent_id:
        node["parentId"] = parent_id
    return node


def frame_node(node_id: str, title: str, x: float, y: float, color: str, width: float = 1080, height: float = 430) -> dict:
    return {
        "id": node_id,
        "type": "frame",
        "title": title,
        "createdAt": STAMP,
        "updatedAt": STAMP,
        "position": {"x": x, "y": y},
        "width": width,
        "height": height,
        "metadata": {"frame": {"collapsed": False, "expandedWidth": width, "expandedHeight": height, "color": color}},
    }


def media_node(node_id: str, kind: str, title: str, prompt: str, x: float, y: float) -> dict:
    return {
        "id": node_id,
        "type": kind,
        "title": title,
        "createdAt": STAMP,
        "updatedAt": STAMP,
        "position": {"x": x, "y": y},
        "width": 360,
        "height": 300,
        "metadata": {"prompt": prompt, "generationMode": kind, "status": "idle"},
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


def media_stage_indices(kind: str, steps: list[str]) -> list[int]:
    keywords = {
        "image": ("视觉", "画面", "分镜", "角色", "场景", "设计", "构图", "美术"),
        "video": ("视频", "剪辑", "镜头", "分镜", "成片", "发布", "动画"),
        "audio": ("声音", "音频", "旁白", "字幕", "配音", "音效", "录音", "音乐"),
    }.get(kind, ())
    matched = [index for index, step in enumerate(steps) if any(keyword in step for keyword in keywords)]
    return matched[:2] or [min(2, len(steps) - 1)]


def build_snapshot(item: dict, parsed: dict[str, list[str] | str]) -> tuple[dict, int]:
    skill_id = item["skillId"]
    prefix = f"wf-{skill_id[3:]}"
    steps = list(parsed["steps"])
    step_details = list(parsed["stepDetails"])
    inputs = list(parsed["inputs"])
    principles = list(parsed["principles"])
    outputs = list(parsed["outputs"])
    completion = list(parsed["completion"])
    role = str(parsed["role"])
    title = item["publicTitle"]
    nodes: list[dict] = []
    connections: list[dict] = []

    inputs_text = "\n".join(f"- {value}" for value in inputs)
    principles_text = "\n".join(f"- {value}" for value in principles)
    outputs_text = "\n".join(f"- {value}" for value in outputs)
    completion_text = "\n".join(f"- {value}" for value in completion)
    goal_id = f"{prefix}-goal"
    inputs_id = f"{prefix}-inputs"
    rules_id = f"{prefix}-rules"
    output_id = f"{prefix}-contract"
    prompt_bank_id = f"{prefix}-prompt-bank"
    risk_id = f"{prefix}-risk"
    deliverable_id = f"{prefix}-deliverable"

    nodes.extend(
        [
            text_node(goal_id, "项目目标与受众", f"# 项目目标\n\n{role}\n\n## 五个阶段\n\n" + "\n".join(f"{index + 1}. {step}" for index, step in enumerate(steps)), 0, 0, 500, 320),
            text_node(inputs_id, "输入材料与约束", f"# 输入材料\n\n{inputs_text}\n\n## 触发场景\n\n" + "\n".join(f"- {value}" for value in parsed["triggers"]), 560, 0, 500, 320),
            text_node(rules_id, "创作原则与审核边界", f"# 创作原则\n\n{principles_text}\n\n## 完成标准\n\n{completion_text}", 1120, 0, 500, 320),
            text_node(output_id, "交付契约", f"# 交付契约\n\n{outputs_text}\n\n输出时必须区分已确认事实、创作假设和待核实信息，并保留来源与审核入口。", 1680, 0, 500, 320),
        ]
    )
    connections.extend([connection(f"{prefix}-c-goal", goal_id, inputs_id), connection(f"{prefix}-c-inputs", inputs_id, rules_id), connection(f"{prefix}-c-rules", rules_id, output_id)])

    stage_ids: list[tuple[str, str, str]] = []
    for index, step in enumerate(steps):
        row, column = divmod(index, 2)
        frame_x = column * 1160
        frame_y = 390 + row * 490
        frame_id = f"{prefix}-stage-{index + 1}-frame"
        input_node = f"{prefix}-stage-{index + 1}-input"
        prompt_node = f"{prefix}-stage-{index + 1}-prompt"
        review_node = f"{prefix}-stage-{index + 1}-review"
        nodes.append(frame_node(frame_id, f"阶段 {index + 1} · {step}", frame_x, frame_y, FRAME_COLORS[index]))
        previous_handoff = f"上一阶段“{steps[index - 1]}”的审核产物；如果尚未填写，先明确标记为待补充。" if index > 0 else "项目目标、输入材料与约束；开始前先确认已知信息和未知项。"
        next_step = steps[index + 1] if index + 1 < len(steps) else "最终交付与发布"
        stage_input_content = (
            f"# 阶段 {index + 1}：{step}\n\n"
            f"## 本阶段任务\n\n{step_details[index]}\n\n"
            f"## 承接输入\n\n{previous_handoff}\n\n"
            f"## 可用输入\n\n{inputs_text}\n\n"
            f"## 开始前检查\n\n- 区分已确认事实、创作假设、待核实信息。\n- 明确本阶段需要交付给下一阶段的产物。\n- 不把占位信息写成真实事实。"
        )
        stage_prompt_content = (
            f"# {step} 创作提示词\n\n"
            f"你是负责《{title}》的创作助手。只完成阶段“{step}”，不要越级代替后续阶段做最终决定。\n\n"
            f"## 角色与目标\n\n{role}\n\n"
            f"## 本阶段任务\n\n{step_details[index]}\n\n"
            f"## 输入与上下文\n\n{previous_handoff}\n\n{inputs_text}\n\n"
            f"## 必须遵守\n\n{principles_text}\n\n"
            f"## 本阶段交付\n\n- 可直接交给下一阶段“{next_step}”继续使用的中间产物。\n- 已确认事实、创作假设和待核实信息清单。\n- 本阶段风险、依据和需要人工确认的事项。\n- 只给出推进本阶段所需的下一步动作。"
        )
        stage_review_content = (
            f"# {step} 审核输出\n\n"
            f"## 本阶段任务\n\n{step_details[index]}\n\n"
            f"## 完成标准\n\n{completion_text}\n\n"
            f"## 交接审核\n\n"
            f"- 本阶段产物是否足以支撑下一阶段“{next_step}”？\n"
            f"- 是否保留了人物、场景、资产、镜头和决定之间的关系？\n"
            f"- 是否明确标出事实、假设、风险和待确认项？\n"
            f"- 是否需要人工确认后才能进入生成或发布？"
        )
        nodes.extend(
            [
                text_node(input_node, f"阶段 {index + 1} · {step} / 输入", stage_input_content, frame_x + 30, frame_y + 55, 320, 330, frame_id),
                text_node(prompt_node, f"阶段 {index + 1} · {step} / 创作", stage_prompt_content, frame_x + 380, frame_y + 55, 320, 330, frame_id),
                text_node(review_node, f"阶段 {index + 1} · {step} / 审核", stage_review_content, frame_x + 730, frame_y + 55, 320, 330, frame_id),
            ]
        )
        connections.extend(
            [
                connection(f"{prefix}-c-s{index + 1}-in", input_node, prompt_node),
                connection(f"{prefix}-c-s{index + 1}-out", prompt_node, review_node),
                connection(f"{prefix}-c-rules-s{index + 1}", rules_id, prompt_node),
            ]
        )
        if index == 0:
            connections.extend([connection(f"{prefix}-c-goal-s1", goal_id, input_node), connection(f"{prefix}-c-inputs-s1", inputs_id, input_node)])
        else:
            connections.append(connection(f"{prefix}-c-s{index}-next", stage_ids[-1][2], input_node))
        stage_ids.append((input_node, prompt_node, review_node))

    last_review = stage_ids[-1][2]
    bottom_y = 1900
    nodes.extend(
        [
            text_node(prompt_bank_id, "可复用提示词与变量", f"# 可复用提示词\n\n主任务：{title}\n\n变量：目标受众、内容目标、已确认素材、约束、未知项、输出渠道。\n\n流程：" + " → ".join(steps) + "\n\n要求：按阶段输出，保留来源、假设、风险和审核点。", 0, bottom_y, 520, 320),
            text_node(risk_id, "风险与事实审核", f"# 风险与事实审核\n\n{principles_text}\n\n## 发布前检查\n\n{completion_text}", 560, bottom_y, 520, 320),
            text_node(deliverable_id, "最终交付清单", f"# 最终交付清单\n\n{outputs_text}\n\n## 验收\n\n{completion_text}\n\n确认目标、受众、渠道、素材来源、审核人与下一步。", 1120, bottom_y, 520, 320),
        ]
    )
    connections.extend(
        [
            connection(f"{prefix}-c-last-risk", last_review, risk_id),
            connection(f"{prefix}-c-risk-deliver", risk_id, deliverable_id),
            connection(f"{prefix}-c-prompt-s3", prompt_bank_id, stage_ids[2][1]),
            connection(f"{prefix}-c-contract-last", output_id, stage_ids[-1][2]),
        ]
    )

    media_kinds = CATEGORY_MEDIA.get(item["category"], ("image",))
    media_ids: list[str] = []
    for index, kind in enumerate(media_kinds):
        media_id = f"{prefix}-media-{kind}"
        media_title = {"image": "关键画面参考", "video": "视频成片预览", "audio": "旁白与声音预览"}[kind]
        stage_refs = media_stage_indices(kind, steps)
        stage_reference = "；".join(
            f"阶段 {stage + 1}「{steps[stage]}」：{step_details[stage].rstrip('。；')}" for stage in stage_refs
        )
        completion_reference = "；".join(item.rstrip("。；") for item in completion[:3])
        prompt = (
            f"根据《{title}》的前四阶段产物，生成{media_title}。"
            f"重点参考：{stage_reference}；保留已确认事实与参考素材，不虚构未确认信息。"
            f"输出前检查：{completion_reference}。"
        )
        nodes.append(media_node(media_id, kind, media_title, prompt, 1680 + index * 400, bottom_y))
        connections.extend([connection(f"{prefix}-c-last-{kind}", last_review, media_id), connection(f"{prefix}-c-{kind}-deliver", media_id, deliverable_id)])
        media_ids.append(media_id)

    project = {
        "id": f"workflow-{skill_id}",
        "title": title,
        "createdAt": STAMP,
        "updatedAt": STAMP,
        "backgroundMode": "dots",
        "showImageInfo": False,
        "viewport": {"x": 80, "y": 80, "k": 0.42},
        "connections": connections,
        "chatSessions": [],
        "activeChatId": None,
        "previsScenes": [],
        "nodes": nodes,
    }
    encoded = json.dumps(project, ensure_ascii=False, separators=(",", ":"))
    match = FORBIDDEN.search(encoded)
    if match:
        raise RuntimeError(f"{item['repo']} template contains forbidden text: {match.group(0)}")
    return project, len(nodes)


def build_executable_snapshot(item: dict, spec: dict) -> tuple[dict, int]:
    skill_id = item["skillId"]
    prefix = f"exec-{skill_id[3:]}"
    modality = spec["modality"]
    text_id = f"{prefix}-text-input"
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
                generation_node(
                    generate_id,
                    "image",
                    "④ 生成图片｜选择模型和设置后点击生成",
                    "根据角色设定绘制一张高完成度角色概念图。突出轮廓、五官、服装材质和标志性配饰，保持人物比例自然。若提供参考图，沿用主体特征和指定的视觉风格。",
                    820,
                    120,
                    640,
                    480,
                ),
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
                generation_node(
                    generate_id,
                    "video",
                    "⑥ 生成视频｜选择模型和设置后点击生成",
                    f"按照 @[node:{text_id}] 拍摄一段连贯的短片。开场交代环境，中段跟随主体动作，结尾停留在关键细节。保持人物、光线和空间连续。若有参考，沿用图片中的主体和场景、视频的运镜和音频的节奏。",
                    920,
                    180,
                    640,
                    440,
                ),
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
                generation_node(
                    generate_id,
                    "audio",
                    "③ 生成音频｜选择模型、音色和设置后点击生成",
                    f"@[node:{text_id}]",
                    500,
                    100,
                    540,
                    340,
                ),
            ]
        )
        connections.extend(
            [
                connection(f"{prefix}-c-text-audio", text_id, generate_id),
                connection(f"{prefix}-c-audio-ref", audio_ref, generate_id),
            ]
        )
        nodes[-1]["metadata"]["audioMuseMode"] = "voice"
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
    featured_order = {slug: index for index, slug in enumerate(FEATURED)}
    output_items = []
    for item in items:
        pilot = EXECUTABLE_PILOTS.get(item["slug"])
        if pilot:
            project, node_count = build_executable_snapshot(item, pilot)
            title = pilot["title"]
            description = pilot["description"]
            tags = pilot["tags"]
            sort_order = pilot["sortOrder"]
        else:
            parsed = parse_skill(item["publicSkill"])
            project, node_count = build_snapshot(item, parsed)
            title = item["publicTitle"]
            description = item["publicDescription"]
            tags = item["tags"]
            if item["slug"] in featured_order:
                sort_order = len(FEATURED) - featured_order[item["slug"]]
            else:
                sort_order = -int(item.get("sortOrder") or 0)
        output_item = {
            "id": f"wfd-{item['skillId'][3:]}",
            "skillId": item["skillId"],
            "title": title,
            "description": description,
            "category": item["categoryLabel"],
            "tags": tags,
            "coverPath": item["coverPath"],
            "nodeCount": node_count,
            "snapshotPayloadJson": json.dumps(project, ensure_ascii=False, separators=(",", ":")),
            "sourceCanvasId": f"OmniBoard:{item['repo']}",
            "sortOrder": sort_order,
        }
        if pilot:
            output_item["executablePilot"] = True
        output_items.append(output_item)
    OUTPUT.write_text(json.dumps({"version": 1, "items": output_items}, ensure_ascii=False, separators=(",", ":")), encoding="utf-8")
    print(f"built {len(output_items)} full-depth workflow templates; nodes={sorted({item['nodeCount'] for item in output_items})}; bytes={OUTPUT.stat().st_size}")


if __name__ == "__main__":
    main()
