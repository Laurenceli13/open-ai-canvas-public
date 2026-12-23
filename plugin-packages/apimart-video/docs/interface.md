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
| `images` | `image_urls` / `image_with_roles` | 按模型要求发送纯 URL 数组或带 `first_frame` / `last_frame` / `reference_image` 角色的数组。 |
| `videos` | `video_urls` | 按 order 排序的参考视频 URL。 |
| `audios` | `audio_urls` | 按 order 排序的参考音频 URL。 |
| `duration` | `duration` | 视频秒数。 |
| `aspectRatio` | `aspect_ratio` / `size` | 画幅比例；Grok 官方模型、Kling 使用 `aspect_ratio`，Seedance 2.5/2.6、HappyWan、Wan 3.0 与 Grok Ext 使用 `size`。 |
| `resolution` | `resolution` | 清晰度档位。 |
| `generateAudio` | `generate_audio` / `audio` | Seedance 使用 `generate_audio`，HappyWan / Wan 3.0 / Kling 2.6 使用 `audio`。 |
| `watermark` | `watermark` | 水印开关。 |

`providerOptions.apimart-video` 还支持：`negative_prompt`、`output_format`、`omni_reference_task_type`、`generation_type`、`prompt_extend`、`return_last_frame`、`seed`、`web_search`、`tools`、`nsfw_check`。

## 模型族映射

- **Grok Imagine 1.5 官方模型**：使用 `aspect_ratio` 与 `image_urls`，不发送 `image_with_roles`。
- **Grok Imagine 1.5 Ext**：使用 `size` 与 `image_with_roles`。
- **Seedance 2.5 Flash / 2.6 Flash**：使用 `size`、`generate_audio`、`output_format`、`omni_reference_task_type`；首尾帧通过 `image_with_roles` 传递，且 `image_to_video` 模式画幅固定为 `adaptive`，不支持样片参数。
- **Seedance 2.5**：支持 4K、30 张参考图、10 个参考视频和 10 个参考音频，并支持 APIMart 样片模式（`draft` / `draft_task_id`）。
- **Kling 3.0 Turbo**：首帧使用 `first_frame_image`，不发送 `image_urls`。
- **Kling 2.6**：按分辨率映射 `mode=std/pro`，音频或首尾帧会自动切到 `pro`；不发送 `resolution`。音频生成与尾帧互斥，不能同时启用。
- **HappyWan / HappyWan Prime**：支持 `image_with_roles`、`generation_type`、`omni_reference_task_type`、`audio`；HappyWan Prime 的 4K HDR 暂未开放，避免按普通 4K 少计费。
- **Wan 3.0 / Prime**：支持 `image_with_roles`、`generation_type`、`prompt_extend`、`audio`。

Seedance 2.5 使用 `draft_task_id` 渲染成片时，只发送模型、任务 ID 和可调整的输出参数（`resolution`、`output_format`、`return_last_frame`、`watermark`）；不会重发提示词、时长、画幅、参考素材、种子、音频或任务类型等草稿继承字段。

当前未开放 Seedance 2.5、HappyWan、HappyWan Prime 的 `extend` 生成模式。HappyWan Prime 已开放参考视频，并按各分辨率独立的输入视频秒价计费。

Grok Imagine 1.5 Ext（渠道模型 `grok-imagine-1.5-video-apimart`）的 `1080p` 仅支持文生视频或单张首帧；带参考图或尾帧时只能选择 `480p` / `720p`。

## 异步任务

创建响应中的 `data.0.task_id`、`data.task_id` 或 `data.id` 作为任务 ID。轮询状态读取 `data.status`，成功视频优先读取 `data.result.videos[].url[]`，同时兼容旧的 `data.result`、`data.video_url` 和 `data.output_url`。

插件把媒体地址标记为临时结果，宿主会在任务完成前下载并持久化，避免依赖上游短期 URL。轮询结果同时映射 `data.usage`，以及 `data.cost` / `data.credits_cost` 到统一用量，供 Token 结算与费用核对使用。

<!-- YINGCE_MANIFEST_CONTRACT_START -->
## Manifest 完整接口定义

以下 JSON 与插件包内实际 `manifest.json` 逐字段一致，覆盖插件身份、权限、配置、鉴权、参数、校验、创建、Agent、查询、取消、结果下载、响应和 Agent 响应映射。`documentation` 字段的值就是当前完整文档；为避免文档在自身内部无限递归，JSON 中仅用等义占位文本表示正文。

```json
{
  "apiVersion": "yingce.plugin/v2",
  "id": "apimart-video",
  "name": "APIMart Video",
  "version": "1.1.1",
  "author": "APIMart / LinkfoAI",
  "description": "APIMart 异步视频生成与任务查询协议，覆盖 Seedance、Kling、HappyWan、Wan3、Grok 等模型族的参数映射。",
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
          "layout": "image-urls-or-roles",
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
            "name": "generateAudio",
            "type": "boolean",
            "required": false,
            "mapping": "generate_audio/audio",
            "description": "是否生成带声音的视频；模型支持时映射为 generate_audio 或 audio。"
          },
          {
            "name": "watermark",
            "type": "boolean",
            "required": false,
            "mapping": "watermark",
            "description": "是否添加水印。"
          },
          {
            "name": "providerOptions",
            "type": "object",
            "required": false,
            "mapping": "provider-specific fields",
            "description": "APIMart 厂商扩展参数；支持 negative_prompt、output_format、omni_reference_task_type、generation_type、prompt_extend、return_last_frame、seed、web_search、tools 等。"
          }
        ],
        "videoDrafts": {
          "seedance-2.5": {
            "resolution": "480p",
            "finalResolutions": [
              "1080p",
              "4k"
            ]
          }
        },
        "validations": [
          {
            "assert": {
              "$or": [
                {
                  "$not": {
                    "$and": [
                      {
                        "$ref": "bindings.isKlingV26"
                      },
                      {
                        "$ref": "request.generateAudio"
                      }
                    ]
                  }
                },
                {
                  "$lte": [
                    {
                      "$len": {
                        "$ref": "request.images"
                      }
                    },
                    1
                  ]
                }
              ]
            },
            "message": "Kling 2.6 的音频生成与尾帧不能同时启用，请关闭音频或只保留首帧"
          },
          {
            "assert": {
              "$or": [
                {
                  "$not": {
                    "$and": [
                      {
                        "$ref": "bindings.isNewSeedance"
                      },
                      {
                        "$eq": [
                          {
                            "$ref": "bindings.operation"
                          },
                          "image_to_video"
                        ]
                      }
                    ]
                  }
                },
                {
                  "$eq": [
                    {
                      "$ref": "bindings.ratio"
                    },
                    "adaptive"
                  ]
                }
              ]
            },
            "message": "Seedance 2.5/2.6 Flash 的首尾帧模式只支持 adaptive 画幅"
          },
          {
            "assert": {
              "$or": [
                {
                  "$not": {
                    "$and": [
                      {
                        "$ref": "bindings.isNewSeedance"
                      },
                      {
                        "$eq": [
                          {
                            "$ref": "bindings.operation"
                          },
                          "image_to_video"
                        ]
                      }
                    ]
                  }
                },
                {
                  "$lte": [
                    {
                      "$len": {
                        "$ref": "request.images"
                      }
                    },
                    2
                  ]
                }
              ]
            },
            "message": "Seedance 2.5/2.6 Flash 的首尾帧模式最多发送首帧和尾帧两张图片"
          },
          {
            "assert": {
              "$or": [
                {
                  "$not": {
                    "$eq": [
                      {
                        "$ref": "bindings.operation"
                      },
                      "extend"
                    ]
                  }
                },
                {
                  "$not": {
                    "$in": [
                      {
                        "$ref": "bindings.model"
                      },
                      [
                        "seedance-2.5",
                        "happywan",
                        "happywan-prime"
                      ]
                    ]
                  }
                }
              ]
            },
            "message": "Seedance 2.5、HappyWan 与 HappyWan Prime 暂未开放 extend 模式"
          },
          {
            "assert": {
              "$or": [
                {
                  "$not": {
                    "$and": [
                      {
                        "$in": [
                          {
                            "$ref": "bindings.model"
                          },
                          [
                            "grok-imagine-1.5-video-apimart",
                            "grok-imagine-1.5-video-ext"
                          ]
                        ]
                      },
                      {
                        "$in": [
                          {
                            "$lower": {
                              "$trim": {
                                "$ref": "request.resolution"
                              }
                            }
                          },
                          [
                            "1080p",
                            "1080"
                          ]
                        ]
                      }
                    ]
                  }
                },
                {
                  "$eq": [
                    {
                      "$ref": "bindings.operation"
                    },
                    "text_to_video"
                  ]
                },
                {
                  "$and": [
                    {
                      "$eq": [
                        {
                          "$ref": "bindings.operation"
                        },
                        "image_to_video"
                      ]
                    },
                    {
                      "$eq": [
                        {
                          "$len": {
                            "$ref": "request.images"
                          }
                        },
                        1
                      ]
                    }
                  ]
                }
              ]
            },
            "message": "Grok Imagine 1.5 Ext 的 1080p 仅支持文生视频或单张首帧，参考图/尾帧请选择 480p/720p"
          }
        ],
        "requestBindings": [
          {
            "name": "model",
            "value": {
              "$lower": {
                "$trim": {
                  "$ref": "request.model"
                }
              }
            }
          },
          {
            "name": "isRoleImages",
            "value": {
              "$in": [
                {
                  "$ref": "bindings.model"
                },
                [
                  "grok-imagine-1.5-video-apimart",
                  "grok-imagine-1.5-video-ext",
                  "seedance-2-5-flash",
                  "seedance-2-6-flash",
                  "seedance-2.5",
                  "happywan",
                  "happywan-prime",
                  "wan3.0-video",
                  "wan3.0-video-prime"
                ]
              ]
            }
          },
          {
            "name": "isSeedance",
            "value": {
              "$in": [
                {
                  "$ref": "bindings.model"
                },
                [
                  "seedance-1-0-pro-fast",
                  "seedance-1-0-pro-quality",
                  "seedance-2.0-fast",
                  "seedance-2.0-mini",
                  "seedance-2-5-flash",
                  "seedance-2-6-flash",
                  "seedance-2.5"
                ]
              ]
            }
          },
          {
            "name": "isNewSeedance",
            "value": {
              "$in": [
                {
                  "$ref": "bindings.model"
                },
                [
                  "seedance-2-5-flash",
                  "seedance-2-6-flash",
                  "seedance-2.5"
                ]
              ]
            }
          },
          {
            "name": "isKlingV26",
            "value": {
              "$eq": [
                {
                  "$ref": "bindings.model"
                },
                "kling-v2-6"
              ]
            }
          },
          {
            "name": "isKling30",
            "value": {
              "$eq": [
                {
                  "$ref": "bindings.model"
                },
                "kling-3.0-turbo"
              ]
            }
          },
          {
            "name": "isGrok",
            "value": {
              "$in": [
                {
                  "$ref": "bindings.model"
                },
                [
                  "grok-imagine-video-1.5",
                  "grok-imagine-1.5-video-apimart",
                  "grok-imagine-1.5-video-ext"
                ]
              ]
            }
          },
          {
            "name": "isHappyWan",
            "value": {
              "$in": [
                {
                  "$ref": "bindings.model"
                },
                [
                  "happywan",
                  "happywan-prime"
                ]
              ]
            }
          },
          {
            "name": "isWan3",
            "value": {
              "$in": [
                {
                  "$ref": "bindings.model"
                },
                [
                  "wan3.0-video",
                  "wan3.0-video-prime"
                ]
              ]
            }
          },
          {
            "name": "isSeedance25",
            "value": {
              "$eq": [
                {
                  "$ref": "bindings.model"
                },
                "seedance-2.5"
              ]
            }
          },
          {
            "name": "draft",
            "value": {
              "$if": {
                "condition": {
                  "$ref": "bindings.isSeedance25"
                },
                "then": {
                  "$ref": "request.videoDraft.create"
                },
                "else": null
              }
            }
          },
          {
            "name": "draftTaskId",
            "value": {
              "$if": {
                "condition": {
                  "$ref": "bindings.isSeedance25"
                },
                "then": {
                  "$ref": "request.videoDraft.taskId"
                },
                "else": null
              }
            }
          },
          {
            "name": "isDraftFinalize",
            "value": {
              "$gt": [
                {
                  "$len": {
                    "$ref": "bindings.draftTaskId"
                  }
                },
                0
              ]
            }
          },
          {
            "name": "operation",
            "value": {
              "$coalesce": [
                {
                  "$ref": "request.operation"
                },
                "text_to_video"
              ]
            }
          },
          {
            "name": "ratio",
            "value": {
              "$if": {
                "condition": {
                  "$ref": "bindings.isGrok"
                },
                "then": {
                  "$coalesce": [
                    {
                      "$ref": "request.aspectRatio"
                    },
                    "16:9"
                  ]
                },
                "else": {
                  "$if": {
                    "condition": {
                      "$or": [
                        {
                          "$ref": "bindings.isNewSeedance"
                        },
                        {
                          "$ref": "bindings.isHappyWan"
                        },
                        {
                          "$ref": "bindings.isWan3"
                        }
                      ]
                    },
                    "then": {
                      "$coalesce": [
                        {
                          "$ref": "request.aspectRatio"
                        },
                        "adaptive"
                      ]
                    },
                    "else": {
                      "$coalesce": [
                        {
                          "$ref": "request.aspectRatio"
                        },
                        "16:9"
                      ]
                    }
                  }
                }
              }
            }
          },
          {
            "name": "klingMode",
            "value": {
              "$if": {
                "condition": {
                  "$or": [
                    {
                      "$ref": "request.generateAudio"
                    },
                    {
                      "$gt": [
                        {
                          "$len": {
                            "$ref": "request.images"
                          }
                        },
                        1
                      ]
                    },
                    {
                      "$in": [
                        {
                          "$lower": {
                            "$trim": {
                              "$ref": "request.resolution"
                            }
                          }
                        },
                        [
                          "1080p",
                          "1080",
                          "pro"
                        ]
                      ]
                    }
                  ]
                },
                "then": "pro",
                "else": "std"
              }
            }
          },
          {
            "name": "taskType",
            "value": {
              "$coalesce": [
                {
                  "$ref": "request.providerOptions.apimart-video.omni_reference_task_type"
                },
                {
                  "$if": {
                    "condition": {
                      "$eq": [
                        {
                          "$ref": "bindings.operation"
                        },
                        "extend"
                      ]
                    },
                    "then": "extend",
                    "else": {
                      "$if": {
                        "condition": {
                          "$eq": [
                            {
                              "$ref": "bindings.operation"
                            },
                            "reference_to_video"
                          ]
                        },
                        "then": "reference",
                        "else": "auto"
                      }
                    }
                  }
                }
              ]
            }
          },
          {
            "name": "generationType",
            "value": {
              "$coalesce": [
                {
                  "$ref": "request.providerOptions.apimart-video.generation_type"
                },
                {
                  "$if": {
                    "condition": {
                      "$eq": [
                        {
                          "$ref": "bindings.operation"
                        },
                        "reference_to_video"
                      ]
                    },
                    "then": "reference",
                    "else": {
                      "$if": {
                        "condition": {
                          "$eq": [
                            {
                              "$ref": "bindings.operation"
                            },
                            "image_to_video"
                          ]
                        },
                        "then": "frame",
                        "else": null
                      }
                    }
                  }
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
            "$merge": [
              {
                "model": {
                  "$ref": "request.model"
                },
                "prompt": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$gt": [
                          {
                            "$len": {
                              "$ref": "bindings.draftTaskId"
                            }
                          },
                          0
                        ]
                      },
                      "then": null,
                      "else": {
                        "$ref": "request.prompt"
                      }
                    }
                  }
                },
                "duration": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$gt": [
                          {
                            "$len": {
                              "$ref": "bindings.draftTaskId"
                            }
                          },
                          0
                        ]
                      },
                      "then": null,
                      "else": {
                        "$ref": "request.duration"
                      }
                    }
                  }
                },
                "size": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$and": [
                          {
                            "$ref": "bindings.isRoleImages"
                          },
                          {
                            "$not": {
                              "$ref": "bindings.isDraftFinalize"
                            }
                          }
                        ]
                      },
                      "then": {
                        "$ref": "bindings.ratio"
                      },
                      "else": null
                    }
                  }
                },
                "aspect_ratio": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$or": [
                          {
                            "$ref": "bindings.isRoleImages"
                          },
                          {
                            "$ref": "bindings.isDraftFinalize"
                          },
                          {
                            "$and": [
                              {
                                "$ref": "bindings.isKling30"
                              },
                              {
                                "$eq": [
                                  {
                                    "$ref": "bindings.operation"
                                  },
                                  "image_to_video"
                                ]
                              }
                            ]
                          }
                        ]
                      },
                      "then": null,
                      "else": {
                        "$ref": "bindings.ratio"
                      }
                    }
                  }
                },
                "resolution": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$ref": "bindings.isKlingV26"
                      },
                      "then": null,
                      "else": {
                        "$ref": "request.resolution"
                      }
                    }
                  }
                },
                "image_urls": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$or": [
                          {
                            "$ref": "bindings.isRoleImages"
                          },
                          {
                            "$ref": "bindings.isKling30"
                          },
                          {
                            "$ref": "bindings.isDraftFinalize"
                          }
                        ]
                      },
                      "then": null,
                      "else": {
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
                    }
                  }
                },
                "image_with_roles": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$and": [
                          {
                            "$ref": "bindings.isRoleImages"
                          },
                          {
                            "$not": {
                              "$ref": "bindings.isDraftFinalize"
                            }
                          }
                        ]
                      },
                      "then": {
                        "$map": {
                          "from": {
                            "$sortByOrder": {
                              "$ref": "request.images"
                            }
                          },
                          "as": "media",
                          "in": {
                            "url": {
                              "$ref": "media.value"
                            },
                            "role": {
                              "$if": {
                                "condition": {
                                  "$in": [
                                    {
                                      "$ref": "media.role"
                                    },
                                    [
                                      "first_frame",
                                      "last_frame",
                                      "reference_image"
                                    ]
                                  ]
                                },
                                "then": {
                                  "$ref": "media.role"
                                },
                                "else": {
                                  "$if": {
                                    "condition": {
                                      "$eq": [
                                        {
                                          "$ref": "request.operation"
                                        },
                                        "image_to_video"
                                      ]
                                    },
                                    "then": {
                                      "$if": {
                                        "condition": {
                                          "$eq": [
                                            {
                                              "$ref": "mediaIndex"
                                            },
                                            0
                                          ]
                                        },
                                        "then": "first_frame",
                                        "else": {
                                          "$if": {
                                            "condition": {
                                              "$eq": [
                                                {
                                                  "$ref": "mediaIndex"
                                                },
                                                1
                                              ]
                                            },
                                            "then": "last_frame",
                                            "else": "reference_image"
                                          }
                                        }
                                      }
                                    },
                                    "else": "reference_image"
                                  }
                                }
                              }
                            }
                          }
                        }
                      },
                      "else": null
                    }
                  }
                },
                "first_frame_image": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$ref": "bindings.isKling30"
                      },
                      "then": {
                        "$coalesce": [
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
                                  "$ref": "media.value"
                                }
                              }
                            }
                          },
                          {
                            "$first": {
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
                          }
                        ]
                      },
                      "else": null
                    }
                  }
                },
                "video_urls": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$ref": "bindings.isDraftFinalize"
                      },
                      "then": null,
                      "else": {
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
                    }
                  }
                },
                "audio_urls": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$ref": "bindings.isDraftFinalize"
                      },
                      "then": null,
                      "else": {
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
                  }
                }
              },
              {
                "generate_audio": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$and": [
                          {
                            "$ref": "bindings.isNewSeedance"
                          },
                          {
                            "$eq": [
                              {
                                "$len": {
                                  "$ref": "bindings.draftTaskId"
                                }
                              },
                              0
                            ]
                          }
                        ]
                      },
                      "then": {
                        "$ref": "request.generateAudio"
                      },
                      "else": null
                    }
                  }
                },
                "audio": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$and": [
                          {
                            "$not": {
                              "$ref": "bindings.isDraftFinalize"
                            }
                          },
                          {
                            "$or": [
                              {
                                "$ref": "bindings.isHappyWan"
                              },
                              {
                                "$ref": "bindings.isWan3"
                              }
                            ]
                          }
                        ]
                      },
                      "then": {
                        "$ref": "request.generateAudio"
                      },
                      "else": {
                        "$if": {
                          "condition": {
                            "$and": [
                              {
                                "$ref": "bindings.isKlingV26"
                              },
                              {
                                "$eq": [
                                  {
                                    "$ref": "bindings.klingMode"
                                  },
                                  "pro"
                                ]
                              }
                            ]
                          },
                          "then": {
                            "$if": {
                              "condition": {
                                "$ref": "request.generateAudio"
                              },
                              "then": true,
                              "else": null
                            }
                          },
                          "else": null
                        }
                      }
                    }
                  }
                },
                "mode": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$ref": "bindings.isKlingV26"
                      },
                      "then": {
                        "$ref": "bindings.klingMode"
                      },
                      "else": null
                    }
                  }
                },
                "watermark": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$and": [
                          {
                            "$ref": "request.watermark"
                          },
                          {
                            "$or": [
                              {
                                "$ref": "bindings.isNewSeedance"
                              },
                              {
                                "$ref": "bindings.isKlingV26"
                              },
                              {
                                "$ref": "bindings.isKling30"
                              },
                              {
                                "$ref": "bindings.isHappyWan"
                              },
                              {
                                "$ref": "bindings.isWan3"
                              }
                            ]
                          }
                        ]
                      },
                      "then": true,
                      "else": null
                    }
                  }
                },
                "negative_prompt": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$ref": "bindings.isKlingV26"
                      },
                      "then": {
                        "$ref": "request.providerOptions.apimart-video.negative_prompt"
                      },
                      "else": null
                    }
                  }
                },
                "output_format": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$ref": "bindings.isNewSeedance"
                      },
                      "then": {
                        "$ref": "request.providerOptions.apimart-video.output_format"
                      },
                      "else": null
                    }
                  }
                },
                "omni_reference_task_type": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$and": [
                          {
                            "$not": {
                              "$ref": "bindings.isDraftFinalize"
                            }
                          },
                          {
                            "$or": [
                              {
                                "$ref": "bindings.isNewSeedance"
                              },
                              {
                                "$ref": "bindings.isHappyWan"
                              }
                            ]
                          }
                        ]
                      },
                      "then": {
                        "$if": {
                          "condition": {
                            "$ne": [
                              {
                                "$ref": "bindings.taskType"
                              },
                              "auto"
                            ]
                          },
                          "then": {
                            "$ref": "bindings.taskType"
                          },
                          "else": null
                        }
                      },
                      "else": null
                    }
                  }
                },
                "generation_type": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$and": [
                          {
                            "$not": {
                              "$ref": "bindings.isDraftFinalize"
                            }
                          },
                          {
                            "$or": [
                              {
                                "$ref": "bindings.isHappyWan"
                              },
                              {
                                "$ref": "bindings.isWan3"
                              }
                            ]
                          }
                        ]
                      },
                      "then": {
                        "$ref": "bindings.generationType"
                      },
                      "else": null
                    }
                  }
                },
                "prompt_extend": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$ref": "bindings.isWan3"
                      },
                      "then": {
                        "$ref": "request.providerOptions.apimart-video.prompt_extend"
                      },
                      "else": null
                    }
                  }
                },
                "return_last_frame": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$or": [
                          {
                            "$ref": "bindings.isNewSeedance"
                          },
                          {
                            "$ref": "bindings.isHappyWan"
                          }
                        ]
                      },
                      "then": {
                        "$ref": "request.providerOptions.apimart-video.return_last_frame"
                      },
                      "else": null
                    }
                  }
                },
                "draft": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$and": [
                          {
                            "$ref": "bindings.isSeedance25"
                          },
                          {
                            "$eq": [
                              {
                                "$len": {
                                  "$ref": "bindings.draftTaskId"
                                }
                              },
                              0
                            ]
                          }
                        ]
                      },
                      "then": {
                        "$if": {
                          "condition": {
                            "$ref": "bindings.draft"
                          },
                          "then": true,
                          "else": null
                        }
                      },
                      "else": null
                    }
                  }
                },
                "draft_task_id": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$ref": "bindings.isSeedance25"
                      },
                      "then": {
                        "$ref": "bindings.draftTaskId"
                      },
                      "else": null
                    }
                  }
                },
                "web_search": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$ref": "bindings.isDraftFinalize"
                      },
                      "then": null,
                      "else": {
                        "$ref": "request.providerOptions.apimart-video.web_search"
                      }
                    }
                  }
                },
                "tools": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$ref": "bindings.isDraftFinalize"
                      },
                      "then": null,
                      "else": {
                        "$ref": "request.providerOptions.apimart-video.tools"
                      }
                    }
                  }
                },
                "seed": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$ref": "bindings.isDraftFinalize"
                      },
                      "then": null,
                      "else": {
                        "$ref": "request.providerOptions.apimart-video.seed"
                      }
                    }
                  }
                },
                "nsfw_check": {
                  "$omitEmpty": {
                    "$ref": "request.providerOptions.apimart-video.nsfw_check"
                  }
                }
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
            "$if": {
              "condition": {
                "$gt": [
                  {
                    "$len": {
                      "$ref": "response.data.result.videos"
                    }
                  },
                  0
                ]
              },
              "then": {
                "$map": {
                  "from": {
                    "$ref": "response.data.result.videos"
                  },
                  "as": "item",
                  "in": {
                    "url": {
                      "$coalesce": [
                        {
                          "$first": {
                            "$ref": "item.url"
                          }
                        },
                        {
                          "$ref": "item.video_url"
                        },
                        {
                          "$ref": "item.url"
                        }
                      ]
                    }
                  }
                }
              },
              "else": {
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
              }
            }
          },
          "progress": {
            "$ref": "response.data.progress"
          },
          "usage": {
            "$merge": [
              {
                "$coalesce": [
                  {
                    "$ref": "response.data.usage"
                  },
                  {
                    "$ref": "response.usage"
                  },
                  {}
                ]
              },
              {
                "$omitEmpty": {
                  "cost": {
                    "$ref": "response.data.cost"
                  },
                  "credits_cost": {
                    "$ref": "response.data.credits_cost"
                  }
                }
              }
            ]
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
