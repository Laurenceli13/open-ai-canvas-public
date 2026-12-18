# MUSE2API 音频生成（异步） 接口字段

## 协议身份

- 插件 ID：`muse2api-audio`。
- Provider ID：`muse2api-audio`。
- 能力：`audio`。
- 默认 Base URL：`https://muse.aisubroyal.ccwu.cc`。
- 鉴权驱动：`bearer`。
- 创建：`POST /v1/audio/generations`。
- 查询：`GET /v1/audio/{{taskId}}`。

## 配置字段

| 字段 | 类型 | 必填 | 含义 |
| --- | --- | --- | --- |
| `apiKey` | secret | 是 | API Key |

## 统一字段映射

| 统一字段 | 类型 | 必填 | 上游映射 | 说明 |
| --- | --- | --- | --- | --- |
| `model` | string | 是 | `model` | MUSE2API 音频模型 ID，默认 muse-audio。 |
| `prompt` | string | 否 | `prompt` | 语音文本、音乐描述或旁白与背景音乐的混合描述；可与配乐/指令字段二选一。 |
| `providerOptions` | object | 否 | `mode/voice/language/tone/style/emotion/speed/background/music/sound/instructions/duration/timeout` | MUSE2API 音频模式与可选参数。 |

## 上游请求模板逐字段清单

下表由插件请求模板生成，覆盖 body、query、headers 和 multipart 文件声明中的每个字段。

| 上游位置 | 值或转换表达式 |
| --- | --- |
| `create.method` | `"POST"` |
| `create.path` | `"/v1/audio/generations"` |
| `create.contentType` | `"application/json"` |
| `create.body.model` | `{"$ref":"request.model"}` |
| `create.body.mode` | `{"$coalesce":[{"$trim":{"$ref":"request.extra.audioMuseMode"}},"auto"]}` |
| `create.body.prompt` | `{"$omitEmpty":{"$trim":{"$ref":"request.prompt"}}}` |
| `create.body.voice` | `{"$omitEmpty":{"$trim":{"$ref":"request.extra.audioVoice"}}}` |
| `create.body.language` | `{"$omitEmpty":{"$trim":{"$ref":"request.extra.audioLanguage"}}}` |
| `create.body.tone` | `{"$omitEmpty":{"$trim":{"$ref":"request.extra.audioMuseTone"}}}` |
| `create.body.style` | `{"$omitEmpty":{"$trim":{"$ref":"request.extra.audioMuseStyle"}}}` |
| `create.body.emotion` | `{"$omitEmpty":{"$trim":{"$ref":"request.extra.audioMuseEmotion"}}}` |
| `create.body.speed` | `{"$coalesce":[{"$if":{"condition":{"$ne":[{"$toFloat":{"$ref":"request.extra.audioSpeed"}},0]},"then":{"$toFloat":{"$ref":"request.extra.audioSpeed"}},"else":null}},{"$omitEmpty":{"$trim":{"$ref":"request.extra.audioSpeed"}}},1]}` |
| `create.body.background` | `{"$omitEmpty":{"$trim":{"$ref":"request.extra.audioMuseBackground"}}}` |
| `create.body.music` | `{"$omitEmpty":{"$trim":{"$ref":"request.extra.audioMuseMusic"}}}` |
| `create.body.sound` | `{"$omitEmpty":{"$trim":{"$ref":"request.extra.audioMuseSound"}}}` |
| `create.body.instructions` | `{"$omitEmpty":{"$trim":{"$ref":"request.extra.audioInstructions"}}}` |
| `create.body.duration` | `{"$omitEmpty":{"$if":{"condition":{"$gt":[{"$toInt":{"$ref":"request.extra.audioMuseDuration"}},0]},"then":{"$toInt":{"$ref":"request.extra.audioMuseDuration"}},"else":null}}}` |
| `create.body.timeout` | `{"$if":{"condition":{"$gt":[{"$toInt":{"$ref":"request.extra.audioMuseTimeout"}},0]},"then":{"$toInt":{"$ref":"request.extra.audioMuseTimeout"}},"else":300}}` |
| `poll.method` | `"GET"` |
| `poll.path` | `"/v1/audio/{{taskId}}"` |
| `result.method` | `"GET"` |
| `result.path` | `"/v1/audio/{{taskId}}/content"` |
| `result.headers.Accept` | `"audio/*"` |

## Provider 扩展键

- 无额外扩展键。

动态模型或工作流允许使用文档声明的完整 `parameters/input/extra_body` 对象；该对象是协议本身的开放 schema，不会被宿主裁剪。

## 响应映射逐字段清单

| 映射位置 | 上游路径或转换表达式 |
| --- | --- |
| `response.taskId` | `{"$coalesce":[{"$ref":"response.id"},{"$ref":"response.task_id"},{"$ref":"response.data.id"},{"$ref":"taskId"}]}` |
| `response.status` | `{"$coalesce":[{"$ref":"response.status"},{"$ref":"response.data.status"},"pending"]}` |
| `response.message` | `{"$coalesce":[{"$ref":"response.error.message"},{"$ref":"response.message"},{"$ref":"response.msg"},{"$ref":"response.data.error.message"},{"$ref":"response.data.message"},{"$ref":"response.fail_reason"}]}` |
| `response.audios` | `{"$coalesce":[{"$ref":"response.result.storage_url"},{"$ref":"response.data.result.storage_url"},{"$ref":"response.result.url"},{"$ref":"response.data.result.url"},{"$ref":"response.audio.url"},{"$ref":"response.audio_url"},{"$ref":"response.data.audio_url"},{"$ref":"response.storage_url"},{"$ref":"response.url"},{"$ref":"response.output.url"}]}` |
| `response.errorPaths[0]` | `"error.code"` |
| `response.resultEphemeral` | `true` |
| `response.messagePaths[0]` | `"error.message"` |
| `response.messagePaths[1]` | `"message"` |
| `response.messagePaths[2]` | `"msg"` |

## 响应与错误

插件把上游 task/status/text/media/usage 映射为统一结果。临时媒体 URL 标记为 ephemeral，由宿主立即下载持久化。HTTP 错误、业务 code 和 error object 保持失败语义，不包装成成功。

## 兼容边界

异步创建 /v1/audio/generations，轮询 /v1/audio/{task_id}，完成后优先读取 result.storage_url/result.url，否则从 /content 下载 MP3。mix 表示由 Muse 一次性直接生成旁白与背景音乐的混合成品，不是两段拼接或客户端混音。

---

# MUSE2API Speech（同步 MP3） 接口字段

## 协议身份

- 插件 ID：`muse2api-audio`。
- Provider ID：`muse2api-audio-speech`。
- 能力：`audio`。
- 默认 Base URL：`https://muse.aisubroyal.ccwu.cc`。
- 鉴权驱动：`bearer`。
- 创建：`POST /v1/audio/speech`。
- 生命周期：同步响应。

## 配置字段

| 字段 | 类型 | 必填 | 含义 |
| --- | --- | --- | --- |
| `apiKey` | secret | 是 | API Key |

## 统一字段映射

| 统一字段 | 类型 | 必填 | 上游映射 | 说明 |
| --- | --- | --- | --- | --- |
| `model` | string | 是 | `model` | muse-audio 或 OpenAI 兼容的 tts-1。 |
| `prompt` | string | 是 | `input` | 待合成的文本。 |
| `providerOptions` | object | 否 | `voice/speed/instructions` | 同步 Speech 的可选参数。 |

## 上游请求模板逐字段清单

下表由插件请求模板生成，覆盖 body、query、headers 和 multipart 文件声明中的每个字段。

| 上游位置 | 值或转换表达式 |
| --- | --- |
| `create.method` | `"POST"` |
| `create.path` | `"/v1/audio/speech"` |
| `create.contentType` | `"application/json"` |
| `create.body.model` | `{"$ref":"request.model"}` |
| `create.body.input` | `{"$ref":"request.prompt"}` |
| `create.body.voice` | `{"$omitEmpty":{"$coalesce":[{"$trim":{"$ref":"request.extra.audioVoice"}},{"$if":{"condition":{"$eq":[{"$lower":{"$ref":"request.model"}},"tts-1"]},"then":"alloy","else":null}}]}}` |
| `create.body.speed` | `{"$coalesce":[{"$if":{"condition":{"$ne":[{"$toFloat":{"$ref":"request.extra.audioSpeed"}},0]},"then":{"$toFloat":{"$ref":"request.extra.audioSpeed"}},"else":null}},{"$omitEmpty":{"$trim":{"$ref":"request.extra.audioSpeed"}}},1]}` |
| `create.body.instructions` | `{"$omitEmpty":{"$trim":{"$ref":"request.extra.audioInstructions"}}}` |
| `create.body.response_format` | `"mp3"` |

## Provider 扩展键

- 无额外扩展键。

动态模型或工作流允许使用文档声明的完整 `parameters/input/extra_body` 对象；该对象是协议本身的开放 schema，不会被宿主裁剪。

## 响应映射逐字段清单

| 映射位置 | 上游路径或转换表达式 |
| --- | --- |
| `response.binaryPayload` | `true` |
| `response.resultKind` | `"audio"` |
| `response.status` | `"succeeded"` |
| `response.errorPaths[0]` | `"error.code"` |
| `response.messagePaths[0]` | `"error.message"` |
| `response.messagePaths[1]` | `"message"` |
| `response.messagePaths[2]` | `"msg"` |

## 响应与错误

插件把上游 task/status/text/media/usage 映射为统一结果。临时媒体 URL 标记为 ephemeral，由宿主立即下载持久化。HTTP 错误、业务 code 和 error object 保持失败语义，不包装成成功。

## 兼容边界

OpenAI Speech 同步兼容：POST /v1/audio/speech 直接返回 audio/mpeg 字节流；当前只支持 mp3/mpeg，不支持流式、GIF 或参考音频。

<!-- YINGCE_MANIFEST_CONTRACT_START -->
## Manifest 完整接口定义

以下 JSON 与插件包内实际 `manifest.json` 逐字段一致，覆盖插件身份、权限、配置、鉴权、参数、校验、创建、Agent、查询、取消、结果下载、响应和 Agent 响应映射。`documentation` 字段的值就是当前完整文档；为避免文档在自身内部无限递归，JSON 中仅用等义占位文本表示正文。

```json
{
  "apiVersion": "yingce.plugin/v2",
  "id": "muse2api-audio",
  "name": "MUSE2API 音频",
  "version": "1.0.1",
  "author": "MUSE2API / 影策",
  "description": "MUSE2API 音频 独立请求协议插件。",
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
        "id": "muse2api-audio",
        "label": "MUSE2API 音频生成（异步）",
        "capabilities": [
          "audio"
        ],
        "scopes": [
          "admin.system-channel",
          "user.custom-channel",
          "canvas",
          "creation",
          "agent"
        ],
        "baseUrl": "https://muse.aisubroyal.ccwu.cc",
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
            "description": "MUSE2API 音频模型 ID，默认 muse-audio。"
          },
          {
            "name": "prompt",
            "type": "string",
            "required": false,
            "mapping": "prompt",
            "description": "语音文本、音乐描述或旁白与背景音乐的混合描述；可与配乐/指令字段二选一。"
          },
          {
            "name": "providerOptions",
            "type": "object",
            "required": false,
            "mapping": "mode/voice/language/tone/style/emotion/speed/background/music/sound/instructions/duration/timeout",
            "description": "MUSE2API 音频模式与可选参数。"
          }
        ],
        "validations": [
          {
            "assert": {
              "$in": [
                {
                  "$coalesce": [
                    {
                      "$trim": {
                        "$ref": "request.extra.audioMuseMode"
                      }
                    },
                    "auto"
                  ]
                },
                [
                  "voice",
                  "music",
                  "mix",
                  "auto"
                ]
              ]
            },
            "message": "MUSE2API 音频模式只支持 voice、music、mix 或 auto"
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
                  "$gt": [
                    {
                      "$len": {
                        "$trim": {
                          "$ref": "request.extra.audioMuseBackground"
                        }
                      }
                    },
                    0
                  ]
                },
                {
                  "$gt": [
                    {
                      "$len": {
                        "$trim": {
                          "$ref": "request.extra.audioMuseMusic"
                        }
                      }
                    },
                    0
                  ]
                },
                {
                  "$gt": [
                    {
                      "$len": {
                        "$trim": {
                          "$ref": "request.extra.audioMuseSound"
                        }
                      }
                    },
                    0
                  ]
                },
                {
                  "$gt": [
                    {
                      "$len": {
                        "$trim": {
                          "$ref": "request.extra.audioInstructions"
                        }
                      }
                    },
                    0
                  ]
                }
              ]
            },
            "message": "MUSE2API 音频需要至少提供提示词、背景、音乐、音效或声音指令之一"
          },
          {
            "assert": {
              "$or": [
                {
                  "$eq": [
                    {
                      "$trim": {
                        "$ref": "request.extra.audioMuseDuration"
                      }
                    },
                    ""
                  ]
                },
                {
                  "$and": [
                    {
                      "$gte": [
                        {
                          "$toInt": {
                            "$ref": "request.extra.audioMuseDuration"
                          }
                        },
                        1
                      ]
                    },
                    {
                      "$lte": [
                        {
                          "$toInt": {
                            "$ref": "request.extra.audioMuseDuration"
                          }
                        },
                        300
                      ]
                    }
                  ]
                }
              ]
            },
            "message": "MUSE2API 音频时长必须是 1–300 秒整数"
          },
          {
            "assert": {
              "$or": [
                {
                  "$eq": [
                    {
                      "$trim": {
                        "$ref": "request.extra.audioMuseTimeout"
                      }
                    },
                    ""
                  ]
                },
                {
                  "$and": [
                    {
                      "$gte": [
                        {
                          "$toInt": {
                            "$ref": "request.extra.audioMuseTimeout"
                          }
                        },
                        30
                      ]
                    },
                    {
                      "$lte": [
                        {
                          "$toInt": {
                            "$ref": "request.extra.audioMuseTimeout"
                          }
                        },
                        3600
                      ]
                    }
                  ]
                }
              ]
            },
            "message": "MUSE2API 音频超时必须是 30–3600 秒整数"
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
            "message": "MUSE2API 音频当前不支持参考音频输入"
          },
          {
            "assert": {
              "$eq": [
                {
                  "$len": {
                    "$ref": "request.images"
                  }
                },
                0
              ]
            },
            "message": "MUSE2API 音频当前不支持参考图片输入"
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
            "message": "MUSE2API 音频当前不支持参考视频输入"
          }
        ],
        "create": {
          "method": "POST",
          "path": "/v1/audio/generations",
          "contentType": "application/json",
          "body": {
            "model": {
              "$ref": "request.model"
            },
            "mode": {
              "$coalesce": [
                {
                  "$trim": {
                    "$ref": "request.extra.audioMuseMode"
                  }
                },
                "auto"
              ]
            },
            "prompt": {
              "$omitEmpty": {
                "$trim": {
                  "$ref": "request.prompt"
                }
              }
            },
            "voice": {
              "$omitEmpty": {
                "$trim": {
                  "$ref": "request.extra.audioVoice"
                }
              }
            },
            "language": {
              "$omitEmpty": {
                "$trim": {
                  "$ref": "request.extra.audioLanguage"
                }
              }
            },
            "tone": {
              "$omitEmpty": {
                "$trim": {
                  "$ref": "request.extra.audioMuseTone"
                }
              }
            },
            "style": {
              "$omitEmpty": {
                "$trim": {
                  "$ref": "request.extra.audioMuseStyle"
                }
              }
            },
            "emotion": {
              "$omitEmpty": {
                "$trim": {
                  "$ref": "request.extra.audioMuseEmotion"
                }
              }
            },
            "speed": {
              "$coalesce": [
                {
                  "$if": {
                    "condition": {
                      "$ne": [
                        {
                          "$toFloat": {
                            "$ref": "request.extra.audioSpeed"
                          }
                        },
                        0
                      ]
                    },
                    "then": {
                      "$toFloat": {
                        "$ref": "request.extra.audioSpeed"
                      }
                    },
                    "else": null
                  }
                },
                {
                  "$omitEmpty": {
                    "$trim": {
                      "$ref": "request.extra.audioSpeed"
                    }
                  }
                },
                1
              ]
            },
            "background": {
              "$omitEmpty": {
                "$trim": {
                  "$ref": "request.extra.audioMuseBackground"
                }
              }
            },
            "music": {
              "$omitEmpty": {
                "$trim": {
                  "$ref": "request.extra.audioMuseMusic"
                }
              }
            },
            "sound": {
              "$omitEmpty": {
                "$trim": {
                  "$ref": "request.extra.audioMuseSound"
                }
              }
            },
            "instructions": {
              "$omitEmpty": {
                "$trim": {
                  "$ref": "request.extra.audioInstructions"
                }
              }
            },
            "duration": {
              "$omitEmpty": {
                "$if": {
                  "condition": {
                    "$gt": [
                      {
                        "$toInt": {
                          "$ref": "request.extra.audioMuseDuration"
                        }
                      },
                      0
                    ]
                  },
                  "then": {
                    "$toInt": {
                      "$ref": "request.extra.audioMuseDuration"
                    }
                  },
                  "else": null
                }
              }
            },
            "timeout": {
              "$if": {
                "condition": {
                  "$gt": [
                    {
                      "$toInt": {
                        "$ref": "request.extra.audioMuseTimeout"
                      }
                    },
                    0
                  ]
                },
                "then": {
                  "$toInt": {
                    "$ref": "request.extra.audioMuseTimeout"
                  }
                },
                "else": 300
              }
            }
          }
        },
        "poll": {
          "method": "GET",
          "path": "/v1/audio/{{taskId}}"
        },
        "result": {
          "method": "GET",
          "path": "/v1/audio/{{taskId}}/content",
          "headers": {
            "Accept": "audio/*"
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
              },
              {
                "$ref": "response.msg"
              },
              {
                "$ref": "response.data.error.message"
              },
              {
                "$ref": "response.data.message"
              },
              {
                "$ref": "response.fail_reason"
              },
              {
                "$ref": "response.error"
              }
            ]
          },
          "audios": {
            "$coalesce": [
              {
                "$ref": "response.result.storage_url"
              },
              {
                "$ref": "response.data.result.storage_url"
              },
              {
                "$ref": "response.result.url"
              },
              {
                "$ref": "response.data.result.url"
              },
              {
                "$ref": "response.audio.url"
              },
              {
                "$ref": "response.audio_url"
              },
              {
                "$ref": "response.data.audio_url"
              },
              {
                "$ref": "response.storage_url"
              },
              {
                "$ref": "response.url"
              },
              {
                "$ref": "response.output.url"
              }
            ]
          },
          "errorPaths": [
            "error.code"
          ],
          "resultEphemeral": true,
          "messagePaths": [
            "error.message",
            "message",
            "msg"
          ]
        }
      },
      {
        "id": "muse2api-audio-speech",
        "label": "MUSE2API Speech（同步 MP3）",
        "capabilities": [
          "audio"
        ],
        "scopes": [
          "admin.system-channel",
          "user.custom-channel",
          "canvas",
          "creation",
          "agent"
        ],
        "baseUrl": "https://muse.aisubroyal.ccwu.cc",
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
            "description": "muse-audio 或 OpenAI 兼容的 tts-1。"
          },
          {
            "name": "prompt",
            "type": "string",
            "required": true,
            "mapping": "input",
            "description": "待合成的文本。"
          },
          {
            "name": "providerOptions",
            "type": "object",
            "required": false,
            "mapping": "voice/speed/instructions",
            "description": "同步 Speech 的可选参数。"
          }
        ],
        "validations": [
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
            "message": "MUSE2API Speech 输入文本不能为空"
          },
          {
            "assert": {
              "$in": [
                {
                  "$lower": {
                    "$trim": {
                      "$coalesce": [
                        {
                          "$ref": "request.extra.audioFormat"
                        },
                        "mp3"
                      ]
                    }
                  }
                },
                [
                  "mp3",
                  "mpeg"
                ]
              ]
            },
            "message": "MUSE2API Speech 当前仅支持 MP3"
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
            "message": "MUSE2API Speech 当前不支持参考音频输入"
          },
          {
            "assert": {
              "$eq": [
                {
                  "$len": {
                    "$ref": "request.images"
                  }
                },
                0
              ]
            },
            "message": "MUSE2API Speech 当前不支持参考图片输入"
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
            "message": "MUSE2API Speech 当前不支持参考视频输入"
          }
        ],
        "create": {
          "method": "POST",
          "path": "/v1/audio/speech",
          "contentType": "application/json",
          "body": {
            "model": {
              "$ref": "request.model"
            },
            "input": {
              "$ref": "request.prompt"
            },
            "voice": {
              "$omitEmpty": {
                "$coalesce": [
                  {
                    "$trim": {
                      "$ref": "request.extra.audioVoice"
                    }
                  },
                  {
                    "$if": {
                      "condition": {
                        "$eq": [
                          {
                            "$lower": {
                              "$ref": "request.model"
                            }
                          },
                          "tts-1"
                        ]
                      },
                      "then": "alloy",
                      "else": null
                    }
                  }
                ]
              }
            },
            "speed": {
              "$coalesce": [
                {
                  "$if": {
                    "condition": {
                      "$ne": [
                        {
                          "$toFloat": {
                            "$ref": "request.extra.audioSpeed"
                          }
                        },
                        0
                      ]
                    },
                    "then": {
                      "$toFloat": {
                        "$ref": "request.extra.audioSpeed"
                      }
                    },
                    "else": null
                  }
                },
                {
                  "$omitEmpty": {
                    "$trim": {
                      "$ref": "request.extra.audioSpeed"
                    }
                  }
                },
                1
              ]
            },
            "instructions": {
              "$omitEmpty": {
                "$trim": {
                  "$ref": "request.extra.audioInstructions"
                }
              }
            },
            "response_format": "mp3"
          }
        },
        "response": {
          "binaryPayload": true,
          "resultKind": "audio",
          "status": "succeeded",
          "errorPaths": [
            "error.code"
          ],
          "messagePaths": [
            "error.message",
            "message",
            "msg"
          ]
        }
      }
    ]
  }
}
```
<!-- YINGCE_MANIFEST_CONTRACT_END -->
