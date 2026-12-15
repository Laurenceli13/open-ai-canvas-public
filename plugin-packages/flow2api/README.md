# Flow2API

Google Flow 的 OpenAI Chat Completions 接入。图片和视频都调用
`/v1/chat/completions`，从助手正文中的 Markdown 图片或 HTML `<video>`
地址提取结果。模型名决定图片分辨率档、视频时长和画幅。正文没有媒体地址时
任务按失败处理并进入统一退款链路；上游 `error.message` 或 `message` 会原样
返回给用户，不会把空结果记成成功。

完整字段见 [docs/interface.md](docs/interface.md)。
