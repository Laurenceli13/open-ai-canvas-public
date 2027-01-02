# MiniMax2API 异步视频接口

## 协议身份

- 插件 ID：`minimax2api-video`。
- Provider ID：`minimax2api-video`。
- 能力：`video`。
- 可见范围：仅 `user.custom-channel` 个人渠道。
- 默认 Base URL：`https://mini.linkfoai.com`。
- 鉴权：`Authorization: Bearer <API Key>`。
- 创建：`POST /v1/videos/generations`，JSON。
- 查询：`GET /v1/videos/{task_id}`，JSON。
- 下载：`GET /v1/videos/{task_id}/content`，二进制视频。

## 配置字段

| 字段 | 类型 | 必填 | 含义 |
| --- | --- | --- | --- |
| `apiKey` | secret | 是 | MiniMax2API API Key。 |

## 参数映射

| 影策参数 | 必填 | 上游字段 | 说明 |
| --- | --- | --- | --- |
| `model` | 是 | `model` | `minimax-h3-max`、`minimax-h3` 或 `minimax-hailuo-2-3`。 |
| `prompt` | 是 | `prompt` | 视频提示词。 |
| `duration` | 否 | `duration` | 时长秒数，由模型输出限制约束。 |
| `aspectRatio` | 否 | `ratio` | 画幅比例；`minimax-hailuo-2-3` 会省略该字段。 |
| `resolution` | 否 | `resolution` | 分辨率档位，使用 `480P`、`768P`、`1080P` 或 `2K`。 |
| `images` | 否 | `input_image` / `last_frame_image` / `reference_images` | 根据角色映射为首帧、尾帧或参考图集合。 |
| `providerOptions.minimax2api-video.accountId` | 否 | `account_id` | 可选，指定 MiniMax2API 内部账号；不填则由上游选择空闲账号。 |
| `providerOptions.minimax2api-video.referenceType` | 否 | `reference_type` | 可选，覆盖图片角色类型。 |

## 模型能力

| 模型 | 时长 | 分辨率 | 输入能力 |
| --- | --- | --- | --- |
| `minimax-h3-max` | 5–15 秒 | `480P`、`768P`、`1080P` | 文生视频、首帧或首尾帧；不支持 `reference_images` 集合。 |
| `minimax-h3` | 4–30 秒 | `768P`、`2K` | 文生视频、首帧或首尾帧、最多 9 张参考图；参考图与首尾帧不能混用。 |
| `minimax-hailuo-2-3` | 6–10 秒 | `768P`、`1080P` | 文生视频、最多 1 张首帧；不接受 `ratio` 和尾帧。 |

参考图必须是可以由 MiniMax2API 服务端直接访问的 HTTP(S) 地址。插件不会上传本地文件或 data URL。MiniMax2API 没有参考视频、参考音频、音频开关、水印开关或任务取消接口，本协议不暴露这些参数。

## 请求示例

```json
{
  "model": "minimax-h3",
  "prompt": "一只橘猫在窗台上缓慢伸懒腰，电影感，镜头稳定",
  "duration": 6,
  "ratio": "16:9",
  "resolution": "768P",
  "reference_images": [
    "https://cdn.example.com/cat.png"
  ]
}
```

首尾帧请求示例：

```json
{
  "model": "minimax-h3-max",
  "prompt": "镜头从首帧平滑过渡到尾帧",
  "duration": 6,
  "ratio": "16:9",
  "resolution": "1080P",
  "input_image": "https://cdn.example.com/first.png",
  "last_frame_image": "https://cdn.example.com/last.png",
  "reference_type": "first_frame"
}
```

## 响应映射

创建和查询接口都返回同一个任务对象。插件读取 `id`、`status`、`url`、`data[0].url`、`error` 和 `detail`，把 `queued`、`processing` 映射为进行中，把 `completed` 映射为成功，把 `failed` 映射为失败。成功结果优先从 `GET /v1/videos/{id}/content` 下载；若下载接口不可用，再回退到任务响应里的公网 `url`。结果地址标记为临时地址，由宿主立即转存到画布资源库。

<!-- YINGCE_MANIFEST_CONTRACT_START -->
## Manifest 完整接口定义

以下 JSON 与插件包内实际 `manifest.json` 逐字段一致，覆盖插件身份、权限、配置、鉴权、参数、校验、创建、查询、结果下载、响应和 Agent 响应映射。`documentation` 字段的值就是当前完整文档；为避免文档在自身内部无限递归，JSON 中仅用等义占位文本表示正文。

```json
{
  "apiVersion": "yingce.plugin/v2",
  "id": "minimax2api-video",
  "name": "MiniMax2API Async Video",
  "version": "1.0.0",
  "author": "影策",
  "description": "适配 MiniMax2API 的异步视频生成、首尾帧和参考图接口。",
  "documentation": "<当前插件的完整 documentation，由 README.md 与 docs/interface.md 拼接而成；为避免 JSON 递归，此处不重复展开正文。>",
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
        "id": "minimax2api-video",
        "label": "MiniMax2API 视频",
        "capabilities": [
          "video"
        ],
        "scopes": [
          "user.custom-channel"
        ],
        "baseUrl": "https://mini.linkfoai.com",
        "requiresPublicMediaUrls": true,
        "auth": {
          "type": "bearer",
          "field": "apiKey"
        },
        "videoReferences": {
          "layout": "reference-only-images",
          "token": "参考图{n}"
        },
        "parameters": [
          {
            "name": "model",
            "type": "string",
            "required": true,
            "mapping": "model",
            "description": "MiniMax2API 视频模型 ID：minimax-h3-max、minimax-h3 或 minimax-hailuo-2-3。"
          },
          {
            "name": "prompt",
            "type": "string",
            "required": true,
            "mapping": "prompt",
            "description": "视频提示词。"
          },
          {
            "name": "duration",
            "type": "integer",
            "required": false,
            "mapping": "duration",
            "description": "输出时长（秒），按模型预设限制为对应范围。"
          },
          {
            "name": "aspectRatio",
            "type": "string",
            "required": false,
            "mapping": "ratio",
            "description": "画幅比例；minimax-hailuo-2-3 不接受 ratio 字段。"
          },
          {
            "name": "resolution",
            "type": "string",
            "required": false,
            "mapping": "resolution",
            "description": "输出分辨率档位，按模型能力预设选择。"
          },
          {
            "name": "images",
            "type": "media[]",
            "required": false,
            "mapping": "input_image/last_frame_image/reference_images",
            "description": "图片输入，按角色映射为首帧、尾帧或参考图集合。"
          },
          {
            "name": "providerOptions",
            "type": "object",
            "required": false,
            "mapping": "account_id/reference_type",
            "description": "可选扩展：accountId 指定 MiniMax2API 内部账号，referenceType 覆盖图片角色类型。"
          }
        ],
        "videoModes": {
          "minimax-h3-max": {
            "text_to_video": {
              "maxImages": 0,
              "inputRoles": [],
              "ratios": [
                "adaptive",
                "21:9",
                "16:9",
                "4:3",
                "1:1",
                "3:4",
                "9:16"
              ]
            },
            "image_to_video": {
              "maxImages": 2,
              "inputRoles": [
                "first_frame",
                "last_frame"
              ],
              "ratios": [
                "adaptive",
                "21:9",
                "16:9",
                "4:3",
                "1:1",
                "3:4",
                "9:16"
              ]
            }
          },
          "minimax-h3": {
            "text_to_video": {
              "maxImages": 0,
              "inputRoles": [],
              "ratios": [
                "adaptive",
                "21:9",
                "16:9",
                "4:3",
                "1:1",
                "3:4",
                "9:16"
              ]
            },
            "image_to_video": {
              "maxImages": 2,
              "inputRoles": [
                "first_frame",
                "last_frame"
              ],
              "ratios": [
                "adaptive",
                "21:9",
                "16:9",
                "4:3",
                "1:1",
                "3:4",
                "9:16"
              ]
            },
            "reference_to_video": {
              "maxImages": 9,
              "inputRoles": [
                "reference_image"
              ],
              "ratios": [
                "adaptive",
                "21:9",
                "16:9",
                "4:3",
                "1:1",
                "3:4",
                "9:16"
              ]
            }
          },
          "minimax-hailuo-2-3": {
            "text_to_video": {
              "maxImages": 0,
              "inputRoles": [],
              "ratios": []
            },
            "image_to_video": {
              "maxImages": 1,
              "inputRoles": [
                "first_frame"
              ],
              "ratios": []
            }
          }
        },
        "videoOutputs": {
          "minimax-h3-max": {
            "resolutions": [
              "480P",
              "768P",
              "1080P"
            ],
            "minSeconds": 5,
            "maxSeconds": 15,
            "generateAudio": false
          },
          "minimax-h3": {
            "resolutions": [
              "768P",
              "2K"
            ],
            "minSeconds": 4,
            "maxSeconds": 30,
            "generateAudio": false
          },
          "minimax-hailuo-2-3": {
            "resolutions": [
              "768P",
              "1080P"
            ],
            "minSeconds": 6,
            "maxSeconds": 10,
            "generateAudio": false
          }
        },
        "validations": [
          {
            "assert": {
              "$and": [
                {
                  "$eq": [
                    {
                      "$len": {
                        "$ref": "request.videos"
                      }
                    },
                    0
                  ]
                },
                {
                  "$eq": [
                    {
                      "$len": {
                        "$ref": "request.audios"
                      }
                    },
                    0
                  ]
                }
              ]
            },
            "message": "MiniMax2API 视频接口不支持参考视频或参考音频"
          },
          {
            "assert": {
              "$not": {
                "$and": [
                  {
                    "$gt": [
                      {
                        "$add": [
                          {
                            "$len": {
                              "$ref": "bindings.firstFrames"
                            }
                          },
                          {
                            "$len": {
                              "$ref": "bindings.lastFrames"
                            }
                          }
                        ]
                      },
                      0
                    ]
                  },
                  {
                    "$gt": [
                      {
                        "$len": {
                          "$ref": "bindings.referenceImages"
                        }
                      },
                      0
                    ]
                  }
                ]
              }
            },
            "message": "MiniMax2API 参考图集合不能与首帧或尾帧混用"
          },
          {
            "assert": {
              "$or": [
                {
                  "$eq": [
                    {
                      "$len": {
                        "$ref": "bindings.lastFrames"
                      }
                    },
                    0
                  ]
                },
                {
                  "$gt": [
                    {
                      "$len": {
                        "$ref": "bindings.firstFrames"
                      }
                    },
                    0
                  ]
                }
              ]
            },
            "message": "MiniMax2API 使用尾帧时必须同时提供首帧"
          },
          {
            "assert": {
              "$lte": [
                {
                  "$len": {
                    "$ref": "bindings.firstFrames"
                  }
                },
                1
              ]
            },
            "message": "MiniMax2API 最多支持 1 张首帧图片"
          },
          {
            "assert": {
              "$lte": [
                {
                  "$len": {
                    "$ref": "bindings.lastFrames"
                  }
                },
                1
              ]
            },
            "message": "MiniMax2API 最多支持 1 张尾帧图片"
          },
          {
            "assert": {
              "$or": [
                {
                  "$ne": [
                    {
                      "$lower": {
                        "$ref": "request.model"
                      }
                    },
                    "minimax-h3-max"
                  ]
                },
                {
                  "$eq": [
                    {
                      "$len": {
                        "$ref": "bindings.referenceImages"
                      }
                    },
                    0
                  ]
                }
              ]
            },
            "message": "minimax-h3-max 不支持 reference_images 参考图集合"
          },
          {
            "assert": {
              "$or": [
                {
                  "$ne": [
                    {
                      "$lower": {
                        "$ref": "request.model"
                      }
                    },
                    "minimax-hailuo-2-3"
                  ]
                },
                {
                  "$eq": [
                    {
                      "$len": {
                        "$ref": "bindings.lastFrames"
                      }
                    },
                    0
                  ]
                }
              ]
            },
            "message": "minimax-hailuo-2-3 不支持尾帧图片"
          }
        ],
        "requestBindings": [
          {
            "name": "firstFrames",
            "value": {
              "$filter": {
                "from": {
                  "$sortByOrder": {
                    "$ref": "request.images"
                  }
                },
                "as": "media",
                "where": {
                  "$in": [
                    {
                      "$ref": "media.role"
                    },
                    [
                      "first_frame",
                      ""
                    ]
                  ]
                }
              }
            }
          },
          {
            "name": "lastFrames",
            "value": {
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
            }
          },
          {
            "name": "referenceImages",
            "value": {
              "$filter": {
                "from": {
                  "$sortByOrder": {
                    "$ref": "request.images"
                  }
                },
                "as": "media",
                "where": {
                  "$in": [
                    {
                      "$ref": "media.role"
                    },
                    [
                      "reference_image",
                      "subject_reference",
                      "style_reference"
                    ]
                  ]
                }
              }
            }
          },
          {
            "name": "operation",
            "value": {
              "$coalesce": [
                {
                  "$ref": "request.operation"
                },
                {
                  "$if": {
                    "condition": {
                      "$gt": [
                        {
                          "$len": {
                            "$ref": "bindings.referenceImages"
                          }
                        },
                        0
                      ]
                    },
                    "then": "reference_to_video",
                    "else": {
                      "$if": {
                        "condition": {
                          "$gt": [
                            {
                              "$len": {
                                "$ref": "request.images"
                              }
                            },
                            0
                          ]
                        },
                        "then": "image_to_video",
                        "else": "text_to_video"
                      }
                    }
                  }
                }
              ]
            }
          },
          {
            "name": "inputImageUrl",
            "value": {
              "$first": {
                "$map": {
                  "from": {
                    "$ref": "bindings.firstFrames"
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
            "name": "lastFrameUrl",
            "value": {
              "$first": {
                "$map": {
                  "from": {
                    "$ref": "bindings.lastFrames"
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
            "name": "referenceImageUrls",
            "value": {
              "$map": {
                "from": {
                  "$ref": "bindings.referenceImages"
                },
                "as": "media",
                "in": {
                  "$ref": "media.value"
                }
              }
            }
          },
          {
            "name": "referenceType",
            "value": {
              "$coalesce": [
                {
                  "$if": {
                    "condition": {
                      "$gt": [
                        {
                          "$len": {
                            "$ref": "bindings.firstFrames"
                          }
                        },
                        0
                      ]
                    },
                    "then": "first_frame",
                    "else": null
                  }
                },
                {
                  "$ref": "request.providerOptions.minimax2api-video.referenceType"
                }
              ]
            }
          }
        ],
        "create": {
          "method": "POST",
          "path": "/v1/videos/generations",
          "contentType": "application/json",
          "body": {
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
            "ratio": {
              "$omitEmpty": {
                "$if": {
                  "condition": {
                    "$ne": [
                      {
                        "$lower": {
                          "$ref": "request.model"
                        }
                      },
                      "minimax-hailuo-2-3"
                    ]
                  },
                  "then": {
                    "$ref": "request.aspectRatio"
                  },
                  "else": null
                }
              }
            },
            "resolution": {
              "$omitEmpty": {
                "$ref": "request.resolution"
              }
            },
            "input_image": {
              "$omitEmpty": {
                "$ref": "bindings.inputImageUrl"
              }
            },
            "last_frame_image": {
              "$omitEmpty": {
                "$ref": "bindings.lastFrameUrl"
              }
            },
            "reference_images": {
              "$omitEmpty": {
                "$ref": "bindings.referenceImageUrls"
              }
            },
            "reference_type": {
              "$omitEmpty": {
                "$ref": "bindings.referenceType"
              }
            },
            "account_id": {
              "$omitEmpty": {
                "$coalesce": [
                  {
                    "$ref": "request.providerOptions.minimax2api-video.accountId"
                  },
                  {
                    "$ref": "request.providerOptions.minimax2api-video.account_id"
                  }
                ]
              }
            }
          }
        },
        "poll": {
          "method": "GET",
          "path": "/v1/videos/{{taskId}}",
          "intervalSeconds": 5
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
                "$ref": "response.taskId"
              },
              {
                "$ref": "response.request_id"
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
                "$ref": "response.state"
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
                "$ref": "response.error"
              },
              {
                "$ref": "response.detail"
              },
              {
                "$ref": "response.message"
              },
              "MiniMax2API 视频任务失败"
            ]
          },
          "videos": {
            "$coalesce": [
              {
                "$ref": "response.url"
              },
              {
                "$ref": "response.data.0.url"
              },
              {
                "$ref": "response.video_url"
              },
              {
                "$ref": "response.result_url"
              },
              {
                "$ref": "response.output.url"
              }
            ]
          },
          "errorPaths": [
            "error.code",
            "error"
          ],
          "messagePaths": [
            "error.message",
            "error",
            "detail",
            "message"
          ],
          "resultEphemeral": true
        }
      }
    ]
  }
}
```
<!-- YINGCE_MANIFEST_CONTRACT_END -->
