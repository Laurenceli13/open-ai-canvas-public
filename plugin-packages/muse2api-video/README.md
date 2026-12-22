# MUSE2API Async Video

MUSE2API 视频生成、参考素材、编辑与续拍的 JSON 异步任务协议插件。创建任务时发送顶层 `model`、`prompt`、4–30 秒整数 `duration`、六种画幅，以及可选的图片、视频和音频参考，随后轮询任务并下载结果视频。

完整请求与响应映射见 [docs/interface.md](docs/interface.md)。
