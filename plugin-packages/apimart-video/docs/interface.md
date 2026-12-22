# APIMart 视频接口

## 身份

- 插件 ID：`apimart-video`
- Provider ID：`apimart-video`
- 能力：`video`
- 默认 Base URL：`https://api.apimart.ai`
- 鉴权：`Authorization: Bearer <API Key>`

## 参数

| 参数 | 上游字段 | 说明 |
| --- | --- | --- |
| `model` | `model` | 上游模型 ID。 |
| `prompt` | `prompt` | 视频提示词。 |
| `images` | `image_urls` | 按 order 排序的参考图片 URL。 |
| `videos` | `video_urls` | 按 order 排序的参考视频 URL。 |
| `audios` | `audio_urls` | 按 order 排序的参考音频 URL。 |
| `duration` | `duration` | 视频秒数。 |
| `aspectRatio` | `aspect_ratio` | 画幅比例。 |
| `resolution` | `resolution` | 清晰度档位。 |

`providerOptions.apimart-video.body` 和 `providerOptions.apimart-video.extra_body` 可以补充上游厂商字段。

## 异步任务

创建响应中的 `data.0.task_id`、`data.task_id` 或 `data.id` 作为任务 ID。轮询状态读取 `data.status`，成功视频读取 `data.result`、`data.video_url` 或 `data.output_url`。

插件把媒体地址标记为临时结果，宿主会在任务完成前下载并持久化，避免依赖上游短期 URL。

<!-- YINGCE_MANIFEST_CONTRACT_START -->
## Manifest 完整接口定义

以下 JSON 与插件包内实际 `manifest.json` 逐字段一致，覆盖插件身份、权限、配置、鉴权、参数、校验、创建、Agent、查询、取消、结果下载、响应和 Agent 响应映射。`documentation` 字段的值就是当前完整文档；为避免文档在自身内部无限递归，JSON 中仅用等义占位文本表示正文。

```json
{
  "apiVersion": "yingce.plugin/v2",
  "id": "apimart-video",
  "name": "APIMart Video",
  "version": "1.0.1",
  "author": "APIMart / LinkfoAI",
  "description": "APIMart 异步视频生成与任务查询协议。",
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
        "id": "apimart-video",
        "label": "APIMart Video",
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
        "baseUrl": "https://api.apimart.ai",
        "requiresPublicMediaUrls": true,
        "auth": {
          "type": "bearer",
          "field": "apiKey"
        },
        "videoReferences": {
          "layout": "image-urls",
          "token": "参考图{n}"
        },
        "parameters": [
          {
            "name": "model",
            "type": "string",
            "required": true,
            "mapping": "model",
            "description": "APIMart 视频模型 ID。"
          },
          {
            "name": "prompt",
            "type": "string",
            "required": true,
            "mapping": "prompt/content/input",
            "description": "视频提示词。"
          },
          {
            "name": "images",
            "type": "media[]",
            "required": false,
            "mapping": "reference images",
            "description": "首帧、尾帧或角色参考图。"
          },
          {
            "name": "videos",
            "type": "media[]",
            "required": false,
            "mapping": "reference videos",
            "description": "参考视频。"
          },
          {
            "name": "audios",
            "type": "media[]",
            "required": false,
            "mapping": "reference audios",
            "description": "参考音频。"
          },
          {
            "name": "duration",
            "type": "integer",
            "required": false,
            "mapping": "seconds/duration",
            "description": "视频时长秒数。"
          },
          {
            "name": "aspectRatio",
            "type": "string",
            "required": false,
            "mapping": "aspect_ratio/ratio/size",
            "description": "视频画幅。"
          },
          {
            "name": "resolution",
            "type": "string",
            "required": false,
            "mapping": "resolution/size",
            "description": "视频清晰度。"
          },
          {
            "name": "providerOptions",
            "type": "object",
            "required": false,
            "mapping": "provider-specific fields",
            "description": "APIMart 厂商扩展参数。"
          }
        ],
        "create": {
          "method": "POST",
          "path": "/v1/videos/generations",
          "contentType": "application/json",
          "body": {
            "$merge": [
              {
                "model": {
                  "$ref": "request.model"
                },
                "prompt": {
                  "$ref": "request.prompt"
                },
                "duration": {
                  "$omitEmpty": {
                    "$ref": "request.duration"
                  }
                },
                "aspect_ratio": {
                  "$omitEmpty": {
                    "$ref": "request.aspectRatio"
                  }
                },
                "resolution": {
                  "$omitEmpty": {
                    "$ref": "request.resolution"
                  }
                },
                "image_urls": {
                  "$omitEmpty": {
                    "$map": {
                      "from": {
                        "$sortByOrder": {
                          "$ref": "request.images"
                        }
                      },
                      "as": "media",
                      "in": {
                        "$ref": "media.value"
                      }
                    }
                  }
                },
                "video_urls": {
                  "$omitEmpty": {
                    "$map": {
                      "from": {
                        "$sortByOrder": {
                          "$ref": "request.videos"
                        }
                      },
                      "as": "media",
                      "in": {
                        "$ref": "media.value"
                      }
                    }
                  }
                },
                "audio_urls": {
                  "$omitEmpty": {
                    "$map": {
                      "from": {
                        "$sortByOrder": {
                          "$ref": "request.audios"
                        }
                      },
                      "as": "media",
                      "in": {
                        "$ref": "media.value"
                      }
                    }
                  }
                }
              },
              {
                "$coalesce": [
                  {
                    "$ref": "request.providerOptions.apimart-video.body"
                  },
                  {
                    "$ref": "request.providerOptions.apimart-video.extra_body"
                  },
                  {}
                ]
              }
            ]
          }
        },
        "poll": {
          "method": "GET",
          "path": "/v1/tasks/{{taskId}}?language=zh"
        },
        "response": {
          "taskId": {
            "$coalesce": [
              {
                "$ref": "response.data.0.task_id"
              },
              {
                "$ref": "response.data.task_id"
              },
              {
                "$ref": "response.data.id"
              }
            ]
          },
          "status": {
            "$coalesce": [
              {
                "$ref": "response.data.0.status"
              },
              {
                "$ref": "response.data.status"
              },
              {
                "$ref": "response.status"
              },
              "pending"
            ]
          },
          "message": {
            "$coalesce": [
              {
                "$ref": "response.error.message"
              },
              {
                "$ref": "response.data.error.message"
              },
              {
                "$ref": "response.message"
              }
            ]
          },
          "videos": {
            "$coalesce": [
              {
                "$ref": "response.data.result"
              },
              {
                "$ref": "response.data.video_url"
              },
              {
                "$ref": "response.data.videoUrl"
              },
              {
                "$ref": "response.data.output_url"
              },
              {
                "$ref": "response.data.outputUrl"
              },
              {
                "$ref": "response.video_url"
              },
              {
                "$ref": "response.videoUrl"
              }
            ]
          },
          "progress": {
            "$ref": "response.data.progress"
          },
          "errorPaths": [
            "error.code"
          ],
          "messagePaths": [
            "error.message",
            "message",
            "msg"
          ],
          "resultEphemeral": true
        }
      }
    ]
  },
  "documentation": "<当前插件的完整 documentation，由 README.md 与 docs/interface.md 拼接而成；为避免 JSON 递归，此处不重复展开正文。>"
}
```
<!-- YINGCE_MANIFEST_CONTRACT_END -->
