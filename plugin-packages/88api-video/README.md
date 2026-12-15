# 88API Video

88API 视频生成协议。模型支持的标准字段会发送 `seconds`、`images` 和
`generate_audio`；首尾帧、参考视频与参考音频放在 `metadata`，兼容 88API
不同视频模型的参数结构。结果无直链时从 `/v1/videos/{taskId}/content` 下载。
