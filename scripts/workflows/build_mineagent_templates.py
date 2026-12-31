#!/usr/bin/env python3
"""Build editable Agent blueprint snapshots from a MineAgent-Templates checkout."""

from __future__ import annotations

import argparse
import hashlib
import json
import re
from pathlib import Path


ROOT = Path(__file__).resolve().parents[2]
DEFAULT_OUTPUT = ROOT / "backend" / "builtin" / "mineagent" / "discover_catalog.json"
SOURCE_REPO = "YT-Proteus-bot/MineAgent-Templates"
SOURCE_COMMIT = "7a5d8e9ac511167ddb23855a4658227ba2df2946"
STAMP = "2026-12-30T00:00:00Z"
CATEGORY = "Agent 编排"
TEMPLATE_KIND = "agent-blueprint"
EXPECTED_TEMPLATES = 35
EXPECTED_NODES = 263
EXPECTED_CONNECTIONS = 261
SECRET_KEY = re.compile(r"(?:api[_-]?key|access[_-]?token|refresh[_-]?token|secret|password|authorization|cookie)", re.IGNORECASE)

KIND_GUIDES = {
    "agent": "具备推理与工具使用能力的执行单元。",
    "browser": "操作浏览器完成页面读取或交互。",
    "code_interpreter": "在受限沙箱中执行 Python 代码并返回结果。",
    "condition": "根据表达式结果选择后续分支。",
    "context_builder": "汇总检索结果与对话上下文。",
    "critic": "审查上游结果并给出问题、评分或修改建议。",
    "doc_loader": "加载文档并作为知识输入。",
    "embedding": "将文本转换为向量表示。",
    "error_handler": "捕获错误并提供降级、重试或终止路径。",
    "format_observations": "整理多轮观察记录并形成清晰上下文。",
    "formatter": "将结果整理为指定结构或输出格式。",
    "group_chat": "协调多 Agent 群聊并推动结果收敛。",
    "guardrail": "对输入、输出或关键操作执行安全与合规约束。",
    "http_request": "发起 HTTP 请求并处理响应。",
    "human_approval": "在关键动作前等待人工确认。",
    "hybrid_retriever": "融合关键词检索与向量检索结果。",
    "input": "接收任务输入，作为工作流起点。",
    "intent_recognizer": "识别用户意图并决定后续路由。",
    "kv_store": "按键读写中间状态与结果。",
    "llm": "调用大模型完成生成、分析或判断。",
    "mcp_tool": "通过 MCP 调用外部工具。",
    "memory": "保存短期状态或长期记忆，供后续节点读取。",
    "merger": "合并多路输入并生成汇总结果。",
    "observation": "整理工具执行后的观察结果。",
    "output": "汇总上游结果并形成最终交付。",
    "planner": "把目标拆解为有序步骤或执行计划。",
    "prompt": "构造可复用的提示词模板。",
    "query_rewrite": "改写用户查询以提升检索效果。",
    "rag_retriever": "从知识库检索与问题相关的上下文。",
    "reranker": "对候选检索结果重新排序。",
    "review_observation": "复核观察结果是否足以支持下一步判断。",
    "router": "根据意图或条件把任务分流到一个或多个分支。",
    "self_check": "检查当前结果是否满足目标与约束。",
    "shell": "在受限环境中执行命令。",
    "skill": "加载、管理或写入可复用技能定义。",
    "summarizer": "压缩或总结长上下文。",
    "supervisor": "统筹多个下属 Agent、分派任务并验收结果。",
    "system_prompt": "装配系统提示词与角色约束。",
    "text_splitter": "将长文档切分为适合检索的片段。",
    "tool": "调用外部工具并返回观察结果。",
    "vector_indexer": "把文档向量写入索引。",
    "vector_store": "读写向量数据库。",
    "worker": "按指定角色完成子任务并回传结果。",
}


def category_of(slug: str) -> str:
    if slug.startswith("开源_·_"):
        return "开源项目架构"
    if slug.startswith("闭源_·_"):
        return "闭源产品架构"
    if slug == "生产模板_·_带审批的_RAG_客服":
        return "生产与场景"
    if slug.endswith("还原") or slug == "还原_flowise":
        return "经典 Agent 与平台还原"
    return "专项与实验"


def order_of(slug: str) -> tuple[int, str]:
    rank = {
        "生产与场景": 0,
        "开源项目架构": 1,
        "闭源产品架构": 2,
        "经典 Agent 与平台还原": 3,
        "专项与实验": 4,
    }
    return rank[category_of(slug)], slug


def clean_params(raw: object) -> dict[str, object]:
    if not isinstance(raw, dict):
        return {}
    cleaned: dict[str, object] = {}
    for key, value in raw.items():
        if SECRET_KEY.search(str(key)) or value in (None, "", [], {}):
            continue
        cleaned[str(key)] = value
    return cleaned


def node_content(node: dict, kind: str, label: str) -> str:
    data = node.get("data") or {}
    description = str(data.get("description") or "").strip()
    parts = [
        f"**节点类型** `{kind} · {label}`",
        f"**职责** {description or KIND_GUIDES[kind]}",
    ]
    params = clean_params(data.get("params"))
    if params:
        parts.extend(
            [
                "**关键配置**",
                "```json",
                json.dumps(params, ensure_ascii=False, indent=2),
                "```",
            ]
        )
    if kind == "output":
        parts.append("**说明** 本蓝图保留编排结构与关键配置，未复制上游 Python 源码，不能在影策画布中直接执行 Agent 循环或工具调用。")
    return "\n\n".join(parts)


def build_template(directory: Path, sort_order: int) -> tuple[dict, int, int]:
    meta = json.loads((directory / "meta.json").read_text(encoding="utf-8"))
    canvas = json.loads((directory / "canvas.json").read_text(encoding="utf-8"))
    slug = str(meta.get("slug") or directory.name).strip()
    name = str(meta.get("name") or slug).strip()
    framework = str(meta.get("framework") or "custom").strip()
    mode = str(meta.get("mode") or "").strip()
    digest = hashlib.sha256(f"mineagent:{slug}".encode()).hexdigest()[:16]

    source_nodes = canvas.get("nodes") or []
    source_edges = canvas.get("edges") or []
    xs = [float((node.get("position") or {}).get("x") or 0) for node in source_nodes]
    ys = [float((node.get("position") or {}).get("y") or 0) for node in source_nodes]
    min_x, min_y = min(xs), min(ys)

    nodes = []
    for node in source_nodes:
        data = node.get("data") or {}
        kind = str(data.get("kind") or "agent").strip()
        if kind not in KIND_GUIDES:
            raise RuntimeError(f"{slug}: missing guide for node kind {kind!r}")
        label = str(data.get("label") or data.get("name") or kind).strip()
        content = node_content(node, kind, label)
        position = node.get("position") or {}
        nodes.append(
            {
                "id": str(node["id"]),
                "type": "text",
                "title": f"{label} · {kind}",
                "createdAt": STAMP,
                "updatedAt": STAMP,
                "position": {
                    "x": round(80 + (float(position.get("x") or 0) - min_x) * 0.8),
                    "y": round(80 + (float(position.get("y") or 0) - min_y) * 0.8),
                },
                "width": 360,
                "height": 280,
                "metadata": {
                    "content": content,
                    "composerContent": content,
                    "prompt": content,
                    "textFormat": "markdown",
                    "fontSize": 14,
                    "status": "idle",
                    "blueprintReference": True,
                },
            }
        )

    connections = [
        {
            "id": f"ma-{digest}-c-{index}",
            "fromNodeId": str(edge["source"]),
            "toNodeId": str(edge["target"]),
        }
        for index, edge in enumerate(source_edges, 1)
    ]
    title = f"{name} · 编排蓝图"
    description = (
        f"基于 {SOURCE_REPO} 的公开结构整理「{name}」Agent 编排蓝图，保留原始节点、连线与关键配置，"
        "适合架构学习、方案讨论和二次设计。未复制上游 Python 源码，不能在影策画布中直接执行 Agent 循环、工具调用或代码。"
    )
    tags = [CATEGORY, category_of(slug), framework]
    if mode:
        tags.append(mode)
    tags.append("编排蓝图")
    project = {
        "id": f"workflow-mineagent-{digest}",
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
    item = {
        "id": f"wfd-ma-{digest}",
        "title": title,
        "description": description,
        "category": CATEGORY,
        "tags": tags,
        "coverPath": f"/discover/workflows/mineagent-{digest}.webp",
        "nodeCount": len(nodes),
        "snapshotPayloadJson": json.dumps(project, ensure_ascii=False, separators=(",", ":")),
        "sourceCanvasId": f"MineAgent:{slug}",
        "sourceUserId": "YT-Proteus-bot",
        "sourceUrl": f"https://github.com/{SOURCE_REPO}/tree/main/templates/{slug}",
        "sortOrder": sort_order,
        "templateKind": TEMPLATE_KIND,
        "executableTemplate": False,
    }
    return item, len(nodes), len(connections)


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("source", type=Path, help="Path to a MineAgent-Templates checkout")
    parser.add_argument("--output", type=Path, default=DEFAULT_OUTPUT)
    args = parser.parse_args()

    template_dirs = sorted(
        [path for path in args.source.iterdir() if path.is_dir() and (path / "canvas.json").exists() and (path / "meta.json").exists()],
        key=lambda path: order_of(path.name),
    )
    if len(template_dirs) != EXPECTED_TEMPLATES:
        raise RuntimeError(f"MineAgent templates = {len(template_dirs)}, want {EXPECTED_TEMPLATES}")

    items = []
    node_total = 0
    connection_total = 0
    for index, directory in enumerate(template_dirs):
        item, node_count, connection_count = build_template(directory, 34 - index)
        items.append(item)
        node_total += node_count
        connection_total += connection_count
    if node_total != EXPECTED_NODES or connection_total != EXPECTED_CONNECTIONS:
        raise RuntimeError(f"unexpected graph totals: nodes={node_total}, connections={connection_total}")

    catalog = {
        "version": 1,
        "source": {
            "repository": SOURCE_REPO,
            "commit": SOURCE_COMMIT,
            "license": "no repository-level license",
            "imported": "metadata, topology, descriptions and non-secret parameters only",
        },
        "items": items,
    }
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(catalog, ensure_ascii=False, separators=(",", ":")), encoding="utf-8")
    print(f"built {len(items)} Agent blueprints; nodes={node_total}; connections={connection_total}; bytes={args.output.stat().st_size}")


if __name__ == "__main__":
    main()
