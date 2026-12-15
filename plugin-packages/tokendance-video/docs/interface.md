# TokenDance Video Interface

- Provider ID：`tokendance-video`
- 能力：`video`
- 鉴权：Bearer API Key
- 请求附带 `X-App-URL: https://infinite-canvas`

模型名包含 `kling`、`wan`、`happyhorse`、`minimax`/`h3` 或
`seedance`/其他默认值时，分别映射到 TokenDance 对应网关路径。首帧、尾帧、
普通参考图、参考视频和参考音频按各模型线合同组装。

轮询任务 ID 使用 `<protocol>::<upstream-task-id>` 保存协议类型，服务重启后
仍可查询原任务。参考视频和音频必须使用公网 URL；图片支持 Data URL 或公网
URL。

| 字段 | 说明 |
| --- | --- |
| `model` | 视频模型 ID |
| `prompt` | 视频提示词 |
| `images` | 普通参考图、首帧与尾帧 |
| `videos` | 参考视频 |
| `audios` | 参考音频 |
| `duration` | 视频时长秒数 |
| `aspectRatio` | 视频画幅比例 |
| `resolution` | 视频分辨率档 |
| `generateAudio` | 是否生成音频 |
| `watermark` | 是否添加水印 |
| `apiKey` | 渠道 API Key |

<!-- YINGCE_MANIFEST_CONTRACT_START -->
## Manifest 完整接口定义

以下 JSON 与插件包内实际 `manifest.json` 逐字段一致，覆盖插件身份、权限、配置、鉴权、参数、校验、创建、Agent、查询、取消、结果下载、响应和 Agent 响应映射。`documentation` 字段的值就是当前完整文档；为避免文档在自身内部无限递归，JSON 中仅用等义占位文本表示正文。

```json
{
  "apiVersion": "yingce.plugin/v2",
  "id": "tokendance-video",
  "name": "TokenDance Video",
  "version": "1.0.0",
  "author": "TokenDance / 影策",
  "description": "TokenDance 异步视频协议，覆盖 Seedance、Kling、Wan、HappyHorse 与 MiniMax。",
  "runtime": {
    "backend": "host:tokendance-video"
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
        "id": "tokendance-video",
        "label": "TokenDance 视频",
        "capabilities": [
          "video"
        ],
        "scopes": [
          "admin.system-channel",
          "user.custom-channel",
          "canvas",
          "creation",
          "agent"
        ],
        "baseUrl": "https://tokendance.space/gateway/v1",
        "requiresPublicMediaUrls": true,
        "auth": {
          "type": "bearer",
          "field": "apiKey"
        },
        "videoReferences": {
          "layout": "images",
          "token": "参考图{n}"
        },
        "parameters": [
          {
            "name": "model",
            "type": "string",
            "required": true,
            "mapping": "model",
            "description": "TokenDance 视频模型 ID。"
          },
          {
            "name": "prompt",
            "type": "string",
            "required": true,
            "mapping": "prompt",
            "description": "视频提示词。"
          },
          {
            "name": "images",
            "type": "media[]",
            "mapping": "images",
            "description": "普通参考图、首帧与尾帧。"
          },
          {
            "name": "videos",
            "type": "media[]",
            "mapping": "reference_video",
            "description": "参考视频，必须使用公网 URL。"
          },
          {
            "name": "audios",
            "type": "media[]",
            "mapping": "reference_audio",
            "description": "参考音频，必须使用公网 URL。"
          },
          {
            "name": "duration",
            "type": "integer",
            "mapping": "seconds/duration",
            "description": "视频时长秒数。"
          },
          {
            "name": "aspectRatio",
            "type": "string",
            "mapping": "ratio/size",
            "description": "视频画幅比例。"
          },
          {
            "name": "resolution",
            "type": "string",
            "mapping": "resolution",
            "description": "视频分辨率档。"
          },
          {
            "name": "generateAudio",
            "type": "boolean",
            "mapping": "generate_audio/audio",
            "description": "是否生成音频。"
          },
          {
            "name": "watermark",
            "type": "boolean",
            "mapping": "watermark",
            "description": "是否添加水印。"
          }
        ],
        "create": {
          "method": "POST",
          "path": "/v1/videos",
          "contentType": "application/json"
        },
        "poll": {
          "method": "GET",
          "path": "/v1/videos/{{taskId}}",
          "contentType": "application/json"
        },
        "response": {
          "taskId": {
            "$ref": "response.id"
          },
          "status": {
            "$ref": "response.status"
          },
          "videos": {
            "$ref": "response.video_url"
          }
        }
      }
    ]
  },
  "documentation": "<当前插件的完整 documentation，由 README.md 与 docs/interface.md 拼接而成；为避免 JSON 递归，此处不重复展开正文。>"
}
```
<!-- YINGCE_MANIFEST_CONTRACT_END -->
