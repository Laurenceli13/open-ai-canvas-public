# MUSE2API Async Video

MUSE2API 视频生成与图生视频的 JSON 异步任务协议插件。创建任务时发送顶层 `model`、`prompt`、整数 `duration`、画幅，以及可选的 `images` 参考图，随后轮询任务并下载结果视频。

完整请求与响应映射见 [docs/interface.md](docs/interface.md)。
