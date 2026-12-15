# 88API Video Interface

- Provider ID：`88api-video`
- 能力：`video`
- 鉴权：Bearer API Key
- 创建：`POST /v1/videos`
- 查询：`GET /v1/videos/{taskId}`
- 内容：`GET /v1/videos/{taskId}/content`

普通参考图写入 `images`。首帧和尾帧写入 `metadata.firstFrame` 与
`metadata.lastFrame`。参考视频和音频分别写入 `metadata.referenceVideos` 与
`metadata.referenceAudios`。参考媒体必须是 88API 可访问的公网地址。

<!-- YINGCE_MANIFEST_CONTRACT_START -->
## Manifest 完整接口定义

以下 JSON 与插件包内实际 `manifest.json` 逐字段一致，覆盖插件身份、权限、配置、鉴权、参数、校验、创建、Agent、查询、取消、结果下载、响应和 Agent 响应映射。`documentation` 字段的值就是当前完整文档；为避免文档在自身内部无限递归，JSON 中仅用等义占位文本表示正文。

```json
{
  "apiVersion": "yingce.plugin/v2",
  "id": "88api-video",
  "name": "88API Video",
  "version": "1.0.0",
  "author": "88API / 影策",
  "description": "88API 视频生成协议，支持参考图、首尾帧和兼容模式的结果下载。",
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
        "id": "88api-video",
        "label": "88API 视频生成",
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
        "baseUrl": "https://88api.ai",
        "requiresPublicMediaUrls": true,
        "auth": {
          "type": "bearer",
          "field": "apiKey"
        },
        "videoReferences": {
          "layout": "images",
          "token": "@图片{n}"
        },
        "parameters": [
          {
            "name": "model",
            "type": "string",
            "required": true,
            "mapping": "model",
            "description": "88API 视频模型 ID，输出档位由模型版本决定。"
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
            "required": false,
            "mapping": "images / metadata.firstFrame / metadata.lastFrame",
            "description": "普通参考图、首帧和尾帧；模型可按角色自行筛选。"
          },
          {
            "name": "videos",
            "type": "media[]",
            "required": false,
            "mapping": "metadata.referenceVideos",
            "description": "参考视频，使用公网 HTTP(S) 地址。"
          },
          {
            "name": "audios",
            "type": "media[]",
            "required": false,
            "mapping": "metadata.referenceAudios",
            "description": "参考音频，使用公网 HTTP(S) 地址。"
          },
          {
            "name": "duration",
            "type": "integer",
            "required": false,
            "mapping": "seconds",
            "description": "视频时长秒数。"
          },
          {
            "name": "generateAudio",
            "type": "boolean",
            "required": false,
            "mapping": "generate_audio",
            "description": "支持原生音频的视频模型可发送。"
          },
          {
            "name": "providerOptions",
            "type": "object",
            "required": false,
            "mapping": "provider-specific fields",
            "description": "高级请求字段。"
          }
        ],
        "requestBindings": [
          {
            "name": "referenceImages",
            "value": {
              "$map": {
                "from": {
                  "$filter": {
                    "from": {
                      "$sortByOrder": {
                        "$ref": "request.images"
                      }
                    },
                    "as": "media",
                    "where": {
                      "$not": {
                        "$in": [
                          {
                            "$ref": "media.role"
                          },
                          [
                            "first_frame",
                            "last_frame",
                            "mask"
                          ]
                        ]
                      }
                    }
                  }
                },
                "as": "media",
                "in": {
                  "$ref": "media.url"
                }
              }
            }
          },
          {
            "name": "firstFrame",
            "value": {
              "$coalesce": [
                {
                  "$ref": "request.providerOptions.88api-video.firstFrame"
                },
                {
                  "$first": {
                    "$map": {
                      "from": {
                        "$filter": {
                          "from": {
                            "$sortByOrder": {
                              "$ref": "request.images"
                            }
                          },
                          "as": "media",
                          "where": {
                            "$eq": [
                              {
                                "$ref": "media.role"
                              },
                              "first_frame"
                            ]
                          }
                        }
                      },
                      "as": "media",
                      "in": {
                        "$ref": "media.url"
                      }
                    }
                  }
                }
              ]
            }
          },
          {
            "name": "lastFrame",
            "value": {
              "$coalesce": [
                {
                  "$ref": "request.providerOptions.88api-video.lastFrame"
                },
                {
                  "$first": {
                    "$map": {
                      "from": {
                        "$filter": {
                          "from": {
                            "$sortByOrder": {
                              "$ref": "request.images"
                            }
                          },
                          "as": "media",
                          "where": {
                            "$eq": [
                              {
                                "$ref": "media.role"
                              },
                              "last_frame"
                            ]
                          }
                        }
                      },
                      "as": "media",
                      "in": {
                        "$ref": "media.url"
                      }
                    }
                  }
                }
              ]
            }
          },
          {
            "name": "referenceVideos",
            "value": {
              "$map": {
                "from": {
                  "$sortByOrder": {
                    "$ref": "request.videos"
                  }
                },
                "as": "media",
                "in": {
                  "$ref": "media.url"
                }
              }
            }
          },
          {
            "name": "referenceAudios",
            "value": {
              "$map": {
                "from": {
                  "$sortByOrder": {
                    "$ref": "request.audios"
                  }
                },
                "as": "media",
                "in": {
                  "$ref": "media.url"
                }
              }
            }
          }
        ],
        "validations": [
          {
            "assert": {
              "$gt": [
                {
                  "$len": {
                    "$trim": {
                      "$ref": "request.model"
                    }
                  }
                },
                0
              ]
            },
            "message": "请填写 88API 视频模型 ID"
          },
          {
            "assert": {
              "$gt": [
                {
                  "$len": {
                    "$trim": {
                      "$ref": "request.prompt"
                    }
                  }
                },
                0
              ]
            },
            "message": "请填写视频提示词"
          }
        ],
        "create": {
          "method": "POST",
          "path": "/v1/videos",
          "contentType": "application/json",
          "body": {
            "model": {
              "$ref": "request.model"
            },
            "prompt": {
              "$ref": "request.prompt"
            },
            "seconds": {
              "$omitEmpty": {
                "$coalesce": [
                  {
                    "$ref": "request.output.duration"
                  },
                  {
                    "$ref": "request.duration"
                  }
                ]
              }
            },
            "images": {
              "$omitEmpty": {
                "$ref": "bindings.referenceImages"
              }
            },
            "generate_audio": {
              "$omitEmpty": {
                "$ref": "request.generateAudio"
              }
            },
            "negative_prompt": {
              "$omitEmpty": {
                "$ref": "request.providerOptions.88api-video.negativePrompt"
              }
            },
            "metadata": {
              "$omitEmpty": {
                "firstFrame": {
                  "$omitEmpty": {
                    "$ref": "bindings.firstFrame"
                  }
                },
                "lastFrame": {
                  "$omitEmpty": {
                    "$ref": "bindings.lastFrame"
                  }
                },
                "referenceVideos": {
                  "$omitEmpty": {
                    "$ref": "bindings.referenceVideos"
                  }
                },
                "referenceAudios": {
                  "$omitEmpty": {
                    "$ref": "bindings.referenceAudios"
                  }
                }
              }
            }
          }
        },
        "poll": {
          "method": "GET",
          "path": "/v1/videos/{{taskId}}",
          "contentType": "application/json"
        },
        "result": {
          "method": "GET",
          "path": "/v1/videos/{{taskId}}/content",
          "headers": {
            "Accept": "video/mp4"
          }
        },
        "response": {
          "taskId": {
            "$coalesce": [
              {
                "$ref": "response.id"
              },
              {
                "$ref": "response.task_id"
              },
              {
                "$ref": "response.data.id"
              },
              {
                "$ref": "taskId"
              }
            ]
          },
          "status": {
            "$coalesce": [
              {
                "$ref": "response.status"
              },
              {
                "$ref": "response.data.status"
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
                "$ref": "response.message"
              }
            ]
          },
          "videos": {
            "$coalesce": [
              {
                "$ref": "response.video_url"
              },
              {
                "$ref": "response.url"
              },
              {
                "$ref": "response.data.video_url"
              },
              {
                "$ref": "response.data.url"
              },
              {
                "$ref": "response.output.url"
              }
            ]
          },
          "errorPaths": [
            "error.code",
            "code"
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
