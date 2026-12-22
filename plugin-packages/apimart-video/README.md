# APIMart Video

APIMart 异步视频协议，支持云端视频生成和任务查询。

创建任务使用 `POST /v1/videos/generations`，查询使用 `GET /v1/tasks/{taskId}?language=zh`。插件会把参考图片、参考视频、参考音频、时长、画幅和清晰度映射到上游 JSON，并将最终视频临时地址交给宿主下载持久化。
