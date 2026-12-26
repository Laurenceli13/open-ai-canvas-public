import type { CanvasNodeMetadata } from "@/types/canvas";

export type CanvasAudioVoiceBinding = { characterNodeId: string; audioNodeId: string };

export function normalizeCanvasAudioVoiceBindings(value: unknown): CanvasAudioVoiceBinding[] {
    if (!Array.isArray(value)) return [];
    const characters = new Set<string>();
    return value.flatMap((item): CanvasAudioVoiceBinding[] => {
        if (!item || typeof item !== "object") return [];
        const candidate = item as Record<string, unknown>;
        const characterNodeId = typeof candidate.characterNodeId === "string" ? candidate.characterNodeId.trim() : "";
        const audioNodeId = typeof candidate.audioNodeId === "string" ? candidate.audioNodeId.trim() : "";
        if (!characterNodeId || !audioNodeId || characterNodeId === audioNodeId || characters.has(characterNodeId)) return [];
        characters.add(characterNodeId);
        return [{ characterNodeId, audioNodeId }];
    });
}

export function canvasAudioVoiceBindings(metadata: CanvasNodeMetadata | undefined) {
    return normalizeCanvasAudioVoiceBindings(metadata?.audioVoiceBindings);
}

export function compileCanvasAudioVoiceBindings(prompt: string, bindings: CanvasAudioVoiceBinding[], references: Array<{ nodeId: string; kind: string; title?: string; label: string }>) {
    const blocks = bindings.map((binding) => {
        const character = references.find((reference) => reference.nodeId === binding.characterNodeId && reference.kind === "character");
        const audio = references.find((reference) => reference.nodeId === binding.audioNodeId && reference.kind === "audio");
        if (!character || !audio) throw new Error("角色或参考音频连接已变化，请在音频设置中重新确认对应关系");
        return `【角色音色对应】${character.title || character.label} → @${audio.label}`;
    });
    if (!blocks.length) return prompt;
    const basePrompt = prompt.replace(/\n*【角色音色对应】[^\n]*/g, "").trim();
    return `${basePrompt}\n\n${blocks.join("\n")}`;
}

const EXPLICIT_AUDIO_PREVIEW_MENTION = /@\[(?:node|asset):[^\]]+\]|@(?:图片|视频|音频|文本|角色|绘图)\d+/g;

/** Mirrors the connected-text and voice-binding compilation used by the audio executor for billing preview. */
export function previewCanvasAudioPrompt(prompt: string, references: Array<{ nodeId: string; kind: string; title?: string; label: string; text?: string; active?: boolean }>, bindings: CanvasAudioVoiceBinding[]) {
    const textReferences = references.filter((reference) => reference.active !== false && reference.kind === "text" && String(reference.text || "").trim());
    const hasExplicitMention = new RegExp(EXPLICIT_AUDIO_PREVIEW_MENTION.source, "u").test(prompt);
    const includedText = hasExplicitMention ? textReferences.filter((reference) => prompt.includes(`@[node:${reference.nodeId}]`) || prompt.includes(`@${reference.label}`)) : textReferences;
    const blocks = includedText.map((reference) => (hasExplicitMention ? `【${reference.label}】\n${reference.text}` : String(reference.text)));
    const composed = [prompt.trim(), ...blocks].filter(Boolean).join("\n\n");
    try {
        return compileCanvasAudioVoiceBindings(composed, bindings, references);
    } catch {
        return composed;
    }
}
