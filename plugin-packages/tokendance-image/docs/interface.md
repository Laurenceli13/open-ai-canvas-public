# TokenDance Image Interface

- Provider ID：`tokendance-image`
- 能力：`image`
- 鉴权：Bearer API Key
- 请求附带 `X-App-URL: https://infinite-canvas`
- OpenAI 兼容模型：`POST /v1/images/generations` 或 `/v1/images/edits`
- Seedream / Ark 模型：`POST /ark/v3/images/generations`

响应读取 `data[].url` 或 `data[].b64_json`。余额不足、Key 失效和额度耗尽由
TokenDance 的恢复响应头转换为可读错误。

| 字段 | 说明 |
| --- | --- |
| `model` | 图片模型 ID |
| `prompt` | 图片提示词 |
| `images` | 参考图或编辑源图 |
| `aspectRatio` | 画幅比例或像素尺寸 |
| `quality` | 图片质量档 |
| `imageCount` | 生成张数 |
| `apiKey` | 渠道 API Key |

<!-- YINGCE_MANIFEST_CONTRACT_START -->
## Manifest 完整接口定义

以下 JSON 与插件包内实际 `manifest.json` 逐字段一致，覆盖插件身份、权限、配置、鉴权、参数、校验、创建、Agent、查询、取消、结果下载、响应和 Agent 响应映射。`documentation` 字段的值就是当前完整文档；为避免文档在自身内部无限递归，JSON 中仅用等义占位文本表示正文。

```json
{
  "apiVersion": "yingce.plugin/v2",
  "id": "tokendance-image",
  "name": "TokenDance Image",
  "version": "1.0.0",
  "author": "TokenDance / 影策",
  "description": "TokenDance 图片协议，支持 OpenAI Images 与方舟 Seedream 模型线。",
  "runtime": {
    "backend": "host:tokendance-image"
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
        "label": "API Key",
        "required": true
      }
    ]
  },
  "contributes": {
    "providers": [
      {
        "id": "tokendance-image",
        "label": "TokenDance 图片",
        "capabilities": [
          "image"
        ],
        "scopes": [
          "admin.system-channel",
          "user.custom-channel",
          "canvas",
          "creation",
          "agent"
        ],
        "baseUrl": "https://tokendance.space/gateway/v1",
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
            "mapping": "model",
            "description": "TokenDance 图片模型 ID。"
          },
          {
            "name": "prompt",
            "type": "string",
            "required": true,
            "mapping": "prompt",
            "description": "图片提示词。"
          },
          {
            "name": "images",
            "type": "media[]",
            "mapping": "image/images",
            "description": "参考图或编辑源图。"
          },
          {
            "name": "aspectRatio",
            "type": "string",
            "mapping": "size",
            "description": "画幅比例或像素尺寸。"
          },
          {
            "name": "quality",
            "type": "string",
            "mapping": "quality",
            "description": "图片质量档。"
          },
          {
            "name": "imageCount",
            "type": "integer",
            "mapping": "n",
            "description": "生成张数。"
          }
        ],
        "create": {
          "method": "POST",
          "path": "/v1/images/generations",
          "contentType": "application/json"
        },
        "response": {
          "status": "succeeded"
        }
      }
    ]
  },
  "documentation": "<当前插件的完整 documentation，由 README.md 与 docs/interface.md 拼接而成；为避免 JSON 递归，此处不重复展开正文。>"
}
```
<!-- YINGCE_MANIFEST_CONTRACT_END -->
