# APIMart Video

APIMart 异步视频协议，支持云端视频生成和任务查询。

创建任务使用 `POST /v1/videos/generations`，查询使用 `GET /v1/tasks/{taskId}?language=zh`。插件会把参考图片、参考视频、参考音频、时长、画幅和清晰度映射到上游 JSON，并将最终视频临时地址交给宿主下载持久化。

协议同时兼容 APIMart 的 Seedance 2.5 / 2.6 Flash、Kling 2.6 / 3.0 Turbo、HappyWan、Wan 3.0、Grok Imagine 1.5 官方与 Ext 等模型族：按模型映射 `image_with_roles`、`first_frame_image`、`mode`、`audio`、`generate_audio`、`generation_type`、`omni_reference_task_type` 等字段，并解析 `data.result.videos[].url[]` 嵌套结果。Seedance 2.5 另支持 APIMart 样片创建与成片渲染。

首尾帧模式的画幅约束、Kling 2.6 音频/尾帧互斥，以及暂未开放的 `extend`、4K HDR 和 HappyWan Prime 参考视频边界见接口文档。
