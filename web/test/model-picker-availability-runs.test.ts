import { expect, test } from "bun:test";
import { groupAvailability } from "../src/components/model-picker";
import type { ModelPickerGroup } from "../src/lib/model-picker-groups";
import type { PublicChannelModelAvailability } from "../src/services/api/logical-models";
import type { AiConfig } from "../src/stores/use-config-store";

async function pickerSources() {
    const [component, styles] = await Promise.all([Bun.file(new URL("../src/components/model-picker.tsx", import.meta.url)).text(), Bun.file(new URL("../src/styles/shared/model-picker.css", import.meta.url)).text()]);
    return { component, styles };
}

function availability(runs: Array<{ success: boolean; seq: number }>): PublicChannelModelAvailability {
    return {
        rate24h: 0.5,
        sampleCount24h: runs.length,
        trend7d: [],
        recentResults: runs.map((run) => run.success),
        recentRuns: runs,
        dataState: runs.length >= 10 ? "ready" : runs.length ? "insufficient" : "no_data",
        computedAt: "2026-01-01T00:00:00Z",
    };
}

function configWithAvailability(models: Array<{ channel: string; model: string; availability?: PublicChannelModelAvailability }>): AiConfig {
    const channels = new Map<string, (typeof models)[number][]>();
    for (const item of models) channels.set(item.channel, [...(channels.get(item.channel) || []), item]);
    return {
        models: [],
        channels: [...channels.entries()].map(([id, items]) => ({
            id,
            name: id,
            scope: "system",
            baseUrl: "",
            apiKey: "",
            models: items.map((item) => item.model),
            modelCosts: items.map((item) => ({ model: item.model, channelModelId: `${id}:${item.model}`, displayName: item.model, availability: item.availability })),
        })),
    } as unknown as AiConfig;
}

function groupOf(models: string[]): ModelPickerGroup {
    return {
        key: JSON.stringify(["product", "test"]),
        label: "Test",
        icon: "",
        scope: "平台服务",
        kind: "product",
        models: models.map((model) => ({ key: model, label: model, models: [model] })),
    };
}

test("模型窗口渲染10个状态点的可用性指示条，区分成功、失败与未调用槽位", async () => {
    const { component, styles } = await pickerSources();

    // 状态条固定渲染 10 个点
    expect(component).toContain("model-picker-availability-track");
    expect(component).toContain("Array.from({ length: 10 })");
    expect(component).toContain("model-picker-availability-pill");
    expect(component).toContain("is-success");
    expect(component).toContain("is-failed");
    expect(component).toContain("is-empty");

    // CSS 样式定义了成功绿点、失败红点、未调用灰点
    expect(styles).toContain(".model-picker-availability-track");
    expect(styles).toContain(".model-picker-availability-pill.is-success");
    expect(styles).toContain(".model-picker-availability-pill.is-failed");
    expect(styles).toContain(".model-picker-availability-pill.is-empty");

    // 左侧目录/品牌栏中直接常驻挂载状态条，无需点进二级卡片即可直观感知模型可用性
    expect(component).toContain("<ModelRecentHealthTrack availability={groupAvailability(config, group)} />");
    expect(styles).toContain(".canvas-model-picker-brand-meta");
    expect(styles).toContain(".canvas-model-picker-brand-copy .model-picker-availability-track");
});

test("模型组按全部成员的最新 10 次 create 计算成功率", () => {
    const failed = Array.from({ length: 10 }, (_, index) => ({ success: false, seq: index + 1 }));
    const succeeded = Array.from({ length: 10 }, (_, index) => ({ success: true, seq: index + 11 }));
    const config = configWithAvailability([
        { channel: "ch-a", model: "model-a", availability: availability(failed) },
        { channel: "ch-b", model: "model-b", availability: availability(succeeded) },
    ]);
    const result = groupAvailability(config, groupOf(["ch-a::model-a", "ch-b::model-b"]));
    expect(result?.recentRuns).toEqual(succeeded);
    expect(result?.recentResults).toEqual(Array(10).fill(true));
});

test("模型组交错调用按全局顺序合并并保留最新 10 条", () => {
    const aRuns = [
        { success: false, seq: 1 },
        { success: true, seq: 4 },
        { success: false, seq: 6 },
        { success: true, seq: 8 },
        { success: false, seq: 10 },
        { success: true, seq: 12 },
    ];
    const bRuns = [
        { success: true, seq: 2 },
        { success: false, seq: 3 },
        { success: true, seq: 5 },
        { success: false, seq: 7 },
        { success: true, seq: 9 },
        { success: false, seq: 11 },
    ];
    const config = configWithAvailability([
        { channel: "ch-a", model: "m-a", availability: availability(aRuns) },
        { channel: "ch-b", model: "m-b", availability: availability(bRuns) },
    ]);
    const result = groupAvailability(config, groupOf(["ch-a::m-a", "ch-b::m-b"]));
    expect(result?.recentRuns?.map((run) => run.seq)).toEqual([3, 4, 5, 6, 7, 8, 9, 10, 11, 12]);
    expect(result?.recentResults).toEqual([false, true, true, false, false, true, true, false, false, true]);
});
