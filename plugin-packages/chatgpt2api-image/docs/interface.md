# ChatGPT2API Image Interface

- Provider ID：`chatgpt2api-image`
- 能力：`image`
- 文生图：`POST /v1/images/generations`
- 参考图编辑：`POST /v1/images/edits`
- 鉴权：Bearer API Key
- 输出格式：`png`、`jpeg`、`webp`、`gif`、`svg`

PNG、JPEG、WebP 可以用于文生图与参考图编辑；GIF 和 SVG 只允许
`gpt-image-2.6`、`gpt-image-2.6-flare`、`gpt-image-2.6-sunburst`。SVG
只能文生图，不能携带参考图。GIF 请求会发送 `output_format=gif`、
`frame_count` 与 `frame_duration_ms`；静态格式不发送帧参数。Base URL
由管理员渠道填写，例如 ChatGPT2API 服务的 OpenAI 兼容入口。
`data` 为空或没有可用 URL/Base64 时，任务按失败处理并进入统一退款链路。

<!-- YINGCE_MANIFEST_CONTRACT_START -->
## Manifest 完整接口定义

以下 JSON 与插件包内实际 `manifest.json` 逐字段一致，覆盖插件身份、权限、配置、鉴权、参数、校验、创建、Agent、查询、取消、结果下载、响应和 Agent 响应映射。`documentation` 字段的值就是当前完整文档；为避免文档在自身内部无限递归，JSON 中仅用等义占位文本表示正文。

```json
{
  "apiVersion": "yingce.plugin/v2",
  "id": "chatgpt2api-image",
  "name": "ChatGPT2API Image",
  "version": "1.0.0",
  "author": "ChatGPT2API / 影策",
  "description": "支持 PNG、JPEG、WebP、GIF 与 SVG 输出格式的图片协议。",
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
        "id": "chatgpt2api-image",
        "label": "ChatGPT2API 图片生成",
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
        "requiresPublicMediaUrls": false,
        "auth": {
          "type": "bearer",
          "field": "apiKey"
        },
        "imageParameters": [
          {
            "name": "size",
            "label": "画幅 / 尺寸",
            "type": "string",
            "binding": "aspectRatio",
            "encoding": "pixels",
            "pricing": true
          },
          {
            "name": "imageResolution",
            "label": "分辨率",
            "type": "string",
            "binding": "resolution",
            "values": [
              "1k",
              "2k",
              "4k"
            ],
            "default": "1k",
            "pricing": true
          },
          {
            "name": "quality",
            "label": "图片质量",
            "type": "string",
            "binding": "quality",
            "pricing": true
          },
          {
            "name": "count",
            "label": "生成数量",
            "type": "integer",
            "binding": "imageCount",
            "min": 1,
            "max": 100,
            "step": 1,
            "default": 1
          },
          {
            "name": "outputFormat",
            "label": "输出格式",
            "type": "string",
            "binding": "providerOptions.chatgpt2api-image.output_format",
            "values": [
              "png",
              "jpeg",
              "webp",
              "gif",
              "svg"
            ],
            "default": "png",
            "pricing": true,
            "enabled": true
          },
          {
            "name": "frameCount",
            "label": "GIF 帧数",
            "type": "integer",
            "binding": "providerOptions.chatgpt2api-image.frame_count",
            "min": 2,
            "max": 60,
            "step": 1,
            "default": 6,
            "enabled": false
          },
          {
            "name": "frameDurationMs",
            "label": "GIF 帧间隔（毫秒）",
            "type": "integer",
            "binding": "providerOptions.chatgpt2api-image.frame_duration_ms",
            "min": 50,
            "max": 2000,
            "step": 10,
            "default": 150,
            "enabled": false
          }
        ],
        "parameters": [
          {
            "name": "model",
            "type": "string",
            "required": true,
            "mapping": "model",
            "description": "ChatGPT2API 图片模型 ID。"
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
            "required": false,
            "mapping": "multipart image",
            "description": "参考图或编辑源图。SVG 不支持参考图。"
          },
          {
            "name": "imageCount",
            "type": "integer",
            "required": false,
            "mapping": "n",
            "description": "生成张数。"
          },
          {
            "name": "aspectRatio",
            "type": "string",
            "required": false,
            "mapping": "size",
            "description": "输出尺寸或比例。"
          },
          {
            "name": "resolution",
            "type": "string",
            "required": false,
            "mapping": "billing-only",
            "description": "1K、2K 或 4K 计费档。"
          },
          {
            "name": "quality",
            "type": "string",
            "required": false,
            "mapping": "quality",
            "description": "图片质量。"
          },
          {
            "name": "providerOptions",
            "type": "object",
            "required": false,
            "mapping": "provider-specific fields",
            "description": "输出格式与 GIF 帧参数。"
          }
        ],
        "validations": [
          {
            "assert": {
              "$or": [
                {
                  "$ne": [
                    {
                      "$lower": {
                        "$ref": "request.providerOptions.chatgpt2api-image.output_format"
                      }
                    },
                    "svg"
                  ]
                },
                {
                  "$eq": [
                    {
                      "$len": {
                        "$ref": "request.images"
                      }
                    },
                    0
                  ]
                }
              ]
            },
            "message": "SVG 只支持文生图，请移除参考图"
          },
          {
            "assert": {
              "$or": [
                {
                  "$not": {
                    "$in": [
                      {
                        "$lower": {
                          "$ref": "request.providerOptions.chatgpt2api-image.output_format"
                        }
                      },
                      [
                        "gif",
                        "svg"
                      ]
                    ]
                  }
                },
                {
                  "$in": [
                    {
                      "$trim": {
                        "$ref": "request.model"
                      }
                    },
                    [
                      "gpt-image-2.6",
                      "gpt-image-2.6-flare",
                      "gpt-image-2.6-sunburst"
                    ]
                  ]
                }
              ]
            },
            "message": "GIF 和 SVG 只支持 gpt-image-2.6、gpt-image-2.6-flare 与 gpt-image-2.6-sunburst"
          }
        ],
        "create": {
          "method": "POST",
          "path": "/v1/images/generations",
          "pathTemplate": {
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
              "then": "/v1/images/edits",
              "else": "/v1/images/generations"
            }
          },
          "contentType": "application/json",
          "contentTypeTemplate": {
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
              "then": "multipart/form-data",
              "else": "application/json"
            }
          },
          "files": [
            {
              "name": "image",
              "source": {
                "$if": {
                  "condition": {
                    "$eq": [
                      {
                        "$len": {
                          "$filter": {
                            "from": {
                              "$ref": "request.images"
                            },
                            "as": "media",
                            "where": {
                              "$ne": [
                                {
                                  "$ref": "media.role"
                                },
                                "mask"
                              ]
                            }
                          }
                        }
                      },
                      1
                    ]
                  },
                  "then": {
                    "$filter": {
                      "from": {
                        "$sortByOrder": {
                          "$ref": "request.images"
                        }
                      },
                      "as": "media",
                      "where": {
                        "$ne": [
                          {
                            "$ref": "media.role"
                          },
                          "mask"
                        ]
                      }
                    }
                  },
                  "else": null
                }
              },
              "filename": "image.png"
            },
            {
              "name": "image[]",
              "source": {
                "$if": {
                  "condition": {
                    "$gt": [
                      {
                        "$len": {
                          "$filter": {
                            "from": {
                              "$ref": "request.images"
                            },
                            "as": "media",
                            "where": {
                              "$ne": [
                                {
                                  "$ref": "media.role"
                                },
                                "mask"
                              ]
                            }
                          }
                        }
                      },
                      1
                    ]
                  },
                  "then": {
                    "$filter": {
                      "from": {
                        "$sortByOrder": {
                          "$ref": "request.images"
                        }
                      },
                      "as": "media",
                      "where": {
                        "$ne": [
                          {
                            "$ref": "media.role"
                          },
                          "mask"
                        ]
                      }
                    }
                  },
                  "else": null
                }
              }
            },
            {
              "name": "mask",
              "source": {
                "$first": {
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
                        "mask"
                      ]
                    }
                  }
                }
              },
              "filename": "mask.png"
            }
          ],
          "body": {
            "model": {
              "$ref": "request.model"
            },
            "prompt": {
              "$ref": "request.prompt"
            },
            "n": {
              "$coalesce": [
                {
                  "$ref": "request.imageCount"
                },
                1
              ]
            },
            "size": {
              "$omitEmpty": {
                "$if": {
                  "condition": {
                    "$in": [
                      {
                        "$lower": {
                          "$trim": {
                            "$ref": "request.aspectRatio"
                          }
                        }
                      },
                      [
                        "",
                        "auto"
                      ]
                    ]
                  },
                  "then": null,
                  "else": {
                    "$ref": "request.aspectRatio"
                  }
                }
              }
            },
            "quality": {
              "$omitEmpty": {
                "$if": {
                  "condition": {
                    "$in": [
                      {
                        "$lower": {
                          "$trim": {
                            "$ref": "request.quality"
                          }
                        }
                      },
                      [
                        "",
                        "auto"
                      ]
                    ]
                  },
                  "then": null,
                  "else": {
                    "$ref": "request.quality"
                  }
                }
              }
            },
            "response_format": "b64_json",
            "output_format": {
              "$coalesce": [
                {
                  "$lower": {
                    "$ref": "request.providerOptions.chatgpt2api-image.output_format"
                  }
                },
                "png"
              ]
            },
            "frame_count": {
              "$if": {
                "condition": {
                  "$eq": [
                    {
                      "$lower": {
                        "$ref": "request.providerOptions.chatgpt2api-image.output_format"
                      }
                    },
                    "gif"
                  ]
                },
                "then": {
                  "$coalesce": [
                    {
                      "$ref": "request.providerOptions.chatgpt2api-image.frame_count"
                    },
                    6
                  ]
                },
                "else": null
              }
            },
            "frame_duration_ms": {
              "$if": {
                "condition": {
                  "$eq": [
                    {
                      "$lower": {
                        "$ref": "request.providerOptions.chatgpt2api-image.output_format"
                      }
                    },
                    "gif"
                  ]
                },
                "then": {
                  "$coalesce": [
                    {
                      "$ref": "request.providerOptions.chatgpt2api-image.frame_duration_ms"
                    },
                    150
                  ]
                },
                "else": null
              }
            }
          }
        },
        "response": {
          "status": {
            "$if": {
              "condition": {
                "$gt": [
                  {
                    "$len": {
                      "$ref": "response.data"
                    }
                  },
                  0
                ]
              },
              "then": "succeeded",
              "else": "failed"
            }
          },
          "message": {
            "$if": {
              "condition": {
                "$gt": [
                  {
                    "$len": {
                      "$ref": "response.data"
                    }
                  },
                  0
                ]
              },
              "then": null,
              "else": "ChatGPT2API 没有返回图片"
            }
          },
          "images": {
            "$map": {
              "from": {
                "$ref": "response.data"
              },
              "as": "item",
              "in": {
                "url": {
                  "$omitEmpty": {
                    "$ref": "item.url"
                  }
                },
                "b64_json": {
                  "$omitEmpty": {
                    "$ref": "item.b64_json"
                  }
                },
                "output_format": {
                  "$omitEmpty": {
                    "$coalesce": [
                      {
                        "$ref": "item.output_format"
                      },
                      {
                        "$ref": "response.output_format"
                      }
                    ]
                  }
                }
              }
            }
          },
          "errorPaths": [
            "error.code",
            "code"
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
