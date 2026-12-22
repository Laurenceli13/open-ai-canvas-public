# APIMart Midjourney 接口

## 协议身份

- Provider ID：`apimart-midjourney`
- 能力：`image`
- 默认 Base URL：`https://api.apimart.ai`
- 鉴权：`Authorization: Bearer <API Key>`
- 创建：`POST /v1/midjourney/generations`
- 查询：`GET /v1/tasks/{taskId}?language=zh`

## 参数

请求体不发送 `model`，路由会为 Midjourney 入口自动注入模型。支持 `prompt`、`image_urls`、`size`、`quality`、`version`、`speed`、`raw`、`niji`、`stylize`、`chaos`、`weird`、`tile`、`seed`、`negative_prompt`、`iw`、`cw`、`sw`、`cref`、`sref`、`personalize`、`dref`、`dw`、`draft`、`hd`、`stop`、`extra`。

参考图最多 4 张。主版本支持 `8.2`、`8.1`、`7`、`6.1`、`5.2`、`5.1`；前端选择 `niji 8`、`niji 7`、`niji 6` 时会归一为官方请求 `version: "8"/"7"/"6"` 且 `niji: true`。速度支持 `relax`、`fast`、`turbo`。Niji 8 不支持 `quality`、`cref`、`dref`、`stop`，且 `iw` 最大为 2；`draft` 与 `hd` 互斥。

首期仅允许单次提交：请求可省略 `repeat` 或传 `repeat: 1`，请求体不会发送 `repeat`；`repeat: 2–40` 会被拒绝，多任务需分别提交并按次计费。

## 响应

创建任务兼容 `data[0].task_id`、`data.task_id` 与 `data.id`。统一任务查询成功后从 `data.result.images[].url[]` 展平输出图片；`grid_image_url` 与 MJ 风格 `image_urls` 仍由统一任务接口返回的结构兼容。临时 URL 会由宿主立即下载并持久化。

<!-- YINGCE_MANIFEST_CONTRACT_START -->
## Manifest 完整接口定义

以下 JSON 与插件包内实际 `manifest.json` 逐字段一致，覆盖插件身份、权限、配置、鉴权、参数、校验、创建、Agent、查询、取消、结果下载、响应和 Agent 响应映射。`documentation` 字段的值就是当前完整文档；为避免文档在自身内部无限递归，JSON 中仅用等义占位文本表示正文。

```json
{
  "apiVersion": "yingce.plugin/v2",
  "id": "apimart-midjourney",
  "name": "APIMart Midjourney",
  "version": "1.0.0",
  "author": "APIMart / 影策",
  "description": "APIMart Midjourney Imagine 异步生成协议；创建任务使用 /v1/midjourney/generations，任务统一通过 /v1/tasks/{task_id} 查询。",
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
        "id": "apimart-midjourney",
        "label": "APIMart Midjourney",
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
        "baseUrl": "https://api.apimart.ai",
        "requiresPublicMediaUrls": false,
        "auth": {
          "type": "bearer",
          "field": "apiKey"
        },
        "imageParameters": [
          {
            "name": "size",
            "label": "画幅比例",
            "type": "string",
            "default": "1:1",
            "pricing": true,
            "binding": "aspectRatio",
            "encoding": "ratio"
          },
          {
            "name": "quality",
            "label": "质量",
            "type": "string",
            "values": [
              "0.25",
              "0.5",
              "1",
              "2"
            ],
            "default": "1",
            "pricing": true,
            "binding": "quality"
          },
          {
            "name": "version",
            "label": "Midjourney 版本",
            "type": "string",
            "values": [
              "8.2",
              "8.1",
              "7",
              "6.1",
              "5.2",
              "5.1",
              "niji 8",
              "niji 7",
              "niji 6"
            ],
            "default": "8.2",
            "pricing": true,
            "binding": "providerOptions.apimart-midjourney.version"
          },
          {
            "name": "speed",
            "label": "生成速度",
            "type": "string",
            "values": [
              "relax",
              "fast",
              "turbo"
            ],
            "default": "relax",
            "pricing": true,
            "binding": "providerOptions.apimart-midjourney.speed"
          },
          {
            "name": "niji",
            "label": "Niji 模式",
            "type": "boolean",
            "default": false,
            "binding": "providerOptions.apimart-midjourney.niji"
          },
          {
            "name": "raw",
            "label": "Raw 模式",
            "type": "boolean",
            "default": false,
            "binding": "providerOptions.apimart-midjourney.raw"
          },
          {
            "name": "stylize",
            "label": "风格化",
            "type": "integer",
            "min": 0,
            "max": 1000,
            "step": 1,
            "default": 100,
            "binding": "providerOptions.apimart-midjourney.stylize"
          },
          {
            "name": "chaos",
            "label": "Chaos",
            "type": "integer",
            "min": 0,
            "max": 100,
            "step": 1,
            "default": 0,
            "binding": "providerOptions.apimart-midjourney.chaos"
          },
          {
            "name": "weird",
            "label": "Weird",
            "type": "integer",
            "min": 0,
            "max": 3000,
            "step": 1,
            "default": 0,
            "binding": "providerOptions.apimart-midjourney.weird"
          },
          {
            "name": "tile",
            "label": "无缝贴图",
            "type": "boolean",
            "default": false,
            "binding": "providerOptions.apimart-midjourney.tile"
          },
          {
            "name": "seed",
            "label": "随机种子",
            "type": "integer",
            "min": 0,
            "max": 4294967295,
            "step": 1,
            "binding": "providerOptions.apimart-midjourney.seed"
          },
          {
            "name": "negativePrompt",
            "label": "反向提示词",
            "type": "string",
            "maxLength": 4000,
            "binding": "providerOptions.apimart-midjourney.negative_prompt"
          },
          {
            "name": "iw",
            "label": "图片权重",
            "type": "number",
            "min": 0,
            "max": 3,
            "step": 0.1,
            "default": 1,
            "binding": "providerOptions.apimart-midjourney.iw"
          },
          {
            "name": "cw",
            "label": "角色权重",
            "type": "integer",
            "min": 0,
            "max": 100,
            "step": 1,
            "binding": "providerOptions.apimart-midjourney.cw"
          },
          {
            "name": "sw",
            "label": "风格权重",
            "type": "integer",
            "min": 0,
            "max": 1000,
            "step": 1,
            "binding": "providerOptions.apimart-midjourney.sw"
          },
          {
            "name": "cref",
            "label": "角色参考",
            "type": "string",
            "maxLength": 2000,
            "binding": "providerOptions.apimart-midjourney.cref"
          },
          {
            "name": "sref",
            "label": "风格参考",
            "type": "string",
            "maxLength": 2000,
            "binding": "providerOptions.apimart-midjourney.sref"
          },
          {
            "name": "personalize",
            "label": "个性化代码",
            "type": "string",
            "maxLength": 1000,
            "binding": "providerOptions.apimart-midjourney.personalize"
          },
          {
            "name": "dref",
            "label": "深度参考",
            "type": "string",
            "maxLength": 2000,
            "binding": "providerOptions.apimart-midjourney.dref"
          },
          {
            "name": "dw",
            "label": "深度权重",
            "type": "number",
            "min": 0,
            "max": 100,
            "step": 0.1,
            "binding": "providerOptions.apimart-midjourney.dw"
          },
          {
            "name": "draft",
            "label": "Draft 模式",
            "type": "boolean",
            "default": false,
            "binding": "providerOptions.apimart-midjourney.draft"
          },
          {
            "name": "hd",
            "label": "HD 模式",
            "type": "boolean",
            "default": false,
            "binding": "providerOptions.apimart-midjourney.hd"
          },
          {
            "name": "stop",
            "label": "提前停止",
            "type": "integer",
            "min": 10,
            "max": 100,
            "step": 1,
            "binding": "providerOptions.apimart-midjourney.stop"
          },
          {
            "name": "extra",
            "label": "额外 Midjourney 参数",
            "type": "string",
            "maxLength": 1000,
            "binding": "providerOptions.apimart-midjourney.extra"
          }
        ],
        "parameters": [
          {
            "name": "model",
            "type": "string",
            "required": true,
            "mapping": "not sent",
            "description": "Midjourney 模型占位；路由会自动注入 model=midjourney，请求体不发送 model。"
          },
          {
            "name": "prompt",
            "type": "string",
            "required": true,
            "mapping": "prompt",
            "description": "Midjourney 提示词，可包含原生参数。"
          },
          {
            "name": "images",
            "type": "media[]",
            "required": false,
            "mapping": "image_urls",
            "description": "最多 4 张参考图，支持公网 URL 或 Data URI。"
          },
          {
            "name": "aspectRatio",
            "type": "string",
            "required": false,
            "mapping": "size",
            "description": "画幅比例。"
          },
          {
            "name": "quality",
            "type": "string",
            "required": false,
            "mapping": "quality",
            "description": "0.25 / 0.5 / 1 / 2；Niji 8 不支持。"
          },
          {
            "name": "providerOptions",
            "type": "object",
            "required": false,
            "mapping": "version / speed / stylize / chaos / weird / draft / hd / extra",
            "description": "Midjourney 结构化参数。"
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
            "name": "imageUrls",
            "value": {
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
          {
            "name": "requestedSize",
            "value": {
              "$coalesce": [
                {
                  "$lower": {
                    "$trim": {
                      "$ref": "request.aspectRatio"
                    }
                  }
                },
                "1:1"
              ]
            }
          },
          {
            "name": "rawVersion",
            "value": {
              "$coalesce": [
                {
                  "$lower": {
                    "$trim": {
                      "$ref": "request.providerOptions.apimart-midjourney.version"
                    }
                  }
                },
                "8.2"
              ]
            }
          },
          {
            "name": "isNijiVersion",
            "value": {
              "$in": [
                {
                  "$ref": "bindings.rawVersion"
                },
                [
                  "niji 8",
                  "niji 7",
                  "niji 6"
                ]
              ]
            }
          },
          {
            "name": "version",
            "value": {
              "$if": {
                "condition": {
                  "$ref": "bindings.isNijiVersion"
                },
                "then": {
                  "$last": {
                    "$split": [
                      {
                        "$ref": "bindings.rawVersion"
                      },
                      " "
                    ]
                  }
                },
                "else": {
                  "$ref": "bindings.rawVersion"
                }
              }
            }
          },
          {
            "name": "speed",
            "value": {
              "$coalesce": [
                {
                  "$lower": {
                    "$trim": {
                      "$ref": "request.providerOptions.apimart-midjourney.speed"
                    }
                  }
                },
                "relax"
              ]
            }
          },
          {
            "name": "niji",
            "value": {
              "$or": [
                {
                  "$coalesce": [
                    {
                      "$ref": "request.providerOptions.apimart-midjourney.niji"
                    },
                    false
                  ]
                },
                {
                  "$ref": "bindings.isNijiVersion"
                }
              ]
            }
          },
          {
            "name": "raw",
            "value": {
              "$coalesce": [
                {
                  "$ref": "request.providerOptions.apimart-midjourney.raw"
                },
                false
              ]
            }
          },
          {
            "name": "tile",
            "value": {
              "$coalesce": [
                {
                  "$ref": "request.providerOptions.apimart-midjourney.tile"
                },
                false
              ]
            }
          },
          {
            "name": "draft",
            "value": {
              "$coalesce": [
                {
                  "$ref": "request.providerOptions.apimart-midjourney.draft"
                },
                false
              ]
            }
          },
          {
            "name": "hd",
            "value": {
              "$coalesce": [
                {
                  "$ref": "request.providerOptions.apimart-midjourney.hd"
                },
                false
              ]
            }
          }
        ],
        "validations": [
          {
            "assert": {
              "$eq": [
                {
                  "$ref": "bindings.model"
                },
                "midjourney"
              ]
            },
            "message": "APIMart Midjourney 仅支持 midjourney 模型"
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
            "message": "请填写 Midjourney 提示词"
          },
          {
            "assert": {
              "$lte": [
                {
                  "$len": {
                    "$ref": "request.images"
                  }
                },
                4
              ]
            },
            "message": "APIMart Midjourney 最多支持 4 张参考图"
          },
          {
            "assert": {
              "$in": [
                {
                  "$ref": "bindings.requestedSize"
                },
                [
                  "auto",
                  "1:1",
                  "16:9",
                  "9:16",
                  "4:3",
                  "3:4",
                  "3:2",
                  "2:3",
                  "2:1",
                  "1:2",
                  "21:9",
                  "9:21"
                ]
              ]
            },
            "message": "APIMart Midjourney 不支持所选画幅比例"
          },
          {
            "assert": {
              "$in": [
                {
                  "$ref": "bindings.version"
                },
                [
                  "8.2",
                  "8.1",
                  "7",
                  "6.1",
                  "5.2",
                  "5.1",
                  "8",
                  "7",
                  "6"
                ]
              ]
            },
            "message": "APIMart Midjourney 不支持所选版本"
          },
          {
            "assert": {
              "$or": [
                {
                  "$not": {
                    "$in": [
                      {
                        "$ref": "bindings.version"
                      },
                      [
                        "8",
                        "6"
                      ]
                    ]
                  }
                },
                {
                  "$ref": "bindings.niji"
                }
              ]
            },
            "message": "version=8 或 6 需要同时启用 Niji 模式；标准版请使用 8.2、8.1、7、6.1、5.2 或 5.1"
          },
          {
            "assert": {
              "$in": [
                {
                  "$ref": "bindings.speed"
                },
                [
                  "relax",
                  "fast",
                  "turbo"
                ]
              ]
            },
            "message": "Midjourney speed 仅支持 relax、fast 或 turbo"
          },
          {
            "assert": {
              "$or": [
                {
                  "$not": {
                    "$and": [
                      {
                        "$ref": "bindings.niji"
                      },
                      {
                        "$eq": [
                          {
                            "$ref": "bindings.version"
                          },
                          "8"
                        ]
                      }
                    ]
                  }
                },
                {
                  "$lte": [
                    {
                      "$toFloat": {
                        "$coalesce": [
                          {
                            "$trim": {
                              "$ref": "request.providerOptions.apimart-midjourney.iw"
                            }
                          },
                          "1"
                        ]
                      }
                    },
                    2
                  ]
                }
              ]
            },
            "message": "Niji 模型的图片权重 iw 最大为 2"
          },
          {
            "assert": {
              "$lte": [
                {
                  "$toFloat": {
                    "$coalesce": [
                      {
                        "$trim": {
                          "$ref": "request.providerOptions.apimart-midjourney.iw"
                        }
                      },
                      "1"
                    ]
                  }
                },
                3
              ]
            },
            "message": "Midjourney 的图片权重 iw 最大为 3"
          },
          {
            "assert": {
              "$or": [
                {
                  "$not": {
                    "$ref": "bindings.draft"
                  }
                },
                {
                  "$in": [
                    {
                      "$ref": "bindings.version"
                    },
                    [
                      "7",
                      "8.1",
                      "8.2"
                    ]
                  ]
                },
                {
                  "$and": [
                    {
                      "$ref": "bindings.niji"
                    },
                    {
                      "$eq": [
                        {
                          "$ref": "bindings.version"
                        },
                        "8"
                      ]
                    }
                  ]
                }
              ]
            },
            "message": "当前 Midjourney 版本不支持 draft"
          },
          {
            "assert": {
              "$or": [
                {
                  "$not": {
                    "$ref": "bindings.hd"
                  }
                },
                {
                  "$in": [
                    {
                      "$ref": "bindings.version"
                    },
                    [
                      "8.1",
                      "8.2"
                    ]
                  ]
                },
                {
                  "$and": [
                    {
                      "$ref": "bindings.niji"
                    },
                    {
                      "$eq": [
                        {
                          "$ref": "bindings.version"
                        },
                        "8"
                      ]
                    }
                  ]
                }
              ]
            },
            "message": "当前 Midjourney 版本不支持 hd"
          },
          {
            "assert": {
              "$and": [
                {
                  "$not": {
                    "$and": [
                      {
                        "$ref": "bindings.draft"
                      },
                      {
                        "$ref": "bindings.hd"
                      }
                    ]
                  }
                },
                {
                  "$or": [
                    {
                      "$not": {
                        "$and": [
                          {
                            "$ref": "bindings.niji"
                          },
                          {
                            "$eq": [
                              {
                                "$ref": "bindings.version"
                              },
                              "8"
                            ]
                          }
                        ]
                      }
                    },
                    {
                      "$and": [
                        {
                          "$eq": [
                            {
                              "$trim": {
                                "$ref": "request.providerOptions.apimart-midjourney.cref"
                              }
                            },
                            ""
                          ]
                        },
                        {
                          "$eq": [
                            {
                              "$trim": {
                                "$ref": "request.providerOptions.apimart-midjourney.dref"
                              }
                            },
                            ""
                          ]
                        },
                        {
                          "$eq": [
                            {
                              "$trim": {
                                "$ref": "request.providerOptions.apimart-midjourney.stop"
                              }
                            },
                            ""
                          ]
                        }
                      ]
                    }
                  ]
                }
              ]
            },
            "message": "draft 与 hd 不能同时启用；Niji 8 不支持 cref、dref 或 stop"
          },
          {
            "assert": {
              "$or": [
                {
                  "$eq": [
                    {
                      "$trim": {
                        "$ref": "request.providerOptions.apimart-midjourney.repeat"
                      }
                    },
                    ""
                  ]
                },
                {
                  "$eq": [
                    {
                      "$toInt": {
                        "$ref": "request.providerOptions.apimart-midjourney.repeat"
                      }
                    },
                    1
                  ]
                }
              ]
            },
            "message": "首期仅支持 Midjourney repeat=1；多任务请分别提交并按次计费"
          }
        ],
        "create": {
          "method": "POST",
          "path": "/v1/midjourney/generations",
          "contentType": "application/json",
          "body": {
            "$merge": [
              {
                "prompt": {
                  "$ref": "request.prompt"
                },
                "size": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$eq": [
                          {
                            "$lower": {
                              "$trim": {
                                "$ref": "request.aspectRatio"
                              }
                            }
                          },
                          "auto"
                        ]
                      },
                      "then": null,
                      "else": {
                        "$coalesce": [
                          {
                            "$trim": {
                              "$ref": "request.aspectRatio"
                            }
                          },
                          "1:1"
                        ]
                      }
                    }
                  }
                },
                "image_urls": {
                  "$omitEmpty": {
                    "$ref": "bindings.imageUrls"
                  }
                },
                "quality": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$and": [
                          {
                            "$ref": "bindings.niji"
                          },
                          {
                            "$eq": [
                              {
                                "$ref": "bindings.version"
                              },
                              "8"
                            ]
                          }
                        ]
                      },
                      "then": null,
                      "else": {
                        "$ref": "request.quality"
                      }
                    }
                  }
                },
                "version": {
                  "$ref": "bindings.version"
                },
                "speed": {
                  "$ref": "bindings.speed"
                },
                "raw": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$ref": "bindings.raw"
                      },
                      "then": true,
                      "else": null
                    }
                  }
                },
                "niji": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$ref": "bindings.niji"
                      },
                      "then": true,
                      "else": null
                    }
                  }
                },
                "stylize": {
                  "$omitEmpty": {
                    "$coalesce": [
                      {
                        "$ref": "request.providerOptions.apimart-midjourney.stylize"
                      },
                      100
                    ]
                  }
                },
                "chaos": {
                  "$omitEmpty": {
                    "$coalesce": [
                      {
                        "$ref": "request.providerOptions.apimart-midjourney.chaos"
                      },
                      0
                    ]
                  }
                },
                "weird": {
                  "$omitEmpty": {
                    "$coalesce": [
                      {
                        "$ref": "request.providerOptions.apimart-midjourney.weird"
                      },
                      0
                    ]
                  }
                },
                "tile": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$ref": "bindings.tile"
                      },
                      "then": true,
                      "else": null
                    }
                  }
                },
                "seed": {
                  "$omitEmpty": {
                    "$ref": "request.providerOptions.apimart-midjourney.seed"
                  }
                },
                "negative_prompt": {
                  "$omitEmpty": {
                    "$ref": "request.providerOptions.apimart-midjourney.negative_prompt"
                  }
                },
                "iw": {
                  "$omitEmpty": {
                    "$ref": "request.providerOptions.apimart-midjourney.iw"
                  }
                },
                "cw": {
                  "$omitEmpty": {
                    "$ref": "request.providerOptions.apimart-midjourney.cw"
                  }
                },
                "sw": {
                  "$omitEmpty": {
                    "$ref": "request.providerOptions.apimart-midjourney.sw"
                  }
                },
                "cref": {
                  "$omitEmpty": {
                    "$ref": "request.providerOptions.apimart-midjourney.cref"
                  }
                },
                "sref": {
                  "$omitEmpty": {
                    "$ref": "request.providerOptions.apimart-midjourney.sref"
                  }
                },
                "personalize": {
                  "$omitEmpty": {
                    "$ref": "request.providerOptions.apimart-midjourney.personalize"
                  }
                },
                "dref": {
                  "$omitEmpty": {
                    "$ref": "request.providerOptions.apimart-midjourney.dref"
                  }
                },
                "dw": {
                  "$omitEmpty": {
                    "$ref": "request.providerOptions.apimart-midjourney.dw"
                  }
                },
                "draft": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$ref": "bindings.draft"
                      },
                      "then": true,
                      "else": null
                    }
                  }
                },
                "hd": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$ref": "bindings.hd"
                      },
                      "then": true,
                      "else": null
                    }
                  }
                },
                "stop": {
                  "$omitEmpty": {
                    "$ref": "request.providerOptions.apimart-midjourney.stop"
                  }
                },
                "extra": {
                  "$omitEmpty": {
                    "$ref": "request.providerOptions.apimart-midjourney.extra"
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
              },
              {
                "$ref": "response.task_id"
              },
              {
                "$ref": "response.id"
              }
            ]
          },
          "status": {
            "$coalesce": [
              {
                "$ref": "response.data.status"
              },
              {
                "$ref": "response.data.0.status"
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
              },
              {
                "$ref": "response.msg"
              }
            ]
          },
          "images": {
            "$concatArrays": [
              {
                "$flatMap": {
                  "from": {
                    "$ref": "response.data.result.images"
                  },
                  "as": "group",
                  "in": {
                    "$map": {
                      "from": {
                        "$ref": "group.url"
                      },
                      "as": "url",
                      "in": {
                        "url": {
                          "$ref": "url"
                        }
                      }
                    }
                  }
                }
              },
              {
                "$flatMap": {
                  "from": {
                    "$ref": "response.data.0.result.images"
                  },
                  "as": "group",
                  "in": {
                    "$map": {
                      "from": {
                        "$ref": "group.url"
                      },
                      "as": "url",
                      "in": {
                        "url": {
                          "$ref": "url"
                        }
                      }
                    }
                  }
                }
              }
            ]
          },
          "errorPaths": [
            "error.code",
            "data.error.code",
            "data.error.reason"
          ],
          "messagePaths": [
            "error.message",
            "data.error.message",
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
