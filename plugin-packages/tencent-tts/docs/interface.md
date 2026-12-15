# 腾讯云 TTS 接口

## 协议

- 插件 ID：`tencent-tts`。
- Provider ID：`tencent-tts`。
- 能力：`audio`。
- 默认 Base URL：`https://tts.tencentcloudapi.com`。
- 鉴权：腾讯云 TC3-HMAC-SHA256，`apiKey` 对应 SecretId，`secretKey` 对应 SecretKey。
- 创建：`POST /`，请求头携带 `X-TC-Action: TextToVoice`、`X-TC-Version: 2019-08-23`。
- 模型：`tencent-tts`。

## 配置字段

| 字段 | 类型 | 必填 | 含义 |
| --- | --- | --- | --- |
| `apiKey` | secret | 是 | 腾讯云 SecretId |
| `secretKey` | secret | 是 | 腾讯云 SecretKey |

## 统一字段映射

| 统一字段 | 类型 | 必填 | 上游映射 | 说明 |
| --- | --- | --- | --- | --- |
| `model` | string | 是 | `model` | 固定模型标识 `tencent-tts`。 |
| `prompt` | string | 是 | `Text` | 待合成文本，中文单次最多 150 字或英文最多 500 字母。 |
| `audioVoice` | string | 否 | `VoiceType` | 腾讯云数字音色 ID，默认 `101001`。 |
| `audioFormat` | string | 否 | `Codec` | `mp3` 或 `wav`，默认 `mp3`。 |
| `audioSpeed` | number | 否 | `Speed` | 语速倍率，支持 0.6-2.5。 |

## 响应与错误

响应读取 `Response.Audio` 的 Base64 音频，按当前音频格式解码并持久化。`Response.Error` 中的 `Code` 与 `Message` 原样转为失败信息；HTTP 非 2xx、空音频或格式不匹配都会失败，不交付伪结果。

## 兼容边界

该协议只实现腾讯云 `TextToVoice` 同步接口，不把腾讯云密钥发送给浏览器。单次文本限制为中文 150 字或英文 500 字母，超过时请拆分文本后分别合成。

依据：[腾讯云 TextToVoice API](https://cloud.tencent.com/document/product/1073/37995)。

<!-- YINGCE_MANIFEST_CONTRACT_START -->
## Manifest 完整接口定义

以下 JSON 与插件包内实际 `manifest.json` 逐字段一致，覆盖插件身份、权限、配置、鉴权、参数、校验、创建、Agent、查询、取消、结果下载、响应和 Agent 响应映射。`documentation` 字段的值就是当前完整文档；为避免文档在自身内部无限递归，JSON 中仅用等义占位文本表示正文。

```json
{
  "apiVersion": "yingce.plugin/v2",
  "id": "tencent-tts",
  "name": "腾讯云 TTS",
  "version": "1.0.0",
  "author": "Tencent Cloud / 影策",
  "description": "腾讯云 TextToVoice 官方直连协议，使用 SecretId/SecretKey 与 TC3 签名。",
  "runtime": {
    "backend": "host:tencent-tts"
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
        "label": "SecretId",
        "required": true
      },
      {
        "name": "secretKey",
        "type": "secret",
        "label": "SecretKey",
        "required": true
      }
    ]
  },
  "contributes": {
    "providers": [
      {
        "id": "tencent-tts",
        "label": "腾讯云 TTS",
        "capabilities": [
          "audio"
        ],
        "scopes": [
          "admin.system-channel",
          "canvas",
          "creation",
          "agent"
        ],
        "baseUrl": "https://tts.tencentcloudapi.com",
        "requiresPublicMediaUrls": false,
        "auth": {
          "type": "tc3",
          "field": "apiKey",
          "secretField": "secretKey",
          "service": "tts",
          "region": "ap-guangzhou"
        },
        "parameters": [
          {
            "name": "model",
            "type": "string",
            "required": true,
            "mapping": "model",
            "description": "固定模型标识 tencent-tts。"
          },
          {
            "name": "prompt",
            "type": "string",
            "required": true,
            "mapping": "Text",
            "description": "待合成文本，中文单次最多 150 字或英文最多 500 字母。"
          },
          {
            "name": "audioVoice",
            "type": "string",
            "required": false,
            "mapping": "VoiceType",
            "description": "腾讯云数字音色 ID，默认 101001。"
          },
          {
            "name": "audioFormat",
            "type": "string",
            "required": false,
            "mapping": "Codec",
            "description": "输出格式：mp3 或 wav。"
          },
          {
            "name": "audioSpeed",
            "type": "number",
            "required": false,
            "mapping": "Speed",
            "description": "语速倍率，支持 0.6-2.5。"
          }
        ],
        "create": {
          "method": "POST",
          "path": "/",
          "originPath": true,
          "contentType": "application/json",
          "headers": {
            "X-TC-Action": "TextToVoice",
            "X-TC-Version": "2019-08-23",
            "X-TC-Region": "ap-guangzhou"
          },
          "body": {
            "Text": {
              "$ref": "request.prompt"
            },
            "SessionId": {
              "$ref": "request.extra.idempotencyKey"
            },
            "VoiceType": {
              "$toInt": {
                "$coalesce": [
                  {
                    "$ref": "request.extra.audioVoice"
                  },
                  "101001"
                ]
              }
            },
            "Speed": {
              "$toFloat": {
                "$coalesce": [
                  {
                    "$ref": "request.extra.audioSpeed"
                  },
                  1
                ]
              }
            },
            "Codec": {
              "$coalesce": [
                {
                  "$ref": "request.extra.audioFormat"
                },
                "mp3"
              ]
            },
            "ModelType": 1,
            "PrimaryLanguage": 1,
            "SampleRate": 16000,
            "EnableSubtitle": false
          }
        },
        "response": {
          "taskId": {
            "$ref": "response.Response.RequestId"
          },
          "status": "succeeded",
          "errorPaths": [
            "Response.Error.Code"
          ],
          "messagePaths": [
            "Response.Error.Message"
          ],
          "audios": [
            {
              "b64_json": {
                "$ref": "response.Response.Audio"
              },
              "output_format": {
                "$ref": "request.extra.audioFormat"
              }
            }
          ]
        }
      }
    ]
  },
  "documentation": "<当前插件的完整 documentation，由 README.md 与 docs/interface.md 拼接而成；为避免 JSON 递归，此处不重复展开正文。>"
}
```
<!-- YINGCE_MANIFEST_CONTRACT_END -->
