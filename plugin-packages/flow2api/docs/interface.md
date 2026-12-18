# Flow2API Interface

- 图片 Provider：`flow2api-image`
- 视频 Provider：`flow2api-video`
- 创建：`POST /v1/chat/completions`
- 鉴权：Bearer API Key
- 生命周期：同步响应

图片请求把提示词和参考图放入 OpenAI messages；结果从
`choices[0].message.content` 的 Markdown 图片地址中提取。视频请求最多发送
3 张参考图，不允许参考视频或参考音频；结果从正文 HTML `<video src="...">`
中提取。模型 ID 需要选择 Flow2API `/v1/models` 返回的完整名称。

服务端任务系统负责异步等待，前端不会直接发起长请求。Flow2API 请求失败、
正文没有媒体地址或服务重启中断时，由统一任务链路失败退款。没有媒体地址时
会返回“Flow2API 没有返回图片地址”或“Flow2API 没有返回视频地址”；上游
`error.message` 或 `message` 优先原样返回。

<!-- YINGCE_MANIFEST_CONTRACT_START -->
## Manifest 完整接口定义

以下 JSON 与插件包内实际 `manifest.json` 逐字段一致，覆盖插件身份、权限、配置、鉴权、参数、校验、创建、Agent、查询、取消、结果下载、响应和 Agent 响应映射。`documentation` 字段的值就是当前完整文档；为避免文档在自身内部无限递归，JSON 中仅用等义占位文本表示正文。

```json
{
  "apiVersion": "yingce.plugin/v2",
  "id": "flow2api",
  "name": "Flow2API",
  "version": "1.0.1",
  "author": "Flow2API / 影策",
  "description": "Google Flow 的 OpenAI Chat Completions 图片与视频协议。",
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
        "id": "flow2api-image",
        "label": "Flow2API 图片生成",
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
        "baseUrl": "https://flow.example.com",
        "requiresPublicMediaUrls": false,
        "auth": {
          "type": "bearer",
          "field": "apiKey"
        },
        "imageParameters": [
          {
            "name": "imageResolution",
            "label": "模型分辨率档",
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
            "name": "count",
            "label": "生成数量",
            "type": "integer",
            "binding": "imageCount",
            "min": 1,
            "max": 4,
            "step": 1,
            "default": 1
          }
        ],
        "parameters": [
          {
            "name": "model",
            "type": "string",
            "required": true,
            "mapping": "model",
            "description": "Flow2API 图片模型 ID。"
          },
          {
            "name": "prompt",
            "type": "string",
            "required": true,
            "mapping": "messages",
            "description": "图片提示词。"
          },
          {
            "name": "images",
            "type": "media[]",
            "required": false,
            "mapping": "messages",
            "description": "参考图，使用 URL 或 Data URL。"
          },
          {
            "name": "resolution",
            "type": "string",
            "required": false,
            "mapping": "billing-only",
            "description": "由模型名后缀对应 1K、2K 或 4K；不发送独立字段。"
          }
        ],
        "create": {
          "method": "POST",
          "path": "/v1/chat/completions",
          "contentType": "application/json",
          "body": {
            "model": {
              "$ref": "request.model"
            },
            "messages": [
              {
                "role": "user",
                "content": {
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
                    "then": {
                      "$concatArrays": [
                        [
                          {
                            "type": "text",
                            "text": {
                              "$ref": "request.prompt"
                            }
                          }
                        ],
                        {
                          "$map": {
                            "from": {
                              "$sortByOrder": {
                                "$ref": "request.images"
                              }
                            },
                            "as": "media",
                            "in": {
                              "type": "image_url",
                              "image_url": {
                                "url": {
                                  "$coalesce": [
                                    {
                                      "$ref": "media.dataUrl"
                                    },
                                    {
                                      "$ref": "media.url"
                                    }
                                  ]
                                }
                              }
                            }
                          }
                        }
                      ]
                    },
                    "else": {
                      "$ref": "request.prompt"
                    }
                  }
                }
              }
            ],
            "stream": false
          }
        },
        "response": {
          "status": {
            "$if": {
              "condition": {
                "$regexExtract": [
                  {
                    "$coalesce": [
                      {
                        "$ref": "response.choices.0.message.content"
                      },
                      {
                        "$ref": "response.choices.0.delta.content"
                      }
                    ]
                  },
                  "!\\[[^\\]]*\\]\\((https?://[^)\\s]+)\\)",
                  1
                ]
              },
              "then": "succeeded",
              "else": "failed"
            }
          },
          "message": {
            "$coalesce": [
              {
                "$ref": "response.error.message"
              },
              {
                "$if": {
                  "condition": {
                    "$regexExtract": [
                      {
                        "$coalesce": [
                          {
                            "$ref": "response.choices.0.message.content"
                          },
                          {
                            "$ref": "response.choices.0.delta.content"
                          }
                        ]
                      },
                      "!\\[[^\\]]*\\]\\((https?://[^)\\s]+)\\)",
                      1
                    ]
                  },
                  "then": null,
                  "else": {
                    "$coalesce": [
                      {
                        "$ref": "response.message"
                      },
                      "Flow2API 没有返回图片地址"
                    ]
                  }
                }
              }
            ]
          },
          "images": [
            {
              "url": {
                "$regexExtract": [
                  {
                    "$coalesce": [
                      {
                        "$ref": "response.choices.0.message.content"
                      },
                      {
                        "$ref": "response.choices.0.delta.content"
                      }
                    ]
                  },
                  "!\\[[^\\]]*\\]\\((https?://[^)\\s]+)\\)",
                  1
                ]
              }
            }
          ],
          "errorPaths": [
            "error.code"
          ],
          "messagePaths": [
            "error.message",
            "message"
          ],
          "resultEphemeral": true
        }
      },
      {
        "id": "flow2api-video",
        "label": "Flow2API 视频生成",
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
        "baseUrl": "https://flow.example.com",
        "requiresPublicMediaUrls": false,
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
            "description": "Flow2API 视频模型 ID，时长和画幅由模型名决定。"
          },
          {
            "name": "prompt",
            "type": "string",
            "required": true,
            "mapping": "messages",
            "description": "视频提示词。"
          },
          {
            "name": "images",
            "type": "media[]",
            "required": false,
            "mapping": "messages",
            "description": "最多 3 张参考图；首帧、尾帧和普通参考图按业务顺序发送。"
          },
          {
            "name": "duration",
            "type": "integer",
            "required": false,
            "mapping": "billing-only",
            "description": "实际时长由模型名后缀决定。"
          },
          {
            "name": "aspectRatio",
            "type": "string",
            "required": false,
            "mapping": "billing-only",
            "description": "实际画幅由模型名 portrait/landscape 决定。"
          },
          {
            "name": "resolution",
            "type": "string",
            "required": false,
            "mapping": "billing-only",
            "description": "Flow2API 视频按 720P 档计费。"
          }
        ],
        "validations": [
          {
            "assert": {
              "$lte": [
                {
                  "$len": {
                    "$ref": "request.images"
                  }
                },
                3
              ]
            },
            "message": "Flow2API 最多支持 3 张参考图"
          },
          {
            "assert": {
              "$eq": [
                {
                  "$len": {
                    "$ref": "request.videos"
                  }
                },
                0
              ]
            },
            "message": "Flow2API 当前不支持参考视频"
          },
          {
            "assert": {
              "$eq": [
                {
                  "$len": {
                    "$ref": "request.audios"
                  }
                },
                0
              ]
            },
            "message": "Flow2API 当前不支持参考音频"
          }
        ],
        "create": {
          "method": "POST",
          "path": "/v1/chat/completions",
          "contentType": "application/json",
          "body": {
            "model": {
              "$ref": "request.model"
            },
            "messages": [
              {
                "role": "user",
                "content": {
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
                    "then": {
                      "$concatArrays": [
                        [
                          {
                            "type": "text",
                            "text": {
                              "$ref": "request.prompt"
                            }
                          }
                        ],
                        {
                          "$map": {
                            "from": {
                              "$sortByOrder": {
                                "$ref": "request.images"
                              }
                            },
                            "as": "media",
                            "in": {
                              "type": "image_url",
                              "image_url": {
                                "url": {
                                  "$coalesce": [
                                    {
                                      "$ref": "media.dataUrl"
                                    },
                                    {
                                      "$ref": "media.url"
                                    }
                                  ]
                                }
                              }
                            }
                          }
                        }
                      ]
                    },
                    "else": {
                      "$ref": "request.prompt"
                    }
                  }
                }
              }
            ],
            "stream": false
          }
        },
        "response": {
          "status": {
            "$if": {
              "condition": {
                "$regexExtract": [
                  {
                    "$coalesce": [
                      {
                        "$ref": "response.choices.0.message.content"
                      },
                      {
                        "$ref": "response.choices.0.delta.content"
                      }
                    ]
                  },
                  "(?i)<video\\b[^>]*\\bsrc=['\\\"](https?://[^'\\\"]+)['\\\"]",
                  1
                ]
              },
              "then": "succeeded",
              "else": "failed"
            }
          },
          "message": {
            "$coalesce": [
              {
                "$ref": "response.error.message"
              },
              {
                "$if": {
                  "condition": {
                    "$regexExtract": [
                      {
                        "$coalesce": [
                          {
                            "$ref": "response.choices.0.message.content"
                          },
                          {
                            "$ref": "response.choices.0.delta.content"
                          }
                        ]
                      },
                      "(?i)<video\\b[^>]*\\bsrc=['\\\"](https?://[^'\\\"]+)['\\\"]",
                      1
                    ]
                  },
                  "then": null,
                  "else": {
                    "$coalesce": [
                      {
                        "$ref": "response.message"
                      },
                      "Flow2API 没有返回视频地址"
                    ]
                  }
                }
              }
            ]
          },
          "videos": [
            {
              "url": {
                "$regexExtract": [
                  {
                    "$coalesce": [
                      {
                        "$ref": "response.choices.0.message.content"
                      },
                      {
                        "$ref": "response.choices.0.delta.content"
                      }
                    ]
                  },
                  "(?i)<video\\b[^>]*\\bsrc=['\\\"](https?://[^'\\\"]+)['\\\"]",
                  1
                ]
              }
            }
          ],
          "errorPaths": [
            "error.code"
          ],
          "messagePaths": [
            "error.message",
            "message"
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
