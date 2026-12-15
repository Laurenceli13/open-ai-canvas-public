#!/usr/bin/env node

import readline from "node:readline";

function argument(name) {
  const index = process.argv.indexOf(name);
  return index >= 0 ? process.argv[index + 1] : "";
}

const canvasURL = argument("--url").replace(/\/+$/, "");
const token = argument("--token").trim();
if (!/^https?:\/\//i.test(canvasURL) || !token) {
  console.error("用法: node tools/canvas-mcp-bridge.mjs --url https://studio.example --token <连接密钥>");
  process.exit(2);
}

const tools = [
  {
    name: "canvas_list",
    description: "列出当前账号的画布。只读，不扣积分。",
    inputSchema: { type: "object", properties: {}, additionalProperties: false },
  },
  {
    name: "canvas_read",
    description: "读取画布完整节点与连线。只读，不扣积分。",
    inputSchema: {
      type: "object",
      properties: { canvasId: { type: "string", description: "画布 ID" } },
      required: ["canvasId"],
      additionalProperties: false,
    },
  },
  {
    name: "canvas_append_text",
    description: "在画布追加文本节点。",
    inputSchema: {
      type: "object",
      properties: {
        canvasId: { type: "string" },
        title: { type: "string" },
        content: { type: "string" },
        x: { type: "number" },
        y: { type: "number" },
      },
      required: ["canvasId", "content"],
      additionalProperties: false,
    },
  },
  {
    name: "canvas_append_image",
    description: "用公网图片地址在画布追加图片节点。",
    inputSchema: {
      type: "object",
      properties: {
        canvasId: { type: "string" },
        title: { type: "string" },
        url: { type: "string" },
        prompt: { type: "string" },
        mimeType: { type: "string" },
        x: { type: "number" },
        y: { type: "number" },
      },
      required: ["canvasId", "url"],
      additionalProperties: false,
    },
  },
  {
    name: "canvas_generate_image",
    description: "在指定画布创建图片节点并提交生成任务，按实际模型与规格扣除当前账号积分。",
    inputSchema: {
      type: "object",
      properties: {
        canvasId: { type: "string" },
        title: { type: "string", description: "生成的图片节点标题" },
        prompt: { type: "string" },
        logicalModelId: { type: "string", description: "前台逻辑模型 ID" },
        model: { type: "string", description: "渠道模型 key；与 logicalModelId 至少提供一个" },
        size: { type: "string" },
        imageResolution: { type: "string" },
        quality: { type: "string" },
        count: { type: "number" },
        idempotencyKey: { type: "string" },
        x: { type: "number" },
        y: { type: "number" },
      },
      required: ["canvasId", "prompt"],
      additionalProperties: false,
    },
  },
  {
    name: "canvas_task",
    description: "读取当前账号的生成任务状态与结果。只读，不扣积分。",
    inputSchema: {
      type: "object",
      properties: { taskId: { type: "string" } },
      required: ["taskId"],
      additionalProperties: false,
    },
  },
];

async function execute(name, args) {
  const response = await fetch(`${canvasURL}/api/agent/canvas/execute`, {
    method: "POST",
    headers: {
      Authorization: `Bearer ${token}`,
      "Content-Type": "application/json",
      Accept: "application/json",
    },
    body: JSON.stringify({ action: name, args }),
    signal: AbortSignal.timeout(120_000),
  });
  const payload = await response.json().catch(() => null);
  if (!response.ok || !payload || payload.code !== 0) {
    throw new Error(payload?.msg || payload?.message || `Canvas API 请求失败：${response.status}`);
  }
  return payload.data;
}

function send(message) {
  process.stdout.write(`${JSON.stringify(message)}\n`);
}

function result(id, value) {
  send({ jsonrpc: "2.0", id, result: value });
}

function failure(id, error) {
  send({
    jsonrpc: "2.0",
    id: id ?? null,
    error: { code: -32000, message: error instanceof Error ? error.message : String(error) },
  });
}

const input = readline.createInterface({ input: process.stdin, crlfDelay: Infinity });
input.on("line", async (line) => {
  const text = line.trim();
  if (!text) return;
  let request;
  try {
    request = JSON.parse(text);
  } catch {
    failure(null, "JSON-RPC 消息不是合法 JSON");
    return;
  }
  if (!request || typeof request !== "object" || typeof request.method !== "string") return;
  if (!Object.prototype.hasOwnProperty.call(request, "id")) return;
  try {
    switch (request.method) {
      case "initialize":
        result(request.id, {
          protocolVersion: request.params?.protocolVersion || "2024-11-05",
          capabilities: { tools: { listChanged: false } },
          serverInfo: { name: "canvas-external-agent", version: "1.0.0" },
        });
        return;
      case "ping":
        result(request.id, {});
        return;
      case "tools/list":
        result(request.id, { tools });
        return;
      case "tools/call": {
        const name = request.params?.name;
        if (!tools.some((tool) => tool.name === name)) throw new Error(`未知工具：${name || ""}`);
        const data = await execute(name, request.params?.arguments || {});
        result(request.id, {
          content: [{ type: "text", text: JSON.stringify(data, null, 2) }],
          structuredContent: data,
          isError: false,
        });
        return;
      }
      case "resources/list":
        result(request.id, { resources: [] });
        return;
      case "prompts/list":
        result(request.id, { prompts: [] });
        return;
      case "shutdown":
        result(request.id, {});
        input.close();
        return;
      default:
        throw new Error(`不支持的方法：${request.method}`);
    }
  } catch (error) {
    if (request.method === "tools/call") {
      result(request.id, {
        content: [{ type: "text", text: error instanceof Error ? error.message : String(error) }],
        isError: true,
      });
    } else {
      failure(request.id, error);
    }
  }
});
