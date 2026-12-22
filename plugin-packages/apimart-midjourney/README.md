# APIMart Midjourney

APIMart Midjourney Imagine 异步生成协议。Niji 快捷版本会归一为官方 `version + niji: true`；首期每次只提交一个任务。创建任务使用 `POST /v1/midjourney/generations`，统一任务查询使用 `GET /v1/tasks/{taskId}?language=zh`。

完整参数与限制见 [docs/interface.md](docs/interface.md)。
