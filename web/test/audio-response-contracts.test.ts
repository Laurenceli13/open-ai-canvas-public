import { afterEach, describe, expect, spyOn, test } from "bun:test";
import axios from "axios";

import { requestAudioGeneration } from "../src/services/api/audio";
import { createModelChannel, defaultConfig, encodeChannelModel } from "../src/stores/use-config-store";

describe("audio response contracts", () => {
    afterEach(() => {
        axios.request.mockRestore();
    });

    test("损坏的 JSON 音频响应不会被包装成音频", async () => {
        const channel = createModelChannel({ id: "audio-contract", name: "Audio", baseUrl: "https://example.com", apiKey: "test-key", interfaceType: "openai-audio", models: ["audio-test"] });
        const model = encodeChannelModel(channel.id, "audio-test");
        const request = spyOn(axios, "request").mockResolvedValue({ data: new Blob(["{"], { type: "application/json" }) } as never);
        await expect(requestAudioGeneration({ ...defaultConfig, channels: [channel], model, audioModel: model }, "测试音频")).rejects.toThrow("音频错误响应格式无效");
        expect(request).toHaveBeenCalledTimes(1);
    });

    test("成功 JSON 和空二进制都不会被当成音频", async () => {
        const channel = createModelChannel({ id: "audio-contract", name: "Audio", baseUrl: "https://example.com", apiKey: "test-key", interfaceType: "openai-audio", models: ["audio-test"] });
        const model = encodeChannelModel(channel.id, "audio-test");
        const request = spyOn(axios, "request").mockResolvedValue({ data: new Blob([JSON.stringify({ code: 0 })], { type: "application/json" }) } as never);
        await expect(requestAudioGeneration({ ...defaultConfig, channels: [channel], model, audioModel: model }, "测试音频")).rejects.toThrow("只返回了 JSON");
        request.mockRestore();

        const emptyRequest = spyOn(axios, "request").mockResolvedValue({ data: new Blob([], { type: "audio/mpeg" }) } as never);
        await expect(requestAudioGeneration({ ...defaultConfig, channels: [channel], model, audioModel: model }, "测试音频")).rejects.toThrow("音频响应为空");
        expect(emptyRequest).toHaveBeenCalledTimes(1);
    });

    test("错误 JSON 即使被标成二进制也不会被当成音频", async () => {
        const channel = createModelChannel({ id: "audio-binary-json", name: "Audio", baseUrl: "https://example.com", apiKey: "test-key", interfaceType: "openai-audio", models: ["audio-test"] });
        const model = encodeChannelModel(channel.id, "audio-test");
        const request = spyOn(axios, "request").mockResolvedValue({ data: new Blob(['{"code":403,"msg":"额度不足"}'], { type: "application/octet-stream" }) } as never);

        await expect(requestAudioGeneration({ ...defaultConfig, channels: [channel], model, audioModel: model }, "测试音频")).rejects.toThrow("额度不足");
        expect(request).toHaveBeenCalledTimes(1);
    });

    test("登录网页即使被标成二进制也不会被当成音频", async () => {
        const channel = createModelChannel({ id: "audio-binary-html", name: "Audio", baseUrl: "https://example.com", apiKey: "test-key", interfaceType: "openai-audio", models: ["audio-test"] });
        const model = encodeChannelModel(channel.id, "audio-test");
        const request = spyOn(axios, "request").mockResolvedValue({ data: new Blob(["<!doctype html><html>login</html>"], { type: "application/octet-stream" }) } as never);

        await expect(requestAudioGeneration({ ...defaultConfig, channels: [channel], model, audioModel: model }, "测试音频")).rejects.toThrow("网页");
        expect(request).toHaveBeenCalledTimes(1);
    });

    test("对象存储 XML 权限错误不会被当成音频", async () => {
        const channel = createModelChannel({ id: "audio-xml-error", name: "Audio", baseUrl: "https://example.com", apiKey: "test-key", interfaceType: "openai-audio", models: ["audio-test"] });
        const model = encodeChannelModel(channel.id, "audio-test");
        const request = spyOn(axios, "request").mockResolvedValue({ data: new Blob(['<?xml version="1.0"?><Error><Code>AccessDenied</Code></Error>'], { type: "application/xml" }) } as never);

        await expect(requestAudioGeneration({ ...defaultConfig, channels: [channel], model, audioModel: model }, "测试音频")).rejects.toThrow("XML 错误");
        expect(request).toHaveBeenCalledTimes(1);
    });

    test("异步任务失败状态优先于 done 标记", async () => {
        const channel = createModelChannel({ id: "async-audio-contract", name: "Async Audio", baseUrl: "https://example.com", apiKey: "test-key", interfaceType: "async-audio", models: ["audio-test"] });
        const model = encodeChannelModel(channel.id, "audio-test");
        const request = spyOn(axios, "request").mockResolvedValueOnce({ data: { id: "task-1", status: "failed", done: true, result_url: "https://cdn.example.test/audio.mp3", message: "上游拒绝" } } as never);
        await expect(requestAudioGeneration({ ...defaultConfig, channels: [channel], model, audioModel: model }, "测试音频")).rejects.toThrow("上游拒绝");
        expect(request).toHaveBeenCalledTimes(1);
    });

    test("MiMo 预置音色通过 Bearer 提交 messages 并解码 WAV", async () => {
        const channel = createModelChannel({
            id: "mimo-contract",
            name: "MiMo",
            baseUrl: "https://api.xiaomimimo.com/v1",
            apiKey: "mimo-key",
            interfaceType: "mimo-audio",
            models: ["mimo-v2.5-tts"],
        });
        const model = encodeChannelModel(channel.id, "mimo-v2.5-tts");
        const wav = Buffer.from("RIFF-mimo").toString("base64");
        const request = spyOn(axios, "request").mockResolvedValue({ data: { choices: [{ message: { audio: { data: wav } } }] } } as never);
        const blob = await requestAudioGeneration({ ...defaultConfig, channels: [channel], model, audioModel: model, audioFormat: "wav", audioVoice: "冰糖", audioInstructions: "用温柔的语气自然地说" }, "(温柔)[轻笑]你好");
        expect(blob.type).toBe("audio/wav");
        expect(await blob.text()).toBe("RIFF-mimo");
        const call = request.mock.calls[0][0] as { url: string; data: Record<string, unknown>; headers: Record<string, string> };
        expect(call.url).toContain("/ai/custom");
        expect(call.headers.authorization).toBe("Bearer mimo-key");
        expect(call.data).toMatchObject({ model: "mimo-v2.5-tts", stream: false, audio: { format: "wav", voice: "冰糖" } });
        expect(call.data.messages).toEqual([
            { role: "user", content: "用温柔的语气自然地说" },
            { role: "assistant", content: "(温柔)[轻笑]你好" },
        ]);
    });

    test("MiMo 音色设计要求描述且不发送 voice，音色复刻提示需要参考音频", async () => {
        const channel = createModelChannel({
            id: "mimo-design",
            name: "MiMo",
            baseUrl: "https://api.xiaomimimo.com/v1",
            apiKey: "mimo-key",
            interfaceType: "mimo-audio",
            models: ["mimo-v2.5-tts-voicedesign", "mimo-v2.5-tts-voiceclone"],
        });
        const designModel = encodeChannelModel(channel.id, "mimo-v2.5-tts-voicedesign");
        const designRequest = spyOn(axios, "request").mockResolvedValue({ data: { choices: [{ message: { audio: { data: Buffer.from("wav").toString("base64") } } }] } } as never);
        await requestAudioGeneration(
            { ...defaultConfig, channels: [channel], model: designModel, audioModel: designModel, audioFormat: "wav", audioVoice: "alloy", audioInstructions: "青年女性，声音清亮温柔，语速偏慢，自然播音风格。" },
            "Yes, I had a sandwich.",
        );
        const designCall = designRequest.mock.calls[0][0] as { data: { audio: Record<string, unknown> } };
        expect(designCall.data.audio).toEqual({ format: "wav" });

        const cloneModel = encodeChannelModel(channel.id, "mimo-v2.5-tts-voiceclone");
        await expect(requestAudioGeneration({ ...defaultConfig, channels: [channel], model: cloneModel, audioModel: cloneModel }, "测试")).rejects.toThrow("参考音频");
    });
});
