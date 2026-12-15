# 阿里云 CosyVoice

## 接口

阿里云 CosyVoice 协议通过百炼 DashScope WebSocket 双向流调用实时语音合成服务。连接地址为 `wss://{WorkspaceId}.cn-beijing.maas.aliyuncs.com/api-ws/v1/inference` 或 `wss://{WorkspaceId}.ap-southeast-1.maas.aliyuncs.com/api-ws/v1/inference`，握手头使用 `Authorization: Bearer <API Key>`，并按官方流程发送 `run-task`、`continue-task` 和 `finish-task` 事件。

{{OPERATIONS}}

## 模型

当前模型示例为 `cosyvoice-v3-flash`。模型由渠道模型配置原样发送到 `payload.model`；不同 CosyVoice 模型是否支持某种音色、格式和采样率，以阿里云百炼官方文档为准。

## 参数

{{PARAMETERS}}

业务空间 ID 在渠道自定义请求头 `X-DashScope-WorkSpace` 中填写。文本按 1000 字分片通过 `continue-task` 发送；格式支持 `mp3` 和 `wav`，语速倍率支持 0.5-2。每个任务生成独立 `task_id`，音频通过 WebSocket 二进制消息返回。

## 官方

官方文档：[CosyVoice WebSocket API](https://help.aliyun.com/zh/model-studio/cosyvoice-websocket-api)。

握手阶段的 401/403、`task-failed`、连接中断、空音频或音频格式不匹配都会作为失败返回。成功音频由宿主统一持久化，后续显示、下载和计费不依赖上游临时地址。

{{CONTRACT}}
