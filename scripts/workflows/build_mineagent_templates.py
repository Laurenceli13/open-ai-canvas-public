#!/usr/bin/env python3
"""Build executable media workflow snapshots for the MineAgent theme set."""

from __future__ import annotations

import argparse
import hashlib
import json
from pathlib import Path

from build_templates import STAMP, connection, generation_node, text_node, upload_node


ROOT = Path(__file__).resolve().parents[2]
DEFAULT_OUTPUT = ROOT / "backend" / "builtin" / "mineagent" / "discover_catalog.json"
SOURCE_REPO = "YT-Proteus-bot/MineAgent-Templates"
SOURCE_COMMIT = "7a5d8e9ac511167ddb23855a4658227ba2df2946"
CATEGORY = "Agent 编排"
TEMPLATE_KIND = "executable"
EXPECTED_TEMPLATES = 35

# These media prompts are original adaptations of the public template themes.
# No upstream canvas code, preview code, or project files are copied.
MEDIA_SPECS: dict[str, tuple[str, str, str]] = {
    "生产模板_·_带审批的_RAG_客服": (
        "video",
        "请制作一段 20 秒客服流程演示：用户咨询退款进度，系统识别意图、检索订单知识、生成答复，并在发送前等待人工确认。",
        "展示从用户提问、意图识别、知识检索、答复生成到人工审批和发送的完整链路，突出审批节点。",
    ),
    "开源_·_AutoGen_对话驱动": (
        "video",
        "用三名 AI 角色演示一次小组讨论：主持人拆分议题，研究员提供证据，写手整理结论，最后自动收敛为可发布摘要。",
        "表现多 Agent 对话轮次、主持人协调和最终收敛。",
    ),
    "开源_·_CrewAI_层级模式": (
        "video",
        "演示一个内容团队层级协作：Manager 拆解任务，成员 A 调研，成员 B 撰写，Manager 验收后交付一份品牌方案。",
        "表现经理统筹、成员分工、进度同步和最终验收。",
    ),
    "开源_·_CrewAI_角色流水线": (
        "video",
        "研究员收集资料，写手完成文章，审校指出问题并返修，最后输出结构清晰的行业简报。",
        "用连续镜头表现研究、写作、审校和交付四个阶段。",
    ),
    "开源_·_Dify_Chatflow": (
        "video",
        "用户询问产品退款规则，机器人识别意图、查询知识库、根据条件分支给出答案，无法确认时转人工。",
        "表现对话入口、意图识别、知识检索、条件分支和人工转接。",
    ),
    "开源_·_Flowise_可视化_RAG": (
        "image",
        "制作一张可视化 RAG 架构信息图，展示文档加载、文本切分、向量化、向量库、混合检索和回答生成。",
        "重点表现文档到检索再到答案的数据流。",
    ),
    "开源_·_LangGraph_状态图": (
        "image",
        "绘制一张 LangGraph 状态图信息图，展示规划、ReAct、条件边、工具节点和回到推理节点的循环。",
        "重点表现状态节点、条件分支和循环。",
    ),
    "开源_·_Langflow_线性链": (
        "image",
        "设计一张 Langflow 线性链信息图，展示系统提示词、LLM、输出解析和最终回答。",
        "重点表现清晰简洁的线性流水线。",
    ),
    "开源_·_MetaGPT_软件公司": (
        "video",
        "产品经理写 PRD，架构师设计模块，工程师实现功能，QA 完成验收，团队交付一个待办事项应用。",
        "表现软件公司从需求、设计、编码到测试交付的协作过程。",
    ),
    "开源_·_SmolAgents_代码行动": (
        "video",
        "Agent 为销售数据写一段 Python 分析代码，在沙箱执行后读取图表结果，发现异常并继续修正。",
        "表现写代码、沙箱执行、读取观察、修正和交付分析结论的循环。",
    ),
    "开源_·_n8n_自动化流水线": (
        "video",
        "Webhook 收到新订单后拉取客户数据，AI 判断订单风险，高风险订单通知人工，低风险订单自动写入表格。",
        "表现触发器、接口请求、AI 判断、条件分支和通知写回。",
    ),
    "闭源_·_AWS_Bedrock_Agents": (
        "image",
        "设计一张企业级 AWS Bedrock Agents 架构图，展示 Agent、Action Group、Knowledge Base 和 Guardrails。",
        "重点表现企业安全边界和四类组件协作。",
    ),
    "闭源_·_DeepSeek_Super-agent": (
        "video",
        "多渠道收到同一故障反馈，Router 分派给复现与代码审查 Worker，最后汇总成一份修复建议。",
        "表现消息入口、路由、并行 Worker、结果汇总和报告输出。",
    ),
    "闭源_·_OpenAI_Agent_Builder": (
        "video",
        "用户询问产品文档问题，分流 Agent 判断需要检索，File Search 返回证据，回答 Agent 生成带引用的答复。",
        "表现分流、检索、护栏和回答生成。",
    ),
    "闭源_·_字节_Coze_Bot": (
        "audio",
        "您好，我是智能客服助手。关于订单退款，我已查询到您的申请正在审核中，预计两个工作日内完成，请您留意通知。",
        "",
    ),
    "AutoGen还原": (
        "video",
        "规划者和执行者围绕一个市场分析任务进行多轮对话，规划者拆解步骤，执行者调用沙箱工具，最后输出结论。",
        "表现群聊管理、规划、执行、代码工具和终止判断。",
    ),
    "AutoGPT还原": (
        "video",
        "为一家咖啡店制定一周增长计划，Agent 拆解任务、排序、执行、自我批评并把结果写回记忆，直到目标达成。",
        "表现目标、任务队列、执行、自我批评、记忆和循环终止。",
    ),
    "BabyAGI还原": (
        "image",
        "制作一张 BabyAGI 循环信息图，展示目标、任务池、优先级排序、执行、记忆、新任务生成和队列终止。",
        "重点表现任务循环和优先级排序。",
    ),
    "CAMEL还原": (
        "image",
        "制作一张 CAMEL 双角色对话信息图，展示 AI User 提出要求、AI Assistant 执行、上下文传递、完成判断和结论。",
        "重点表现双角色往复协作。",
    ),
    "ChatDev还原": (
        "video",
        "一个小团队开发番茄钟应用：CEO 提需求，CTO 设计，程序员实现，测试发现问题后返修并交付。",
        "表现软件团队角色接力、测试循环和最终交付。",
    ),
    "Coze还原": (
        "video",
        "用户向品牌客服机器人询问产品尺寸、库存和保养方式，机器人调用知识库与插件后给出完整答复。",
        "表现人设、知识库、插件调用、对话记忆和自然答复。",
    ),
    "CrewAI还原": (
        "image",
        "设计一张 CrewAI 团队协作信息图，展示研究员、分析师、撰写人和汇总节点。",
        "重点表现角色分工和结果汇总。",
    ),
    "Dify还原": (
        "image",
        "制作一张 Dify Workflow 信息图，展示知识检索、LLM、条件分支和最终回答。",
        "重点表现检索、分支与回答。",
    ),
    "Flowise还原": (
        "image",
        "设计一张 Flowise RAG 信息图，展示文档入库、查询索引、检索、上下文拼装和回答。",
        "重点表现文档入库与在线查询两条链路。",
    ),
    "Langflow还原": (
        "image",
        "制作一张 Langflow Prompt 解析信息图，展示 Prompt 模板、模型、输出解析器。",
        "重点表现模板到结构化输出的转换。",
    ),
    "MetaGPT还原": (
        "image",
        "设计一张 MetaGPT 软件公司信息图，展示产品经理 PRD、架构师设计、工程师实现和 QA 验收。",
        "重点表现软件角色协作与交付物。",
    ),
    "n8n还原": (
        "image",
        "制作一张 n8n 自动化流水线信息图，展示触发器、接口调用、条件判断、数据整形、通知和失败处理。",
        "重点表现自动化分支和错误处理。",
    ),
    "OpenHands还原": (
        "video",
        "编码 Agent 收到修复登录页 bug 的任务，先阅读上下文，再思考、执行沙箱命令、检查输出并提交修复说明。",
        "表现上下文读取、思考、命令执行、结果观察和交付。",
    ),
    "Voyager还原": (
        "image",
        "设计一张 Voyager 技能学习信息图，展示自动课程、技能检索、代码执行、成功判断和技能入库。",
        "重点表现学习循环与技能库增长。",
    ),
    "还原_flowise": (
        "image",
        "制作一张 ReAct 搜索 Agent 信息图，展示任务规划、搜索工具、观察复核、收敛判断和格式化输出。",
        "重点表现搜索循环和结论收敛。",
    ),
    "deepseek_harness": (
        "image",
        "设计一张 DeepSeek Harness 架构信息图，展示技能清单、提示词装配、Agent 循环、工具审批、沙箱执行和上下文压缩。",
        "重点表现运行时、安全审批与持久化。",
    ),
    "react": (
        "image",
        "制作一张 ReAct Agent 信息图，展示 Agent 推理、工具调用、观察、MCP 工具和循环返回。",
        "重点表现 Thought-Action-Observation 循环。",
    ),
    "yuantu_foundry": (
        "image",
        "设计一张 YuanTu Foundry 工作台信息图，展示任务调度、ReAct、MCP、浏览器、HTTP、文档工具和人工审批。",
        "重点表现多工具调度与人工审批。",
    ),
    "工具搜索验证": (
        "image",
        "制作一张工具搜索验证信息图，展示任务规划、搜索工具、观察复核、收敛判断和格式化输出。",
        "重点表现搜索验证闭环。",
    ),
    "测试1": (
        "audio",
        "这是一段用于验证语音生成与播放流程的测试音频。请检查音量、停顿、清晰度和整体节奏是否自然。",
        "",
    ),
}


def description_of(title: str, modality: str) -> str:
    if modality == "image":
        return f"填写「{title}」的文字需求，按需上传主体、风格或场景参考图，选择图片模型和生成设置后即可直接生成。"
    if modality == "video":
        return f"填写「{title}」的脚本或场景需求，按需上传角色、场景参考图、参考视频或音频，选择视频模型和生成设置后即可直接生成。"
    return f"填写「{title}」的朗读文本，选择音色、语速和音频模型后即可直接生成；支持声音参考的模型还可上传音频样本。"


def prompt_of(name: str, modality: str, focus: str) -> str:
    if modality == "image":
        return (
            f"根据 @[node:{{text}}] 创作一张关于「{name}」的高完成度视觉说明图。{focus}"
            "用清晰的信息层级、流程模块和连接关系表现关键步骤，画面现代、专业、细节清晰。若提供参考图，沿用主体与视觉风格。"
        )
    if modality == "video":
        return (
            f"根据 @[node:{{text}}] 制作一段关于「{name}」的完整演示短片。{focus}"
            "按开场目标、过程演示、结果交付推进，镜头连贯、动作自然。若提供参考，沿用图片中的主体与场景、视频的运镜和音频的节奏。"
        )
    return "@[node:{text}]"


def build_snapshot(item: dict, name: str, modality: str, sample_text: str, focus: str) -> tuple[dict, int]:
    digest = hashlib.sha256(f"mineagent:{item['slug']}".encode()).hexdigest()[:16]
    prefix = f"exec-ma-{digest}"
    text_id = f"{prefix}-text-input"
    prompt = prompt_of(name, modality, focus).replace("{text}", text_id)
    nodes = [text_node(text_id, "① 文字输入｜可直接修改示例", sample_text, 0, 0, 420, 280)]
    nodes[0]["metadata"]["composerContent"] = sample_text
    nodes[0]["metadata"]["prompt"] = sample_text
    connections: list[dict] = []

    if modality == "image":
        subject_id = f"{prefix}-image-ref-subject"
        style_id = f"{prefix}-image-ref-style"
        generate_id = f"{prefix}-image-generate"
        nodes.extend(
            [
                upload_node(subject_id, "image", "② 上传主体参考图（可选）", 0, 320, 360, 280),
                upload_node(style_id, "image", "③ 上传风格参考图（可选）", 400, 320, 360, 280),
                generation_node(generate_id, "image", "④ 生成图片｜选择模型和设置后点击生成", prompt, 820, 120, 640, 480),
            ]
        )
        connections.extend(
            [
                connection(f"{prefix}-c-text-image", text_id, generate_id),
                connection(f"{prefix}-c-subject-image", subject_id, generate_id),
                connection(f"{prefix}-c-style-image", style_id, generate_id),
            ]
        )
        viewport = {"x": 80, "y": 80, "k": 0.68}
    elif modality == "video":
        character_id = f"{prefix}-image-ref-character"
        scene_id = f"{prefix}-image-ref-scene"
        video_ref_id = f"{prefix}-video-ref"
        audio_ref_id = f"{prefix}-audio-ref"
        generate_id = f"{prefix}-video-generate"
        nodes.extend(
            [
                upload_node(character_id, "image", "② 上传角色 / 主体参考图（可选）", 0, 320, 360, 280),
                upload_node(scene_id, "image", "③ 上传场景 / 首帧参考图（可选）", 400, 320, 360, 280),
                upload_node(video_ref_id, "video", "④ 运镜 / 动作参考视频（可选）", 460, 0, 360, 230),
                upload_node(audio_ref_id, "audio", "⑤ 声音 / 音乐参考（可选）", 0, 660, 420, 180),
                generation_node(generate_id, "video", "⑥ 生成视频｜选择模型和设置后点击生成", prompt, 920, 180, 640, 440),
            ]
        )
        connections.extend(
            [
                connection(f"{prefix}-c-text-video", text_id, generate_id),
                connection(f"{prefix}-c-character-video", character_id, generate_id),
                connection(f"{prefix}-c-scene-video", scene_id, generate_id),
                connection(f"{prefix}-c-video-ref", video_ref_id, generate_id),
                connection(f"{prefix}-c-audio-ref", audio_ref_id, generate_id),
            ]
        )
        viewport = {"x": 80, "y": 80, "k": 0.62}
    else:
        audio_ref_id = f"{prefix}-audio-ref"
        generate_id = f"{prefix}-audio-generate"
        nodes.extend(
            [
                upload_node(audio_ref_id, "audio", "② 上传参考音色 / 声音样本（可选）", 0, 320, 360, 180),
                generation_node(generate_id, "audio", "③ 生成音频｜选择模型、音色和设置后点击生成", prompt, 500, 100, 540, 340),
            ]
        )
        nodes[-1]["metadata"]["audioMuseMode"] = "voice"
        connections.extend(
            [
                connection(f"{prefix}-c-text-audio", text_id, generate_id),
                connection(f"{prefix}-c-audio-ref", audio_ref_id, generate_id),
            ]
        )
        viewport = {"x": 80, "y": 80, "k": 0.82}

    return {
        "id": f"workflow-wf-ma-{digest}",
        "title": f"{name} · 可直接生成",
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
    }, len(nodes)


def category_order(slug: str) -> tuple[int, str]:
    if slug == "生产模板_·_带审批的_RAG_客服":
        group = 0
    elif slug.startswith("开源_·_"):
        group = 1
    elif slug.startswith("闭源_·_"):
        group = 2
    elif slug.endswith("还原") or slug == "还原_flowise":
        group = 3
    else:
        group = 4
    return group, slug


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("source", type=Path, help="Path to a MineAgent-Templates checkout")
    parser.add_argument("--output", type=Path, default=DEFAULT_OUTPUT)
    args = parser.parse_args()

    template_dirs = sorted(
        [path for path in args.source.iterdir() if path.is_dir() and (path / "meta.json").exists()],
        key=lambda path: category_order(path.name),
    )
    if len(template_dirs) != EXPECTED_TEMPLATES:
        raise RuntimeError(f"MineAgent templates = {len(template_dirs)}, want {EXPECTED_TEMPLATES}")
    missing = sorted({path.name for path in template_dirs} - set(MEDIA_SPECS))
    extra = sorted(set(MEDIA_SPECS) - {path.name for path in template_dirs})
    if missing or extra:
        raise RuntimeError(f"media spec mismatch: missing={missing}, extra={extra}")

    items = []
    modality_counts = {"image": 0, "video": 0, "audio": 0}
    node_total = 0
    connection_total = 0
    for index, directory in enumerate(template_dirs):
        meta = json.loads((directory / "meta.json").read_text(encoding="utf-8"))
        slug = str(meta.get("slug") or directory.name).strip()
        name = str(meta.get("name") or slug).strip()
        framework = str(meta.get("framework") or "custom").strip()
        mode = str(meta.get("mode") or "").strip()
        modality, sample_text, focus = MEDIA_SPECS[slug]
        item = {
            "slug": slug,
            "name": name,
            "framework": framework,
            "mode": mode,
        }
        project, node_count = build_snapshot(item, name, modality, sample_text, focus)
        digest = hashlib.sha256(f"mineagent:{slug}".encode()).hexdigest()[:16]
        tags = [CATEGORY, name, modality, "可直接生成"]
        if framework:
            tags.append(framework)
        if mode:
            tags.append(mode)
        items.append(
            {
                "id": f"wfd-ma-{digest}",
                "skillId": f"wf-ma-{digest}",
                "title": f"{name} · 可直接生成",
                "description": description_of(name, modality),
                "category": CATEGORY,
                "tags": tags[:4],
                "coverPath": f"/discover/workflows/mineagent-{digest}.webp",
                "nodeCount": node_count,
                "snapshotPayloadJson": json.dumps(project, ensure_ascii=False, separators=(",", ":")),
                "sourceCanvasId": f"MineAgent:{slug}",
                "sourceUserId": "YT-Proteus-bot",
                "sourceUrl": f"https://github.com/{SOURCE_REPO}/tree/main/templates/{slug}",
                "sortOrder": 34 - index,
                "templateKind": TEMPLATE_KIND,
                "executableTemplate": True,
            }
        )
        modality_counts[modality] += 1
        node_total += node_count
        connection_total += len(project["connections"])

    catalog = {
        "version": 1,
        "source": {
            "repository": SOURCE_REPO,
            "commit": SOURCE_COMMIT,
            "license": "no repository-level license",
            "usage": "template themes only; executable media prompts and canvas snapshots are original adaptations",
        },
        "items": items,
    }
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(catalog, ensure_ascii=False, separators=(",", ":")), encoding="utf-8")
    print(
        f"built {len(items)} executable MineAgent media templates; kinds={modality_counts}; "
        f"nodes={node_total}; connections={connection_total}; bytes={args.output.stat().st_size}"
    )


if __name__ == "__main__":
    main()
