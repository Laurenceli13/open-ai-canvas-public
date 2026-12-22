# APIMart Image

APIMart 异步图片生成协议，覆盖 Gemini Nano Banana 2.1/3、Grok Imagine Image 2.0、Kling V4 Image 与 Seedream 5.0/5.5。Seedream 5.5 的 4K 会自动转换为官方精确像素尺寸；创建任务使用 `POST /v1/images/generations`，查询使用 `GET /v1/tasks/{taskId}?language=zh`。

完整参数、模型限制与响应映射见 [docs/interface.md](docs/interface.md)。
