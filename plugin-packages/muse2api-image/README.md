# MUSE2API Image

MUSE2API 同步图片协议。无参考图时调用 `/v1/images/generations`，带参考图时调用
`/v1/images/edits`。请求和响应均为 JSON，最多接受 4 张参考图。响应没有
`data` 图片时按失败处理，不会把空结果记成成功。

完整字段见 [docs/interface.md](docs/interface.md)。
