# APIMart Image 接口

## 协议身份

- Provider ID：`apimart-image`
- 能力：`image`
- 默认 Base URL：`https://api.apimart.ai`
- 鉴权：`Authorization: Bearer <API Key>`
- 创建：`POST /v1/images/generations`
- 查询：`GET /v1/tasks/{taskId}?language=zh`

## 模型与参数

| 模型 | 参考图 | 数量 | 画幅 | 分辨率 | 备注 |
| --- | --- | --- | --- | --- | --- |
| `gemini-nano-banana-2.1-ext` | 14 | 1 | 14 比例 + auto | 1K/2K/4K | 1:4、4:1、1:8、8:1 仅 1K；支持 `official_fallback` |
| `gemini-nano-banana-3` | 14 | 1-4 | 14 比例 + auto | 1K/2K/4K/8K | 8K 仅 1 张；支持蒙版、SVG、搜索、透明背景、图层拆分 |
| `gemini-nano-banana-3-ext` | 14 | 1 | 14 比例 + auto | 1K/2K/4K/8K | 支持 upscale、svg_layering、透明背景、图层拆分 |
| `grok-imagine-image-2.0` | 3 | 1-10 | Grok 14 比例 + auto | 1K/2K | `quality` 仅文生图可选 low/medium；请求字段用 `aspect_ratio` |
| `grok-imagine-image-quality` | 3 | 1-10 | Grok 14 比例 + auto | 1K/2K | 不发送 `quality` |
| `kling-v4-image` | 10 | 1-9 | 9 比例 + auto | 2K/4K/8K | 支持 2-4 张系列组图；不支持像素尺寸 |
| `seedream-5-0-flash` | 10 | 1 | 11 比例 + auto | 1K/1.5K/2K | 支持 PNG/JPEG、透明背景、图层拆分 |
| `seedream-5-0-lite` | 15 | 1-15 | 11 比例 + auto | 2K/3K/4K | 参考图数量 + 生成张数 ≤ 15 |
| `seedream-5-5` | 10 | 1 | 11 比例 + auto | 1K/1.5K/2K/4K | 4K 使用精确像素并省略 `resolution`；图层拆分最多 2K；支持透明背景与文字识别 |

## 统一字段映射

| 平台字段 | 上游字段 | 说明 |
| --- | --- | --- |
| `model` | `model` | APIMart 模型 ID |
| `prompt` | `prompt` | 提示词；Grok 最长 8000 字符 |
| `images` | `image_urls` | 按 order 排序；蒙版图片映射到 `mask_url` |
| `imageCount` | `n` | 生成数量 |
| `aspectRatio` | `size` / `aspect_ratio` | Grok 使用 `aspect_ratio`，其余模型使用 `size` |
| `resolution` | `resolution` / `size` | Grok 输出小写，其余保留大写档位；Seedream 5.5 选择 4K 时改为精确像素 `size` 并省略 `resolution` |
| `quality` | `quality` | 仅 Grok 2.0 文生图支持 |
| `providerOptions` | 扩展字段 | `background`、`output_format`、`thinking_level`、`media_resolution`、`layer_decomposition`、`generation_type`、`extra_body` 等 |

Seedream 5.5 的 4K 精确像素映射为：`1:1 → 2880x2880`、`4:3 → 3264x2448`、`3:4 → 2448x3264`、`16:9 → 3840x2160`、`9:16 → 2160x3840`、`3:2 → 3504x2336`、`2:3 → 2336x3504`、`2:1 → 3840x1920`、`1:2 → 1920x3840`、`21:9 → 3808x1632`。所有尺寸均在官方 8,294,400 像素上限内；图层拆分仅支持 `1K`、`1.5K`、`2K` 或 `auto`。

`gemini-nano-banana-3` 的参考图按 `media_resolution` 计费：`low` / `medium` / `high` / `ultra_high` 分别按每张 70 / 280 / 1120 / 2240 输入 Token 计算。SVG 任务固定返回矢量文件与 PNG 预览两张结果，并作为一个两图任务预留和结算；upscale 只按输出图计费，不额外计参考图输入费。

Gemini Nano Banana 3 的 SVG、upscale 与图层拆分模式每次只允许 1 张输出；联网搜索按实际查询次数另行计费，待接入实扣用量后再开放，当前提交 `google_search` 或 `google_image_search` 会被明确拒绝。

## 响应与错误

创建任务兼容 `data.id`、`data.task_id`、`data[0].task_id`；轮询状态读取 `data.status`。完成后的图片从 `data.result.images[].url[]` 展平为统一图片列表，临时 URL 会由宿主立即下载并持久化。错误读取 `error.code`、`data.error.code` 与 `data.error.reason`，失败消息保留上游原因。

<!-- YINGCE_MANIFEST_CONTRACT_START -->
## Manifest 完整接口定义

以下 JSON 与插件包内实际 `manifest.json` 逐字段一致，覆盖插件身份、权限、配置、鉴权、参数、校验、创建、Agent、查询、取消、结果下载、响应和 Agent 响应映射。`documentation` 字段的值就是当前完整文档；为避免文档在自身内部无限递归，JSON 中仅用等义占位文本表示正文。

```json
{
  "apiVersion": "yingce.plugin/v2",
  "id": "apimart-image",
  "name": "APIMart Image",
  "version": "1.0.2",
  "author": "APIMart / 影策",
  "description": "APIMart 异步图片生成协议，覆盖 Gemini Nano Banana、Grok Imagine、Kling V4 Image 与 Seedream 5.0/5.5 的参数映射。",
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
        "id": "apimart-image",
        "label": "APIMart Image",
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
            "label": "画幅 / 尺寸",
            "type": "string",
            "default": "auto",
            "pricing": true,
            "binding": "aspectRatio",
            "encoding": "ratio"
          },
          {
            "name": "imageResolution",
            "label": "分辨率",
            "type": "string",
            "values": [
              "1K",
              "1.5K",
              "2K",
              "3K",
              "4K",
              "8K"
            ],
            "default": "1K",
            "pricing": true,
            "binding": "resolution"
          },
          {
            "name": "quality",
            "label": "图片质量",
            "type": "string",
            "values": [
              "low",
              "medium"
            ],
            "default": "medium",
            "pricing": true,
            "binding": "quality",
            "enabled": false,
            "models": [
              "grok-imagine-image-2.0"
            ]
          },
          {
            "name": "count",
            "label": "生成数量",
            "type": "integer",
            "min": 1,
            "max": 15,
            "step": 1,
            "default": 1,
            "pricing": true,
            "binding": "imageCount"
          },
          {
            "name": "background",
            "label": "背景模式",
            "type": "string",
            "values": [
              "auto",
              "opaque",
              "transparent"
            ],
            "default": "auto",
            "binding": "providerOptions.apimart-image.background",
            "models": [
              "gemini-nano-banana-3",
              "gemini-nano-banana-3-ext",
              "nano-banana-3-ext",
              "seedream-5-0-flash",
              "seedream-5-5"
            ]
          },
          {
            "name": "outputFormat",
            "label": "输出格式",
            "type": "string",
            "values": [
              "auto",
              "png",
              "jpeg",
              "svg"
            ],
            "default": "auto",
            "pricing": true,
            "binding": "providerOptions.apimart-image.output_format",
            "models": [
              "gemini-nano-banana-3",
              "gemini-nano-banana-3-ext",
              "nano-banana-3-ext",
              "seedream-5-0-flash",
              "seedream-5-0-lite",
              "seedream-5-5"
            ]
          },
          {
            "name": "nsfwCheck",
            "label": "内容安全检查",
            "type": "boolean",
            "default": false,
            "binding": "providerOptions.apimart-image.nsfw_check"
          },
          {
            "name": "officialFallback",
            "label": "Ext 失败回退官方版",
            "type": "boolean",
            "default": false,
            "binding": "providerOptions.apimart-image.official_fallback",
            "models": [
              "gemini-nano-banana-2.1-ext"
            ]
          },
          {
            "name": "thinkingLevel",
            "label": "思考档位",
            "type": "string",
            "values": [
              "minimal",
              "medium",
              "high"
            ],
            "default": "medium",
            "binding": "providerOptions.apimart-image.thinking_level",
            "models": [
              "gemini-nano-banana-3",
              "gemini-nano-banana-3-ext",
              "nano-banana-3-ext"
            ]
          },
          {
            "name": "mediaResolution",
            "label": "参考图细节",
            "type": "string",
            "values": [
              "low",
              "medium",
              "high",
              "ultra_high"
            ],
            "default": "high",
            "pricing": true,
            "binding": "providerOptions.apimart-image.media_resolution",
            "models": [
              "gemini-nano-banana-3",
              "gemini-nano-banana-3-ext",
              "nano-banana-3-ext"
            ]
          },
          {
            "name": "generationType",
            "label": "生成模式",
            "type": "string",
            "values": [
              "generate",
              "upscale",
              "svg_layering"
            ],
            "default": "generate",
            "pricing": true,
            "binding": "providerOptions.apimart-image.generation_type",
            "models": [
              "gemini-nano-banana-3",
              "gemini-nano-banana-3-ext",
              "nano-banana-3-ext"
            ]
          },
          {
            "name": "googleSearch",
            "label": "启用 Google 搜索",
            "type": "boolean",
            "default": false,
            "binding": "providerOptions.apimart-image.google_search",
            "models": [
              "gemini-nano-banana-3"
            ]
          },
          {
            "name": "googleImageSearch",
            "label": "启用图片搜索",
            "type": "boolean",
            "default": false,
            "binding": "providerOptions.apimart-image.google_image_search",
            "models": [
              "gemini-nano-banana-3"
            ]
          },
          {
            "name": "systemInstruction",
            "label": "系统指令",
            "type": "string",
            "maxLength": 20000,
            "binding": "providerOptions.apimart-image.system_instruction",
            "models": [
              "gemini-nano-banana-3",
              "gemini-nano-banana-3-ext",
              "nano-banana-3-ext"
            ]
          },
          {
            "name": "layerDecomposition",
            "label": "图层拆分",
            "type": "boolean",
            "default": false,
            "pricing": true,
            "binding": "providerOptions.apimart-image.layer_decomposition",
            "models": [
              "gemini-nano-banana-3",
              "seedream-5-0-flash",
              "seedream-5-5"
            ]
          },
          {
            "name": "layerSize",
            "label": "拆层输出档位",
            "type": "string",
            "values": [
              "auto",
              "1K",
              "1.5K",
              "2K"
            ],
            "default": "auto",
            "pricing": true,
            "binding": "providerOptions.apimart-image.layer_size",
            "models": [
              "seedream-5-0-flash",
              "seedream-5-5"
            ]
          },
          {
            "name": "maxImages",
            "label": "最多输出图层数（含底图）",
            "type": "integer",
            "min": 2,
            "max": 100,
            "step": 1,
            "default": 30,
            "binding": "providerOptions.apimart-image.max_images",
            "models": [
              "seedream-5-5"
            ]
          },
          {
            "name": "textRecognition",
            "label": "拆层时识别文字",
            "type": "boolean",
            "default": false,
            "binding": "providerOptions.apimart-image.text_recognition",
            "models": [
              "seedream-5-5"
            ]
          },
          {
            "name": "series",
            "label": "Kling 系列组图",
            "type": "boolean",
            "default": false,
            "binding": "providerOptions.apimart-image.series",
            "models": [
              "kling-v4-image"
            ]
          },
          {
            "name": "seriesMaxImages",
            "label": "系列张数",
            "type": "integer",
            "min": 2,
            "max": 4,
            "step": 1,
            "default": 4,
            "binding": "providerOptions.apimart-image.series_max_images",
            "models": [
              "kling-v4-image"
            ]
          },
          {
            "name": "watermark",
            "label": "添加水印",
            "type": "boolean",
            "default": false,
            "binding": "providerOptions.apimart-image.watermark",
            "models": [
              "seedream-5-0-flash",
              "seedream-5-0-lite",
              "seedream-5-5"
            ]
          }
        ],
        "parameters": [
          {
            "name": "model",
            "type": "string",
            "required": true,
            "mapping": "model",
            "description": "APIMart 图片模型 ID。"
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
            "mapping": "image_urls",
            "description": "参考图；Gemini 最多 14 张，Grok 最多 3 张，Kling/Seedream 5.5 最多 10 张，Seedream Lite 最多 15 张。"
          },
          {
            "name": "imageCount",
            "type": "integer",
            "required": false,
            "mapping": "n",
            "description": "生成张数，按模型限制为 1-15。"
          },
          {
            "name": "aspectRatio",
            "type": "string",
            "required": false,
            "mapping": "size / aspect_ratio",
            "description": "画幅比例；Grok 使用 aspect_ratio，其余模型使用 size。"
          },
          {
            "name": "resolution",
            "type": "string",
            "required": false,
            "mapping": "resolution",
            "description": "分辨率档位。"
          },
          {
            "name": "quality",
            "type": "string",
            "required": false,
            "mapping": "quality",
            "description": "仅 grok-imagine-image-2.0 文生图支持 low / medium。"
          },
          {
            "name": "providerOptions",
            "type": "object",
            "required": false,
            "mapping": "provider-specific fields",
            "description": "APIMart 扩展参数；支持背景、输出格式、图层拆分、Kling 系列、搜索与 extra_body。"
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
            "name": "isBanana21",
            "value": {
              "$eq": [
                {
                  "$ref": "bindings.model"
                },
                "gemini-nano-banana-2.1-ext"
              ]
            }
          },
          {
            "name": "isBanana3Standard",
            "value": {
              "$eq": [
                {
                  "$ref": "bindings.model"
                },
                "gemini-nano-banana-3"
              ]
            }
          },
          {
            "name": "isBanana3Ext",
            "value": {
              "$in": [
                {
                  "$ref": "bindings.model"
                },
                [
                  "gemini-nano-banana-3-ext",
                  "nano-banana-3-ext"
                ]
              ]
            }
          },
          {
            "name": "isBanana3Family",
            "value": {
              "$or": [
                {
                  "$ref": "bindings.isBanana3Standard"
                },
                {
                  "$ref": "bindings.isBanana3Ext"
                }
              ]
            }
          },
          {
            "name": "isBanana3",
            "value": {
              "$ref": "bindings.isBanana3Family"
            }
          },
          {
            "name": "isGrok20",
            "value": {
              "$eq": [
                {
                  "$ref": "bindings.model"
                },
                "grok-imagine-image-2.0"
              ]
            }
          },
          {
            "name": "isGrokQuality",
            "value": {
              "$eq": [
                {
                  "$ref": "bindings.model"
                },
                "grok-imagine-image-quality"
              ]
            }
          },
          {
            "name": "isGrok",
            "value": {
              "$or": [
                {
                  "$ref": "bindings.isGrok20"
                },
                {
                  "$ref": "bindings.isGrokQuality"
                }
              ]
            }
          },
          {
            "name": "isKling",
            "value": {
              "$eq": [
                {
                  "$ref": "bindings.model"
                },
                "kling-v4-image"
              ]
            }
          },
          {
            "name": "isSeedreamFlash",
            "value": {
              "$eq": [
                {
                  "$ref": "bindings.model"
                },
                "seedream-5-0-flash"
              ]
            }
          },
          {
            "name": "isSeedreamLite",
            "value": {
              "$eq": [
                {
                  "$ref": "bindings.model"
                },
                "seedream-5-0-lite"
              ]
            }
          },
          {
            "name": "isSeedream55",
            "value": {
              "$eq": [
                {
                  "$ref": "bindings.model"
                },
                "seedream-5-5"
              ]
            }
          },
          {
            "name": "isSeedream",
            "value": {
              "$or": [
                {
                  "$ref": "bindings.isSeedreamFlash"
                },
                {
                  "$ref": "bindings.isSeedreamLite"
                },
                {
                  "$ref": "bindings.isSeedream55"
                }
              ]
            }
          },
          {
            "name": "nonMaskImages",
            "value": {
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
          {
            "name": "maskImages",
            "value": {
              "$filter": {
                "from": {
                  "$ref": "request.images"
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
          {
            "name": "imageUrls",
            "value": {
              "$map": {
                "from": {
                  "$sortByOrder": {
                    "$ref": "bindings.nonMaskImages"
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
            "name": "maskUrl",
            "value": {
              "$first": {
                "$map": {
                  "from": {
                    "$ref": "bindings.maskImages"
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
            "name": "hasImages",
            "value": {
              "$gt": [
                {
                  "$len": {
                    "$ref": "request.images"
                  }
                },
                0
              ]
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
                "auto"
              ]
            }
          },
          {
            "name": "requestedResolution",
            "value": {
              "$coalesce": [
                {
                  "$upper": {
                    "$trim": {
                      "$ref": "request.resolution"
                    }
                  }
                },
                "1K"
              ]
            }
          },
          {
            "name": "seedream55Size",
            "value": {
              "$switch": {
                "cases": [
                  {
                    "when": {
                      "$eq": [
                        {
                          "$ref": "bindings.requestedSize"
                        },
                        "1:1"
                      ]
                    },
                    "then": "2880x2880"
                  },
                  {
                    "when": {
                      "$eq": [
                        {
                          "$ref": "bindings.requestedSize"
                        },
                        "4:3"
                      ]
                    },
                    "then": "3264x2448"
                  },
                  {
                    "when": {
                      "$eq": [
                        {
                          "$ref": "bindings.requestedSize"
                        },
                        "3:4"
                      ]
                    },
                    "then": "2448x3264"
                  },
                  {
                    "when": {
                      "$eq": [
                        {
                          "$ref": "bindings.requestedSize"
                        },
                        "16:9"
                      ]
                    },
                    "then": "3840x2160"
                  },
                  {
                    "when": {
                      "$eq": [
                        {
                          "$ref": "bindings.requestedSize"
                        },
                        "9:16"
                      ]
                    },
                    "then": "2160x3840"
                  },
                  {
                    "when": {
                      "$eq": [
                        {
                          "$ref": "bindings.requestedSize"
                        },
                        "3:2"
                      ]
                    },
                    "then": "3504x2336"
                  },
                  {
                    "when": {
                      "$eq": [
                        {
                          "$ref": "bindings.requestedSize"
                        },
                        "2:3"
                      ]
                    },
                    "then": "2336x3504"
                  },
                  {
                    "when": {
                      "$eq": [
                        {
                          "$ref": "bindings.requestedSize"
                        },
                        "2:1"
                      ]
                    },
                    "then": "3840x1920"
                  },
                  {
                    "when": {
                      "$eq": [
                        {
                          "$ref": "bindings.requestedSize"
                        },
                        "1:2"
                      ]
                    },
                    "then": "1920x3840"
                  },
                  {
                    "when": {
                      "$eq": [
                        {
                          "$ref": "bindings.requestedSize"
                        },
                        "21:9"
                      ]
                    },
                    "then": "3808x1632"
                  }
                ],
                "default": "2880x2880"
              }
            }
          },
          {
            "name": "requestedCount",
            "value": {
              "$if": {
                "condition": {
                  "$gt": [
                    {
                      "$ref": "request.imageCount"
                    },
                    0
                  ]
                },
                "then": {
                  "$ref": "request.imageCount"
                },
                "else": 1
              }
            }
          },
          {
            "name": "outputFormat",
            "value": {
              "$coalesce": [
                {
                  "$lower": {
                    "$trim": {
                      "$ref": "request.providerOptions.apimart-image.output_format"
                    }
                  }
                },
                "auto"
              ]
            }
          },
          {
            "name": "background",
            "value": {
              "$coalesce": [
                {
                  "$lower": {
                    "$trim": {
                      "$ref": "request.providerOptions.apimart-image.background"
                    }
                  }
                },
                "auto"
              ]
            }
          },
          {
            "name": "generationType",
            "value": {
              "$coalesce": [
                {
                  "$lower": {
                    "$trim": {
                      "$ref": "request.providerOptions.apimart-image.generation_type"
                    }
                  }
                },
                "generate"
              ]
            }
          },
          {
            "name": "series",
            "value": {
              "$coalesce": [
                {
                  "$ref": "request.providerOptions.apimart-image.series"
                },
                false
              ]
            }
          },
          {
            "name": "layerDecomposition",
            "value": {
              "$coalesce": [
                {
                  "$ref": "request.providerOptions.apimart-image.layer_decomposition"
                },
                false
              ]
            }
          },
          {
            "name": "maxImages",
            "value": {
              "$switch": {
                "cases": [
                  {
                    "when": {
                      "$ref": "bindings.isBanana21"
                    },
                    "then": 14
                  },
                  {
                    "when": {
                      "$ref": "bindings.isBanana3Family"
                    },
                    "then": 14
                  },
                  {
                    "when": {
                      "$ref": "bindings.isGrok"
                    },
                    "then": 3
                  },
                  {
                    "when": {
                      "$ref": "bindings.isKling"
                    },
                    "then": 10
                  },
                  {
                    "when": {
                      "$ref": "bindings.isSeedreamFlash"
                    },
                    "then": 10
                  },
                  {
                    "when": {
                      "$ref": "bindings.isSeedreamLite"
                    },
                    "then": 15
                  },
                  {
                    "when": {
                      "$ref": "bindings.isSeedream55"
                    },
                    "then": 10
                  }
                ],
                "default": 0
              }
            }
          },
          {
            "name": "allowedSizes",
            "value": {
              "$switch": {
                "cases": [
                  {
                    "when": {
                      "$ref": "bindings.isBanana21"
                    },
                    "then": [
                      "auto",
                      "1:4",
                      "4:1",
                      "1:8",
                      "8:1",
                      "1:1",
                      "2:3",
                      "3:2",
                      "3:4",
                      "4:3",
                      "4:5",
                      "5:4",
                      "9:16",
                      "16:9",
                      "21:9"
                    ]
                  },
                  {
                    "when": {
                      "$ref": "bindings.isBanana3Family"
                    },
                    "then": [
                      "auto",
                      "1:4",
                      "4:1",
                      "1:8",
                      "8:1",
                      "1:1",
                      "2:3",
                      "3:2",
                      "3:4",
                      "4:3",
                      "4:5",
                      "5:4",
                      "9:16",
                      "16:9",
                      "21:9"
                    ]
                  },
                  {
                    "when": {
                      "$ref": "bindings.isGrok"
                    },
                    "then": [
                      "auto",
                      "1:1",
                      "3:4",
                      "4:3",
                      "9:16",
                      "16:9",
                      "2:3",
                      "3:2",
                      "9:19.5",
                      "19.5:9",
                      "9:20",
                      "20:9",
                      "1:2",
                      "2:1"
                    ]
                  },
                  {
                    "when": {
                      "$ref": "bindings.isKling"
                    },
                    "then": [
                      "auto",
                      "16:9",
                      "9:16",
                      "1:1",
                      "4:3",
                      "3:4",
                      "3:2",
                      "2:3",
                      "21:9"
                    ]
                  },
                  {
                    "when": {
                      "$ref": "bindings.isSeedream"
                    },
                    "then": [
                      "auto",
                      "1:1",
                      "4:3",
                      "3:4",
                      "16:9",
                      "9:16",
                      "3:2",
                      "2:3",
                      "2:1",
                      "1:2",
                      "21:9"
                    ]
                  }
                ],
                "default": []
              }
            }
          },
          {
            "name": "allowedResolutions",
            "value": {
              "$switch": {
                "cases": [
                  {
                    "when": {
                      "$ref": "bindings.isBanana21"
                    },
                    "then": [
                      "1K",
                      "2K",
                      "4K"
                    ]
                  },
                  {
                    "when": {
                      "$ref": "bindings.isBanana3Family"
                    },
                    "then": [
                      "1K",
                      "2K",
                      "4K",
                      "8K"
                    ]
                  },
                  {
                    "when": {
                      "$ref": "bindings.isGrok"
                    },
                    "then": [
                      "1K",
                      "2K"
                    ]
                  },
                  {
                    "when": {
                      "$ref": "bindings.isKling"
                    },
                    "then": [
                      "2K",
                      "4K",
                      "8K"
                    ]
                  },
                  {
                    "when": {
                      "$ref": "bindings.isSeedreamFlash"
                    },
                    "then": [
                      "1K",
                      "1.5K",
                      "2K"
                    ]
                  },
                  {
                    "when": {
                      "$ref": "bindings.isSeedreamLite"
                    },
                    "then": [
                      "2K",
                      "3K",
                      "4K"
                    ]
                  },
                  {
                    "when": {
                      "$ref": "bindings.isSeedream55"
                    },
                    "then": [
                      "1K",
                      "1.5K",
                      "2K",
                      "4K"
                    ]
                  }
                ],
                "default": []
              }
            }
          }
        ],
        "validations": [
          {
            "assert": {
              "$in": [
                {
                  "$ref": "bindings.model"
                },
                [
                  "gemini-nano-banana-2.1-ext",
                  "gemini-nano-banana-3",
                  "gemini-nano-banana-3-ext",
                  "nano-banana-3-ext",
                  "grok-imagine-image-2.0",
                  "grok-imagine-image-quality",
                  "kling-v4-image",
                  "seedream-5-0-flash",
                  "seedream-5-0-lite",
                  "seedream-5-5"
                ]
              ]
            },
            "message": "APIMart Image 不支持当前模型"
          },
          {
            "assert": {
              "$or": [
                {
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
                {
                  "$and": [
                    {
                      "$or": [
                        {
                          "$ref": "bindings.isSeedreamFlash"
                        },
                        {
                          "$ref": "bindings.isSeedream55"
                        }
                      ]
                    },
                    {
                      "$ref": "bindings.layerDecomposition"
                    }
                  ]
                },
                {
                  "$and": [
                    {
                      "$ref": "bindings.isBanana3Family"
                    },
                    {
                      "$eq": [
                        {
                          "$ref": "bindings.outputFormat"
                        },
                        "svg"
                      ]
                    },
                    {
                      "$ref": "bindings.hasImages"
                    }
                  ]
                },
                {
                  "$and": [
                    {
                      "$ref": "bindings.isBanana3Family"
                    },
                    {
                      "$eq": [
                        {
                          "$ref": "bindings.generationType"
                        },
                        "upscale"
                      ]
                    }
                  ]
                },
                {
                  "$and": [
                    {
                      "$ref": "bindings.isBanana3Ext"
                    },
                    {
                      "$eq": [
                        {
                          "$ref": "bindings.generationType"
                        },
                        "svg_layering"
                      ]
                    },
                    {
                      "$ref": "bindings.hasImages"
                    }
                  ]
                }
              ]
            },
            "message": "请填写图片提示词"
          },
          {
            "assert": {
              "$or": [
                {
                  "$and": [
                    {
                      "$not": {
                        "$ref": "bindings.isGrok"
                      }
                    },
                    {
                      "$lte": [
                        {
                          "$len": {
                            "$ref": "request.prompt"
                          }
                        },
                        32000
                      ]
                    }
                  ]
                },
                {
                  "$and": [
                    {
                      "$ref": "bindings.isGrok"
                    },
                    {
                      "$lte": [
                        {
                          "$len": {
                            "$ref": "request.prompt"
                          }
                        },
                        8000
                      ]
                    }
                  ]
                }
              ]
            },
            "message": "提示词长度超过当前 APIMart 模型上限"
          },
          {
            "assert": {
              "$lte": [
                {
                  "$len": {
                    "$ref": "request.images"
                  }
                },
                {
                  "$ref": "bindings.maxImages"
                }
              ]
            },
            "message": "参考图数量超过当前 APIMart 模型上限"
          },
          {
            "assert": {
              "$or": [
                {
                  "$eq": [
                    {
                      "$len": {
                        "$ref": "bindings.maskImages"
                      }
                    },
                    0
                  ]
                },
                {
                  "$and": [
                    {
                      "$ref": "bindings.isBanana3Family"
                    },
                    {
                      "$eq": [
                        {
                          "$len": {
                            "$ref": "bindings.maskImages"
                          }
                        },
                        1
                      ]
                    },
                    {
                      "$gt": [
                        {
                          "$len": {
                            "$ref": "bindings.nonMaskImages"
                          }
                        },
                        0
                      ]
                    }
                  ]
                }
              ]
            },
            "message": "当前 APIMart 模型不支持蒙版，或缺少蒙版对应的底图"
          },
          {
            "assert": {
              "$or": [
                {
                  "$in": [
                    {
                      "$ref": "bindings.requestedSize"
                    },
                    {
                      "$ref": "bindings.allowedSizes"
                    }
                  ]
                },
                {
                  "$and": [
                    {
                      "$or": [
                        {
                          "$ref": "bindings.isSeedreamFlash"
                        },
                        {
                          "$ref": "bindings.isSeedream55"
                        }
                      ]
                    },
                    {
                      "$ref": "bindings.layerDecomposition"
                    },
                    {
                      "$in": [
                        {
                          "$ref": "bindings.requestedSize"
                        },
                        [
                          "1k",
                          "1.5k",
                          "2k",
                          "auto"
                        ]
                      ]
                    }
                  ]
                }
              ]
            },
            "message": "当前 APIMart 模型不支持所选画幅比例"
          },
          {
            "assert": {
              "$in": [
                {
                  "$ref": "bindings.requestedResolution"
                },
                {
                  "$ref": "bindings.allowedResolutions"
                }
              ]
            },
            "message": "当前 APIMart 模型不支持所选分辨率"
          },
          {
            "assert": {
              "$or": [
                {
                  "$not": {
                    "$ref": "bindings.isSeedream55"
                  }
                },
                {
                  "$not": {
                    "$ref": "bindings.layerDecomposition"
                  }
                },
                {
                  "$ne": [
                    {
                      "$ref": "bindings.requestedResolution"
                    },
                    "4K"
                  ]
                }
              ]
            },
            "message": "Seedream 5.5 图层拆分仅支持 1K、1.5K 或 2K"
          },
          {
            "assert": {
              "$switch": {
                "cases": [
                  {
                    "when": {
                      "$ref": "bindings.isBanana21"
                    },
                    "then": {
                      "$eq": [
                        {
                          "$ref": "bindings.requestedCount"
                        },
                        1
                      ]
                    }
                  },
                  {
                    "when": {
                      "$ref": "bindings.isBanana3Ext"
                    },
                    "then": {
                      "$eq": [
                        {
                          "$ref": "bindings.requestedCount"
                        },
                        1
                      ]
                    }
                  },
                  {
                    "when": {
                      "$ref": "bindings.isBanana3Standard"
                    },
                    "then": {
                      "$and": [
                        {
                          "$gte": [
                            {
                              "$ref": "bindings.requestedCount"
                            },
                            1
                          ]
                        },
                        {
                          "$lte": [
                            {
                              "$ref": "bindings.requestedCount"
                            },
                            4
                          ]
                        }
                      ]
                    }
                  },
                  {
                    "when": {
                      "$ref": "bindings.isGrok"
                    },
                    "then": {
                      "$and": [
                        {
                          "$gte": [
                            {
                              "$ref": "bindings.requestedCount"
                            },
                            1
                          ]
                        },
                        {
                          "$lte": [
                            {
                              "$ref": "bindings.requestedCount"
                            },
                            10
                          ]
                        }
                      ]
                    }
                  },
                  {
                    "when": {
                      "$ref": "bindings.isKling"
                    },
                    "then": {
                      "$if": {
                        "condition": {
                          "$ref": "bindings.series"
                        },
                        "then": {
                          "$lte": [
                            {
                              "$ref": "bindings.requestedCount"
                            },
                            1
                          ]
                        },
                        "else": {
                          "$and": [
                            {
                              "$gte": [
                                {
                                  "$ref": "bindings.requestedCount"
                                },
                                1
                              ]
                            },
                            {
                              "$lte": [
                                {
                                  "$ref": "bindings.requestedCount"
                                },
                                9
                              ]
                            }
                          ]
                        }
                      }
                    }
                  },
                  {
                    "when": {
                      "$ref": "bindings.isSeedreamFlash"
                    },
                    "then": {
                      "$eq": [
                        {
                          "$ref": "bindings.requestedCount"
                        },
                        1
                      ]
                    }
                  },
                  {
                    "when": {
                      "$ref": "bindings.isSeedreamLite"
                    },
                    "then": {
                      "$and": [
                        {
                          "$gte": [
                            {
                              "$ref": "bindings.requestedCount"
                            },
                            1
                          ]
                        },
                        {
                          "$lte": [
                            {
                              "$ref": "bindings.requestedCount"
                            },
                            15
                          ]
                        }
                      ]
                    }
                  },
                  {
                    "when": {
                      "$ref": "bindings.isSeedream55"
                    },
                    "then": {
                      "$eq": [
                        {
                          "$ref": "bindings.requestedCount"
                        },
                        1
                      ]
                    }
                  }
                ],
                "default": false
              }
            },
            "message": "生成数量不符合当前 APIMart 模型的限制"
          },
          {
            "assert": {
              "$if": {
                "condition": {
                  "$ref": "bindings.isGrok20"
                },
                "then": {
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
                      "low",
                      "medium"
                    ]
                  ]
                },
                "else": {
                  "$eq": [
                    {
                      "$trim": {
                        "$ref": "request.quality"
                      }
                    },
                    ""
                  ]
                }
              }
            },
            "message": "quality 仅支持 grok-imagine-image-2.0，值为 low 或 medium；有参考图时会自动省略"
          },
          {
            "assert": {
              "$or": [
                {
                  "$not": {
                    "$ref": "bindings.isBanana21"
                  }
                },
                {
                  "$not": {
                    "$in": [
                      {
                        "$ref": "bindings.requestedSize"
                      },
                      [
                        "1:4",
                        "4:1",
                        "1:8",
                        "8:1"
                      ]
                    ]
                  }
                },
                {
                  "$eq": [
                    {
                      "$ref": "bindings.requestedResolution"
                    },
                    "1K"
                  ]
                }
              ]
            },
            "message": "gemini-nano-banana-2.1-ext 的 1:4、4:1、1:8、8:1 只支持 1K"
          },
          {
            "assert": {
              "$or": [
                {
                  "$not": {
                    "$ref": "bindings.isBanana3Family"
                  }
                },
                {
                  "$ne": [
                    {
                      "$ref": "bindings.requestedResolution"
                    },
                    "8K"
                  ]
                },
                {
                  "$lte": [
                    {
                      "$ref": "bindings.requestedCount"
                    },
                    1
                  ]
                }
              ]
            },
            "message": "Gemini Nano Banana 3 的 8K 输出每次只能生成 1 张"
          },
          {
            "assert": {
              "$or": [
                {
                  "$not": {
                    "$and": [
                      {
                        "$ref": "bindings.isBanana3Family"
                      },
                      {
                        "$eq": [
                          {
                            "$ref": "bindings.outputFormat"
                          },
                          "svg"
                        ]
                      }
                    ]
                  }
                },
                {
                  "$in": [
                    {
                      "$ref": "bindings.requestedResolution"
                    },
                    [
                      "1K",
                      "2K"
                    ]
                  ]
                }
              ]
            },
            "message": "Gemini Nano Banana 3 的 SVG 分层模式只支持 1K 或 2K"
          },
          {
            "assert": {
              "$or": [
                {
                  "$not": {
                    "$ref": "bindings.isBanana3Family"
                  }
                },
                {
                  "$not": {
                    "$or": [
                      {
                        "$eq": [
                          {
                            "$ref": "bindings.outputFormat"
                          },
                          "svg"
                        ]
                      },
                      {
                        "$eq": [
                          {
                            "$ref": "bindings.generationType"
                          },
                          "upscale"
                        ]
                      },
                      {
                        "$eq": [
                          {
                            "$ref": "bindings.generationType"
                          },
                          "svg_layering"
                        ]
                      },
                      {
                        "$ref": "bindings.layerDecomposition"
                      }
                    ]
                  }
                },
                {
                  "$lte": [
                    {
                      "$ref": "bindings.requestedCount"
                    },
                    1
                  ]
                }
              ]
            },
            "message": "Gemini Nano Banana 3 的 SVG、upscale 与图层拆分模式每次只能生成 1 张"
          },
          {
            "assert": {
              "$or": [
                {
                  "$not": {
                    "$ref": "bindings.isBanana3Standard"
                  }
                },
                {
                  "$and": [
                    {
                      "$ne": [
                        {
                          "$ref": "request.providerOptions.apimart-image.google_search"
                        },
                        true
                      ]
                    },
                    {
                      "$ne": [
                        {
                          "$ref": "request.providerOptions.apimart-image.google_image_search"
                        },
                        true
                      ]
                    }
                  ]
                }
              ]
            },
            "message": "Gemini Nano Banana 3 的联网搜索按实际查询次数计费，当前暂未开放"
          },
          {
            "assert": {
              "$switch": {
                "cases": [
                  {
                    "when": {
                      "$ref": "bindings.isBanana3Family"
                    },
                    "then": {
                      "$in": [
                        {
                          "$ref": "bindings.outputFormat"
                        },
                        [
                          "",
                          "auto",
                          "png",
                          "jpeg",
                          "svg"
                        ]
                      ]
                    }
                  },
                  {
                    "when": {
                      "$ref": "bindings.isSeedream"
                    },
                    "then": {
                      "$in": [
                        {
                          "$ref": "bindings.outputFormat"
                        },
                        [
                          "",
                          "auto",
                          "png",
                          "jpeg"
                        ]
                      ]
                    }
                  }
                ],
                "default": {
                  "$in": [
                    {
                      "$ref": "bindings.outputFormat"
                    },
                    [
                      "",
                      "auto"
                    ]
                  ]
                }
              }
            },
            "message": "当前 APIMart 模型不支持所选输出格式"
          },
          {
            "assert": {
              "$if": {
                "condition": {
                  "$or": [
                    {
                      "$ref": "bindings.isBanana3Family"
                    },
                    {
                      "$ref": "bindings.isSeedreamFlash"
                    },
                    {
                      "$ref": "bindings.isSeedream55"
                    }
                  ]
                },
                "then": {
                  "$in": [
                    {
                      "$ref": "bindings.background"
                    },
                    [
                      "",
                      "auto",
                      "transparent",
                      "opaque"
                    ]
                  ]
                },
                "else": {
                  "$in": [
                    {
                      "$ref": "bindings.background"
                    },
                    [
                      "",
                      "auto"
                    ]
                  ]
                }
              }
            },
            "message": "当前 APIMart 模型不支持所选背景模式"
          },
          {
            "assert": {
              "$or": [
                {
                  "$ne": [
                    {
                      "$ref": "bindings.background"
                    },
                    "transparent"
                  ]
                },
                {
                  "$and": [
                    {
                      "$ne": [
                        {
                          "$ref": "bindings.outputFormat"
                        },
                        "jpeg"
                      ]
                    },
                    {
                      "$if": {
                        "condition": {
                          "$ref": "bindings.isSeedreamFlash"
                        },
                        "then": {
                          "$and": [
                            {
                              "$eq": [
                                {
                                  "$len": {
                                    "$ref": "bindings.nonMaskImages"
                                  }
                                },
                                1
                              ]
                            },
                            {
                              "$eq": [
                                {
                                  "$ref": "bindings.outputFormat"
                                },
                                "png"
                              ]
                            }
                          ]
                        },
                        "else": true
                      }
                    }
                  ]
                }
              ]
            },
            "message": "透明背景不能与 JPEG 输出组合"
          },
          {
            "assert": {
              "$or": [
                {
                  "$not": {
                    "$ref": "bindings.layerDecomposition"
                  }
                },
                {
                  "$and": [
                    {
                      "$or": [
                        {
                          "$ref": "bindings.isBanana3Family"
                        },
                        {
                          "$ref": "bindings.isSeedreamFlash"
                        },
                        {
                          "$ref": "bindings.isSeedream55"
                        }
                      ]
                    },
                    {
                      "$if": {
                        "condition": {
                          "$or": [
                            {
                              "$ref": "bindings.isSeedreamFlash"
                            },
                            {
                              "$ref": "bindings.isSeedream55"
                            }
                          ]
                        },
                        "then": {
                          "$and": [
                            {
                              "$eq": [
                                {
                                  "$len": {
                                    "$ref": "bindings.nonMaskImages"
                                  }
                                },
                                1
                              ]
                            },
                            {
                              "$in": [
                                {
                                  "$coalesce": [
                                    {
                                      "$lower": {
                                        "$trim": {
                                          "$ref": "request.providerOptions.apimart-image.layer_size"
                                        }
                                      }
                                    },
                                    "auto"
                                  ]
                                },
                                [
                                  "auto",
                                  "1k",
                                  "1.5k",
                                  "2k"
                                ]
                              ]
                            }
                          ]
                        },
                        "else": true
                      }
                    }
                  ]
                }
              ]
            },
            "message": "图层拆分参数不符合当前 APIMart 模型要求"
          },
          {
            "assert": {
              "$or": [
                {
                  "$not": {
                    "$ref": "bindings.isSeedream55"
                  }
                },
                {
                  "$not": {
                    "$ref": "bindings.layerDecomposition"
                  }
                },
                {
                  "$and": [
                    {
                      "$gte": [
                        {
                          "$coalesce": [
                            {
                              "$ref": "request.providerOptions.apimart-image.max_images"
                            },
                            30
                          ]
                        },
                        2
                      ]
                    },
                    {
                      "$lte": [
                        {
                          "$coalesce": [
                            {
                              "$ref": "request.providerOptions.apimart-image.max_images"
                            },
                            30
                          ]
                        },
                        100
                      ]
                    }
                  ]
                }
              ]
            },
            "message": "Seedream 5.5 图层数量必须为 2 到 100"
          },
          {
            "assert": {
              "$switch": {
                "cases": [
                  {
                    "when": {
                      "$ref": "bindings.isBanana3Ext"
                    },
                    "then": {
                      "$in": [
                        {
                          "$ref": "bindings.generationType"
                        },
                        [
                          "generate",
                          "upscale",
                          "svg_layering"
                        ]
                      ]
                    }
                  },
                  {
                    "when": {
                      "$ref": "bindings.isBanana3Standard"
                    },
                    "then": {
                      "$in": [
                        {
                          "$ref": "bindings.generationType"
                        },
                        [
                          "generate",
                          "upscale"
                        ]
                      ]
                    }
                  }
                ],
                "default": {
                  "$eq": [
                    {
                      "$ref": "bindings.generationType"
                    },
                    "generate"
                  ]
                }
              }
            },
            "message": "当前 APIMart 模型不支持所选 generation_type"
          },
          {
            "assert": {
              "$or": [
                {
                  "$not": {
                    "$ref": "bindings.isSeedreamLite"
                  }
                },
                {
                  "$lte": [
                    {
                      "$add": [
                        {
                          "$len": {
                            "$ref": "bindings.nonMaskImages"
                          }
                        },
                        {
                          "$ref": "bindings.requestedCount"
                        }
                      ]
                    },
                    15
                  ]
                }
              ]
            },
            "message": "Seedream 5.0 Lite 的参考图数量与生成张数之和不能超过 15"
          },
          {
            "assert": {
              "$or": [
                {
                  "$not": {
                    "$ref": "bindings.isKling"
                  }
                },
                {
                  "$not": {
                    "$ref": "bindings.series"
                  }
                },
                {
                  "$and": [
                    {
                      "$lte": [
                        {
                          "$ref": "bindings.requestedCount"
                        },
                        1
                      ]
                    },
                    {
                      "$gte": [
                        {
                          "$coalesce": [
                            {
                              "$ref": "request.providerOptions.apimart-image.series_max_images"
                            },
                            4
                          ]
                        },
                        2
                      ]
                    },
                    {
                      "$lte": [
                        {
                          "$coalesce": [
                            {
                              "$ref": "request.providerOptions.apimart-image.series_max_images"
                            },
                            4
                          ]
                        },
                        4
                      ]
                    }
                  ]
                }
              ]
            },
            "message": "Kling V4 系列模式要求 n 不超过 1，且系列张数为 2 到 4"
          }
        ],
        "create": {
          "method": "POST",
          "path": "/v1/images/generations",
          "contentType": "application/json",
          "body": {
            "$merge": [
              {
                "model": {
                  "$ref": "request.model"
                },
                "prompt": {
                  "$omitEmpty": {
                    "$ref": "request.prompt"
                  }
                },
                "n": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$and": [
                          {
                            "$ref": "bindings.isKling"
                          },
                          {
                            "$ref": "bindings.series"
                          }
                        ]
                      },
                      "then": null,
                      "else": {
                        "$ref": "bindings.requestedCount"
                      }
                    }
                  }
                },
                "size": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$ref": "bindings.isGrok"
                      },
                      "then": null,
                      "else": {
                        "$if": {
                          "condition": {
                            "$and": [
                              {
                                "$ref": "bindings.isSeedream"
                              },
                              {
                                "$ref": "bindings.layerDecomposition"
                              }
                            ]
                          },
                          "then": {
                            "$coalesce": [
                              {
                                "$trim": {
                                  "$ref": "request.providerOptions.apimart-image.layer_size"
                                }
                              },
                              "auto"
                            ]
                          },
                          "else": {
                            "$if": {
                              "condition": {
                                "$and": [
                                  {
                                    "$ref": "bindings.isSeedream55"
                                  },
                                  {
                                    "$eq": [
                                      {
                                        "$ref": "bindings.requestedResolution"
                                      },
                                      "4K"
                                    ]
                                  }
                                ]
                              },
                              "then": {
                                "$ref": "bindings.seedream55Size"
                              },
                              "else": {
                                "$coalesce": [
                                  {
                                    "$trim": {
                                      "$ref": "request.aspectRatio"
                                    }
                                  },
                                  "auto"
                                ]
                              }
                            }
                          }
                        }
                      }
                    }
                  }
                },
                "aspect_ratio": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$ref": "bindings.isGrok"
                      },
                      "then": {
                        "$ref": "bindings.requestedSize"
                      },
                      "else": null
                    }
                  }
                },
                "resolution": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$ref": "bindings.isGrok"
                      },
                      "then": {
                        "$lower": {
                          "$trim": {
                            "$ref": "request.resolution"
                          }
                        }
                      },
                      "else": {
                        "$if": {
                          "condition": {
                            "$and": [
                              {
                                "$ref": "bindings.isSeedream55"
                              },
                              {
                                "$eq": [
                                  {
                                    "$ref": "bindings.requestedResolution"
                                  },
                                  "4K"
                                ]
                              }
                            ]
                          },
                          "then": null,
                          "else": {
                            "$upper": {
                              "$trim": {
                                "$ref": "request.resolution"
                              }
                            }
                          }
                        }
                      }
                    }
                  }
                },
                "quality": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$and": [
                          {
                            "$ref": "bindings.isGrok20"
                          },
                          {
                            "$not": {
                              "$ref": "bindings.hasImages"
                            }
                          }
                        ]
                      },
                      "then": {
                        "$ref": "request.quality"
                      },
                      "else": null
                    }
                  }
                },
                "image_urls": {
                  "$omitEmpty": {
                    "$ref": "bindings.imageUrls"
                  }
                },
                "mask_url": {
                  "$omitEmpty": {
                    "$ref": "bindings.maskUrl"
                  }
                },
                "background": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$and": [
                          {
                            "$or": [
                              {
                                "$ref": "bindings.isBanana3Family"
                              },
                              {
                                "$ref": "bindings.isSeedreamFlash"
                              },
                              {
                                "$ref": "bindings.isSeedream55"
                              }
                            ]
                          },
                          {
                            "$not": {
                              "$in": [
                                {
                                  "$ref": "bindings.background"
                                },
                                [
                                  "",
                                  "auto"
                                ]
                              ]
                            }
                          },
                          {
                            "$not": {
                              "$and": [
                                {
                                  "$ref": "bindings.isSeedream"
                                },
                                {
                                  "$ref": "bindings.layerDecomposition"
                                }
                              ]
                            }
                          }
                        ]
                      },
                      "then": {
                        "$ref": "bindings.background"
                      },
                      "else": null
                    }
                  }
                },
                "output_format": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$and": [
                          {
                            "$not": {
                              "$in": [
                                {
                                  "$ref": "bindings.outputFormat"
                                },
                                [
                                  "",
                                  "auto"
                                ]
                              ]
                            }
                          },
                          {
                            "$not": {
                              "$and": [
                                {
                                  "$ref": "bindings.isBanana3Family"
                                },
                                {
                                  "$eq": [
                                    {
                                      "$ref": "bindings.outputFormat"
                                    },
                                    "svg"
                                  ]
                                }
                              ]
                            }
                          }
                        ]
                      },
                      "then": {
                        "$ref": "bindings.outputFormat"
                      },
                      "else": null
                    }
                  }
                },
                "task": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$and": [
                          {
                            "$ref": "bindings.isBanana3Standard"
                          },
                          {
                            "$eq": [
                              {
                                "$ref": "bindings.outputFormat"
                              },
                              "svg"
                            ]
                          }
                        ]
                      },
                      "then": "svg",
                      "else": {
                        "$if": {
                          "condition": {
                            "$and": [
                              {
                                "$ref": "bindings.isBanana3Standard"
                              },
                              {
                                "$eq": [
                                  {
                                    "$ref": "bindings.generationType"
                                  },
                                  "upscale"
                                ]
                              }
                            ]
                          },
                          "then": "upscale",
                          "else": null
                        }
                      }
                    }
                  }
                },
                "generation_type": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$ref": "bindings.isBanana3Ext"
                      },
                      "then": {
                        "$if": {
                          "condition": {
                            "$or": [
                              {
                                "$eq": [
                                  {
                                    "$ref": "bindings.outputFormat"
                                  },
                                  "svg"
                                ]
                              },
                              {
                                "$eq": [
                                  {
                                    "$ref": "bindings.generationType"
                                  },
                                  "svg_layering"
                                ]
                              }
                            ]
                          },
                          "then": "svg_layering",
                          "else": {
                            "$if": {
                              "condition": {
                                "$eq": [
                                  {
                                    "$ref": "bindings.generationType"
                                  },
                                  "upscale"
                                ]
                              },
                              "then": "upscale",
                              "else": null
                            }
                          }
                        }
                      },
                      "else": null
                    }
                  }
                },
                "layer_decomposition": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$ref": "bindings.layerDecomposition"
                      },
                      "then": true,
                      "else": null
                    }
                  }
                },
                "layer_decomposition_options": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$and": [
                          {
                            "$ref": "bindings.isSeedream55"
                          },
                          {
                            "$ref": "bindings.layerDecomposition"
                          }
                        ]
                      },
                      "then": {
                        "max_images": {
                          "$coalesce": [
                            {
                              "$ref": "request.providerOptions.apimart-image.max_images"
                            },
                            30
                          ]
                        },
                        "text_recognition": {
                          "$coalesce": [
                            {
                              "$ref": "request.providerOptions.apimart-image.text_recognition"
                            },
                            false
                          ]
                        }
                      },
                      "else": null
                    }
                  }
                },
                "thinking_level": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$ref": "bindings.isBanana3Family"
                      },
                      "then": {
                        "$coalesce": [
                          {
                            "$lower": {
                              "$trim": {
                                "$ref": "request.providerOptions.apimart-image.thinking_level"
                              }
                            }
                          },
                          "medium"
                        ]
                      },
                      "else": null
                    }
                  }
                },
                "media_resolution": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$and": [
                          {
                            "$ref": "bindings.isBanana3Family"
                          },
                          {
                            "$ref": "bindings.hasImages"
                          }
                        ]
                      },
                      "then": {
                        "$coalesce": [
                          {
                            "$lower": {
                              "$trim": {
                                "$ref": "request.providerOptions.apimart-image.media_resolution"
                              }
                            }
                          },
                          "high"
                        ]
                      },
                      "else": null
                    }
                  }
                },
                "google_search": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$and": [
                          {
                            "$ref": "bindings.isBanana3Standard"
                          },
                          {
                            "$ref": "request.providerOptions.apimart-image.google_search"
                          }
                        ]
                      },
                      "then": true,
                      "else": null
                    }
                  }
                },
                "google_image_search": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$and": [
                          {
                            "$ref": "bindings.isBanana3Standard"
                          },
                          {
                            "$ref": "request.providerOptions.apimart-image.google_image_search"
                          }
                        ]
                      },
                      "then": true,
                      "else": null
                    }
                  }
                },
                "system_instruction": {
                  "$omitEmpty": {
                    "$ref": "request.providerOptions.apimart-image.system_instruction"
                  }
                },
                "official_fallback": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$and": [
                          {
                            "$ref": "bindings.isBanana21"
                          },
                          {
                            "$ref": "request.providerOptions.apimart-image.official_fallback"
                          }
                        ]
                      },
                      "then": true,
                      "else": null
                    }
                  }
                },
                "nsfw_check": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$ref": "request.providerOptions.apimart-image.nsfw_check"
                      },
                      "then": true,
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
                            "$ref": "bindings.isSeedream"
                          },
                          {
                            "$ref": "request.providerOptions.apimart-image.watermark"
                          }
                        ]
                      },
                      "then": true,
                      "else": null
                    }
                  }
                },
                "sequential_image_generation": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$and": [
                          {
                            "$ref": "bindings.isKling"
                          },
                          {
                            "$ref": "bindings.series"
                          }
                        ]
                      },
                      "then": "auto",
                      "else": null
                    }
                  }
                },
                "sequential_image_generation_options": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$and": [
                          {
                            "$ref": "bindings.isKling"
                          },
                          {
                            "$ref": "bindings.series"
                          }
                        ]
                      },
                      "then": {
                        "max_images": {
                          "$coalesce": [
                            {
                              "$ref": "request.providerOptions.apimart-image.series_max_images"
                            },
                            4
                          ]
                        }
                      },
                      "else": null
                    }
                  }
                }
              },
              {
                "$coalesce": [
                  {
                    "$ref": "request.providerOptions.apimart-image.extra_body"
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
                "$ref": "response.data.id"
              },
              {
                "$ref": "response.data.task_id"
              },
              {
                "$ref": "response.data.0.task_id"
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
