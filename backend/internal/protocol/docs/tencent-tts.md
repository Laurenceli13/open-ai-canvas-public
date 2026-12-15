# 腾讯云 TTS

## 接口

腾讯云语音合成协议调用腾讯云 `TextToVoice` 接口，使用 TC3-HMAC-SHA256 签名。请求以 `POST /` 发送到 `https://tts.tencentcloudapi.com`，并在请求头中声明 `X-TC-Action: TextToVoice`、`X-TC-Version: 2019-08-23` 和地域 `X-TC-Region`。请求体使用 `Text`、`SessionId`、`VoiceType`、`Speed`、`Codec` 等字段。

{{OPERATIONS}}

## 模型

当前模型标识为 `tencent-tts`。它表示腾讯云官方 `TextToVoice` 同步语音合成接口，不表示某个固定的音色或资源包。模型路由、渠道和价格由管理后台配置；执行时不会根据模型名猜测音色或价格。

## 参数

{{PARAMETERS}}

中文文本单次最多 150 字，英文文本最多 500 字母。音色参数使用腾讯云数字 `VoiceType`，例如 `101001`；格式支持 `mp3` 和 `wav`。语速使用腾讯云官方 `Speed` 分段曲线，输入倍率范围为 0.6-2.5。

## 官方

官方文档：[腾讯云语音合成 TextToVoice](https://cloud.tencent.com/document/product/1073/37995)。

鉴权字段为 SecretId（`apiKey`）和 SecretKey（`secretKey`）。响应读取 `Response.Audio` 的 Base64 音频；`Response.Error` 中的错误码和错误信息会保留为失败原因。请求不会把 SecretKey 发送给浏览器。

{{CONTRACT}}
