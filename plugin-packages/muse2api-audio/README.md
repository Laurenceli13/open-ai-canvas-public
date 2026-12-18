# MUSE2API 音频

MUSE2API v1.6.17 音频生成协议。默认使用异步 `/v1/audio/generations`；另提供同步 OpenAI Speech 兼容协议 `muse2api-audio-speech`。

后端从生成的 `muse2api-audio.yingce-plugin` 包加载，不依赖系统内置 `host:` 适配器。

完整接口见 [docs/interface.md](docs/interface.md)。
