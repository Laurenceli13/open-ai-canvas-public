# TokenDance Image

TokenDance 图片协议。普通图片模型使用 OpenAI Images 路径；Seedream、
Doubao 和方舟图片模型切换到 `/ark/v3/images/generations`。参考图优先使用
Data URL 或公网 URL，多参考图按 OpenAI multipart edits 发送。
