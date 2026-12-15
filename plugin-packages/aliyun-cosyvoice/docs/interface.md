# 阿里云 CosyVoice 接口

## 协议

- 插件 ID：`aliyun-cosyvoice`。
- Provider ID：`aliyun-cosyvoice`。
- 能力：`audio`。
- 默认 Base URL：`https://cn-beijing.maas.aliyuncs.com`。
- 鉴权：`Authorization: Bearer <API Key>`，API Key 必须与所选业务空间地域一致。
- 创建：WebSocket `wss://{WorkspaceId}.cn-beijing.maas.aliyuncs.com/api-ws/v1/inference` 或 `wss://{WorkspaceId}.ap-southeast-1.maas.aliyuncs.com/api-ws/v1/inference`。
- 模型：`cosyvoice-v3-flash`。
- 业务空间 ID：在渠道自定义请求头中配置 `X-DashScope-WorkSpace`。

## 配置字段

| 字段 | 类型 | 必填 | 含义 |
| --- | --- | --- | --- |
| `apiKey` | secret | 是 | 百炼 API Key |
| `X-DashScope-WorkSpace` | header | 是 | 百炼业务空间 ID，填写在渠道请求头中 |

## 统一字段映射

| 统一字段 | 类型 | 必填 | 上游映射 | 说明 |
| --- | --- | --- | --- | --- |
| `model` | string | 是 | `payload.model` | CosyVoice 模型 ID。 |
| `prompt` | string | 是 | `continue-task.payload.input.text` | 待合成文本，按 1000 字分片发送。 |
| `audioVoice` | string | 否 | `payload.parameters.voice` | 官方音色 ID，默认 `longanyang`。 |
| `audioFormat` | string | 否 | `payload.parameters.format` | `mp3` 或 `wav`，默认 `mp3`。 |
| `audioSpeed` | number | 否 | `payload.parameters.rate` | 语速倍率，支持 0.5-2。 |

## 响应与错误

客户端依次发送 `run-task`、一个或多个 `continue-task`、`finish-task`，接收二进制音频流并累加。`task-finished` 后返回完整音频；`task-failed` 读取 `header.error_message`，握手失败、超时或空音频均按失败处理。临时音频由宿主持久化，不依赖上游短期链接。

## 兼容边界

该协议只实现阿里云百炼 CosyVoice WebSocket 实时语音合成。北京和新加坡均使用对应地域的业务空间专属域名。每个任务生成独立 `task_id`；同一任务的三类事件使用同一 ID。官方文档说明可通过 WebSocket 复用连接提高效率，当前每次生成使用独立连接以保证任务隔离。

依据：[阿里云 CosyVoice WebSocket API](https://help.aliyun.com/zh/model-studio/cosyvoice-websocket-api)。

<!-- YINGCE_MANIFEST_CONTRACT_START -->
## Manifest 完整接口定义

以下 JSON 与插件包内实际 `manifest.json` 逐字段一致，覆盖插件身份、权限、配置、鉴权、参数、校验、创建、Agent、查询、取消、结果下载、响应和 Agent 响应映射。`documentation` 字段的值就是当前完整文档；为避免文档在自身内部无限递归，JSON 中仅用等义占位文本表示正文。

```json
{
  "apiVersion": "yingce.plugin/v2",
  "id": "aliyun-cosyvoice",
  "name": "阿里云 CosyVoice",
  "version": "1.0.0",
  "author": "Alibaba Cloud / 影策",
  "description": "阿里云百炼 CosyVoice 官方 WebSocket 双向流语音合成协议。",
  "runtime": {
    "backend": "host:aliyun-cosyvoice"
  },
  "permissions": [
    "generation.run",
    "media.read"
  ],
  "configuration": {
    "fields": [
      {
        "name": "apiKey",
        "type": "secret",
        "label": "百炼 API Key",
        "required": true
      }
    ]
  },
  "contributes": {
    "providers": [
      {
        "id": "aliyun-cosyvoice",
        "label": "阿里云 CosyVoice",
        "capabilities": [
          "audio"
        ],
        "scopes": [
          "admin.system-channel",
          "canvas",
          "creation",
          "agent"
        ],
        "baseUrl": "https://cn-beijing.maas.aliyuncs.com",
        "requiresPublicMediaUrls": false,
        "auth": {
          "type": "bearer",
          "field": "apiKey"
        },
        "parameters": [
          {
            "name": "model",
            "type": "string",
            "required": true,
            "mapping": "payload.model",
            "description": "CosyVoice 模型 ID，例如 cosyvoice-v3-flash。"
          },
          {
            "name": "prompt",
            "type": "string",
            "required": true,
            "mapping": "continue-task.payload.input.text",
            "description": "待合成文本，按 1000 字分片发送。"
          },
          {
            "name": "audioVoice",
            "type": "string",
            "required": false,
            "mapping": "payload.parameters.voice",
            "description": "官方音色 ID，默认 longanyang。"
          },
          {
            "name": "audioFormat",
            "type": "string",
            "required": false,
            "mapping": "payload.parameters.format",
            "description": "输出格式：mp3 或 wav。"
          },
          {
            "name": "audioSpeed",
            "type": "number",
            "required": false,
            "mapping": "payload.parameters.rate",
            "description": "语速倍率，支持 0.5-2。"
          }
        ],
        "create": {
          "method": "POST",
          "path": "/api-ws/v1/inference",
          "contentType": "application/json",
          "body": {
            "header": {
              "action": "run-task",
              "task_id": {
                "$ref": "request.extra.idempotencyKey"
              },
              "streaming": "duplex"
            },
            "payload": {
              "task_group": "audio",
              "task": "tts",
              "function": "SpeechSynthesizer",
              "model": {
                "$ref": "request.model"
              },
              "parameters": {
                "text_type": "PlainText",
                "voice": {
                  "$coalesce": [
                    {
                      "$ref": "request.extra.audioVoice"
                    },
                    "longanyang"
                  ]
                },
                "format": {
                  "$coalesce": [
                    {
                      "$ref": "request.extra.audioFormat"
                    },
                    "mp3"
                  ]
                },
                "sample_rate": 24000,
                "volume": 50,
                "rate": 1,
                "pitch": 1,
                "enable_ssml": false
              },
              "input": {}
            }
          }
        },
        "response": {
          "status": "succeeded",
          "errorPaths": [
            "header.error_message"
          ],
          "messagePaths": [
            "header.error_message"
          ]
        }
      }
    ]
  },
  "documentation": "<当前插件的完整 documentation，由 README.md 与 docs/interface.md 拼接而成；为避免 JSON 递归，此处不重复展开正文。>"
}
```
<!-- YINGCE_MANIFEST_CONTRACT_END -->
