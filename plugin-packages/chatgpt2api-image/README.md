# ChatGPT2API Image

ChatGPT2API 图片生成与参考图编辑协议。静态图支持 PNG、JPEG、WebP，
动画支持 GIF，矢量图支持 SVG。GIF 与 SVG 只允许 `gpt-image-2.6`、
`gpt-image-2.6-flare`、`gpt-image-2.6-sunburst`；GIF 可发送 `frame_count`
和 `frame_duration_ms`，所有请求使用 `response_format=b64_json`。响应没有
`data` 图片时按失败处理，不会把空结果记成成功。

完整字段见 [docs/interface.md](docs/interface.md)。
