# 小米 MiMo-V2.5 TTS 接口字段

## 协议身份

- 插件 ID：`mimo-audio`。
- Provider ID：`mimo-audio`。
- 能力：`audio`。
- 默认 Base URL：`https://api.xiaomimimo.com/v1`。
- 鉴权驱动：`header`。
- 创建：`POST /chat/completions`。
- 生命周期：同步响应。

## 配置字段

| 字段 | 类型 | 必填 | 含义 |
| --- | --- | --- | --- |
| `apiKey` | secret | 是 | MiMo API Key |

## 统一字段映射

| 统一字段 | 类型 | 必填 | 上游映射 | 说明 |
| --- | --- | --- | --- | --- |
| `model` | string | 是 | `model` | 模型 ID：mimo-v2.5-tts、mimo-v2.5-tts-voicedesign 或 mimo-v2.5-tts-voiceclone。 |
| `prompt` | string | 是 | `messages[assistant].content` | 真正要朗读或演唱的文本，可带 (风格) 与 [音频标签]。 |
| `audioVoice` | string | 否 | `audio.voice` | 预置音色模型使用官方 Voice ID；音色复刻使用参考音频 Data URL。 |
| `audioInstructions` | string | 否 | `messages[user].content` | 自然语言风格/导演指令；音色设计模型必填，用于描述目标音色。 |
| `audioFormat` | string | 否 | `audio.format` | 当前仅支持 wav。 |
| `audios` | media[] | 否 | `audio.voice` | 音色复刻模型使用 1 段 MP3/WAV 参考音频，转为 Data URI。 |
| `providerOptions` | object | 否 | `audio.optimize_text_preview` | 音色设计可选 optimize_text_preview。 |

## 上游请求模板逐字段清单

下表由插件请求模板生成，覆盖 body、query、headers 和 multipart 文件声明中的每个字段。

| 上游位置 | 值或转换表达式 |
| --- | --- |
| `create.method` | `"POST"` |
| `create.path` | `"/chat/completions"` |
| `create.contentType` | `"application/json"` |
| `create.body.model` | `{"$ref":"request.model"}` |
| `create.body.messages` | `{"$concatArrays":[{"$if":{"condition":{"$gt":[{"$len":{"$trim":{"$ref":"request.extra.audioInstructions"}}},0]},"then":[{"role":"user","content":{"$trim":{"$ref":"request.extra.audioInstructions"}}}],"else":[]}},[{"role":"assistant","content":{"$ref":"request.prompt"}}]]}` |
| `create.body.audio.format` | `"wav"` |
| `create.body.audio.voice` | `{"$if":{"condition":{"$eq":[{"$lower":{"$trim":{"$ref":"request.model"}}},"mimo-v2.5-tts-voiceclone"]},"then":{"$trim":{"$ref":"bindings.referenceAudio.dataUrl"}},"else":{"$if":{"condition":{"$eq":[{"$lower":{"$trim":{"$ref":"request.model"}}},"mimo-v2.5-tts-voicedesign"]},"then":null,"else":{"$if":{"condition":{"$or":[{"$eq":[{"$lower":{"$trim":{"$ref":"request.extra.audioVoice"}}},""]},{"$eq":[{"$lower":{"$trim":{"$ref":"request.extra.audioVoice"}}},"alloy"]}]},"then":"mimo_default","else":{"$trim":{"$ref":"request.extra.audioVoice"}}}}}}}}` |
| `create.body.audio.optimize_text_preview` | `{"$if":{"condition":{"$and":[{"$eq":[{"$lower":{"$trim":{"$ref":"request.model"}}},"mimo-v2.5-tts-voicedesign"]},{"$eq":[{"$toBool":{"$ref":"request.providerOptions.mimo-audio.optimize_text_preview"}},true]}]},"then":true,"else":null}}` |
| `create.body.stream` | `false` |

## Provider 扩展键

- `providerOptions.mimo-audio.optimize_text_preview`

动态模型或工作流允许使用文档声明的完整 `parameters/input/extra_body` 对象；该对象是协议本身的开放 schema，不会被宿主裁剪。

## 响应映射逐字段清单

| 映射位置 | 上游路径或转换表达式 |
| --- | --- |
| `response.status` | `"succeeded"` |
| `response.resultKind` | `"audio"` |
| `response.audios[0].b64_json` | `{"$ref":"response.choices.0.message.audio.data"}` |
| `response.audios[0].output_format` | `"wav"` |
| `response.audios[0].mimeType` | `"audio/wav"` |
| `response.usage` | `{"$ref":"response.usage"}` |
| `response.errorPaths[0]` | `"error.code"` |
| `response.errorPaths[1]` | `"error.type"` |
| `response.messagePaths[0]` | `"error.message"` |
| `response.messagePaths[1]` | `"message"` |

## 响应与错误

插件把上游 task/status/text/media/usage 映射为统一结果。临时媒体 URL 标记为 ephemeral，由宿主立即下载持久化。HTTP 错误、业务 code 和 error object 保持失败语义，不包装成成功。

## 兼容边界

三款模型共用同一端点：mimo-v2.5-tts 使用预置 Voice ID；mimo-v2.5-tts-voicedesign 必须提供音色描述且不传 voice；mimo-v2.5-tts-voiceclone 将 1 段 MP3/WAV 参考音频作为 audio.voice 的 Data URI 发送。朗读文本位于 assistant.content，风格/导演/音色描述位于 user.content；非流式输出 WAV，响应音频位于 choices[0].message.audio.data。

<!-- YINGCE_MANIFEST_CONTRACT_START -->
## Manifest 完整接口定义

以下 JSON 与插件包内实际 `manifest.json` 逐字段一致，覆盖插件身份、权限、配置、鉴权、参数、校验、创建、Agent、查询、取消、结果下载、响应和 Agent 响应映射。`documentation` 字段的值就是当前完整文档；为避免文档在自身内部无限递归，JSON 中仅用等义占位文本表示正文。

```json
{
  "apiVersion": "yingce.plugin/v2",
  "id": "mimo-audio",
  "name": "小米 MiMo-V2.5 TTS",
  "version": "1.0.0",
  "author": "Xiaomi MiMo / 影策",
  "description": "小米 MiMo-V2.5 TTS 语音合成协议，覆盖预置音色、音色设计和音色复刻。",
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
        "label": "MiMo API Key",
        "required": true
      }
    ]
  },
  "contributes": {
    "providers": [
      {
        "id": "mimo-audio",
        "label": "小米 MiMo-V2.5 TTS",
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
        "baseUrl": "https://api.xiaomimimo.com/v1",
        "requiresPublicMediaUrls": false,
        "auth": {
          "type": "header",
          "field": "apiKey",
          "header": "api-key"
        },
        "parameters": [
          {
            "name": "model",
            "type": "string",
            "required": true,
            "mapping": "model",
            "description": "模型 ID：mimo-v2.5-tts、mimo-v2.5-tts-voicedesign 或 mimo-v2.5-tts-voiceclone。"
          },
          {
            "name": "prompt",
            "type": "string",
            "required": true,
            "mapping": "messages[assistant].content",
            "description": "真正要朗读或演唱的文本，可带 (风格) 与 [音频标签]。"
          },
          {
            "name": "audioVoice",
            "type": "string",
            "required": false,
            "mapping": "audio.voice",
            "description": "预置音色模型使用官方 Voice ID；音色复刻使用参考音频 Data URL。"
          },
          {
            "name": "audioInstructions",
            "type": "string",
            "required": false,
            "mapping": "messages[user].content",
            "description": "自然语言风格/导演指令；音色设计模型必填，用于描述目标音色。"
          },
          {
            "name": "audioFormat",
            "type": "string",
            "required": false,
            "mapping": "audio.format",
            "description": "当前仅支持 wav。"
          },
          {
            "name": "audios",
            "type": "media[]",
            "required": false,
            "mapping": "audio.voice",
            "description": "音色复刻模型使用 1 段 MP3/WAV 参考音频，转为 Data URI。"
          },
          {
            "name": "providerOptions",
            "type": "object",
            "required": false,
            "mapping": "audio.optimize_text_preview",
            "description": "音色设计可选 optimize_text_preview。"
          }
        ],
        "requestBindings": [
          {
            "name": "referenceAudio",
            "value": {
              "$first": {
                "$sortByOrder": {
                  "$ref": "request.audios"
                }
              }
            }
          }
        ],
        "validations": [
          {
            "assert": {
              "$in": [
                {
                  "$lower": {
                    "$trim": {
                      "$ref": "request.model"
                    }
                  }
                },
                [
                  "mimo-v2.5-tts",
                  "mimo-v2.5-tts-voicedesign",
                  "mimo-v2.5-tts-voiceclone"
                ]
              ]
            },
            "message": "MiMo 音频模型仅支持 mimo-v2.5-tts、mimo-v2.5-tts-voicedesign 或 mimo-v2.5-tts-voiceclone"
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
            "message": "MiMo TTS 输入文本不能为空"
          },
          {
            "assert": {
              "$eq": [
                {
                  "$lower": {
                    "$trim": {
                      "$coalesce": [
                        {
                          "$ref": "request.extra.audioFormat"
                        },
                        "wav"
                      ]
                    }
                  }
                },
                "wav"
              ]
            },
            "message": "MiMo TTS 当前仅支持 WAV 输出"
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
            "message": "MiMo TTS 不支持参考图片"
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
            "message": "MiMo TTS 不支持参考视频"
          },
          {
            "assert": {
              "$or": [
                {
                  "$eq": [
                    {
                      "$lower": {
                        "$trim": {
                          "$ref": "request.model"
                        }
                      }
                    },
                    "mimo-v2.5-tts-voiceclone"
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
            "message": "只有 mimo-v2.5-tts-voiceclone 支持参考音频"
          },
          {
            "assert": {
              "$or": [
                {
                  "$not": {
                    "$eq": [
                      {
                        "$lower": {
                          "$trim": {
                            "$ref": "request.model"
                          }
                        }
                      },
                      "mimo-v2.5-tts-voiceclone"
                    ]
                  }
                },
                {
                  "$eq": [
                    {
                      "$len": {
                        "$ref": "request.audios"
                      }
                    },
                    1
                  ]
                }
              ]
            },
            "message": "音色复刻模型需要且只能连接 1 段参考音频"
          },
          {
            "assert": {
              "$or": [
                {
                  "$not": {
                    "$eq": [
                      {
                        "$lower": {
                          "$trim": {
                            "$ref": "request.model"
                          }
                        }
                      },
                      "mimo-v2.5-tts-voicedesign"
                    ]
                  }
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
            "message": "音色设计模型需要填写音色设计描述"
          },
          {
            "assert": {
              "$or": [
                {
                  "$not": {
                    "$eq": [
                      {
                        "$lower": {
                          "$trim": {
                            "$ref": "request.model"
                          }
                        }
                      },
                      "mimo-v2.5-tts-voiceclone"
                    ]
                  }
                },
                {
                  "$gt": [
                    {
                      "$len": {
                        "$trim": {
                          "$ref": "bindings.referenceAudio.dataUrl"
                        }
                      }
                    },
                    0
                  ]
                }
              ]
            },
            "message": "音色复刻参考音频需要以内嵌音频 Data URL 提交，请上传 MP3 或 WAV 素材"
          },
          {
            "assert": {
              "$or": [
                {
                  "$not": {
                    "$eq": [
                      {
                        "$lower": {
                          "$trim": {
                            "$ref": "request.model"
                          }
                        }
                      },
                      "mimo-v2.5-tts-voiceclone"
                    ]
                  }
                },
                {
                  "$in": [
                    {
                      "$lower": {
                        "$trim": {
                          "$ref": "bindings.referenceAudio.mimeType"
                        }
                      }
                    },
                    [
                      "audio/mpeg",
                      "audio/mp3",
                      "audio/wav",
                      "audio/x-wav",
                      "audio/wave"
                    ]
                  ]
                }
              ]
            },
            "message": "音色复刻参考音频仅支持 MP3 或 WAV"
          },
          {
            "assert": {
              "$or": [
                {
                  "$not": {
                    "$eq": [
                      {
                        "$lower": {
                          "$trim": {
                            "$ref": "request.model"
                          }
                        }
                      },
                      "mimo-v2.5-tts-voiceclone"
                    ]
                  }
                },
                {
                  "$lte": [
                    {
                      "$len": {
                        "$ref": "bindings.referenceAudio.dataUrl"
                      }
                    },
                    10485760
                  ]
                }
              ]
            },
            "message": "音色复刻参考音频 Base64 后不能超过 10 MB"
          }
        ],
        "create": {
          "method": "POST",
          "path": "/chat/completions",
          "contentType": "application/json",
          "body": {
            "model": {
              "$ref": "request.model"
            },
            "messages": {
              "$concatArrays": [
                {
                  "$if": {
                    "condition": {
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
                    },
                    "then": [
                      {
                        "role": "user",
                        "content": {
                          "$trim": {
                            "$ref": "request.extra.audioInstructions"
                          }
                        }
                      }
                    ],
                    "else": []
                  }
                },
                [
                  {
                    "role": "assistant",
                    "content": {
                      "$ref": "request.prompt"
                    }
                  }
                ]
              ]
            },
            "audio": {
              "format": "wav",
              "voice": {
                "$if": {
                  "condition": {
                    "$eq": [
                      {
                        "$lower": {
                          "$trim": {
                            "$ref": "request.model"
                          }
                        }
                      },
                      "mimo-v2.5-tts-voiceclone"
                    ]
                  },
                  "then": {
                    "$trim": {
                      "$ref": "bindings.referenceAudio.dataUrl"
                    }
                  },
                  "else": {
                    "$if": {
                      "condition": {
                        "$eq": [
                          {
                            "$lower": {
                              "$trim": {
                                "$ref": "request.model"
                              }
                            }
                          },
                          "mimo-v2.5-tts-voicedesign"
                        ]
                      },
                      "then": null,
                      "else": {
                        "$if": {
                          "condition": {
                            "$or": [
                              {
                                "$eq": [
                                  {
                                    "$lower": {
                                      "$trim": {
                                        "$ref": "request.extra.audioVoice"
                                      }
                                    }
                                  },
                                  ""
                                ]
                              },
                              {
                                "$eq": [
                                  {
                                    "$lower": {
                                      "$trim": {
                                        "$ref": "request.extra.audioVoice"
                                      }
                                    }
                                  },
                                  "alloy"
                                ]
                              }
                            ]
                          },
                          "then": "mimo_default",
                          "else": {
                            "$trim": {
                              "$ref": "request.extra.audioVoice"
                            }
                          }
                        }
                      }
                    }
                  }
                }
              },
              "optimize_text_preview": {
                "$if": {
                  "condition": {
                    "$and": [
                      {
                        "$eq": [
                          {
                            "$lower": {
                              "$trim": {
                                "$ref": "request.model"
                              }
                            }
                          },
                          "mimo-v2.5-tts-voicedesign"
                        ]
                      },
                      {
                        "$eq": [
                          {
                            "$toBool": {
                              "$ref": "request.providerOptions.mimo-audio.optimize_text_preview"
                            }
                          },
                          true
                        ]
                      }
                    ]
                  },
                  "then": true,
                  "else": null
                }
              }
            },
            "stream": false
          }
        },
        "response": {
          "status": "succeeded",
          "resultKind": "audio",
          "audios": [
            {
              "b64_json": {
                "$ref": "response.choices.0.message.audio.data"
              },
              "output_format": "wav",
              "mimeType": "audio/wav"
            }
          ],
          "usage": {
            "$ref": "response.usage"
          },
          "errorPaths": [
            "error.code",
            "error.type"
          ],
          "messagePaths": [
            "error.message",
            "message"
          ]
        }
      }
    ]
  }
}
```
<!-- YINGCE_MANIFEST_CONTRACT_END -->
