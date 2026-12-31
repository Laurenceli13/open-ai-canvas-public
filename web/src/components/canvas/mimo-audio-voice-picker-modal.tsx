import { useEffect, useMemo, useRef, useState } from "react";
import { App, Button, Input, Select } from "antd";
import { Check, Copy, LibraryBig, Pause, RotateCcw, Search, Volume2 } from "lucide-react";

import { AppModal } from "@/components/ui/product/app-modal";
import { useCopyText } from "@/hooks/use-copy-text";
import type { CanvasTheme } from "@/lib/canvas-theme";
import { filterMiMoAudioVoices, findMiMoAudioVoice, MIMO_AUDIO_VOICES, MIMO_DEFAULT_AUDIO_VOICE, mimoAudioVoiceSampleUrl, type MiMoAudioVoice } from "@/lib/mimo-audio-voices";

type MiMoAudioVoicePickerModalProps = {
    open: boolean;
    value?: string;
    theme: CanvasTheme;
    onClose: () => void;
    onSelect: (voiceId: string) => void;
};

export function MiMoAudioVoicePickerModal({ open, value = "", theme, onClose, onSelect }: MiMoAudioVoicePickerModalProps) {
    const { message } = App.useApp();
    const copyText = useCopyText();
    const [query, setQuery] = useState("");
    const [language, setLanguage] = useState("");
    const [gender, setGender] = useState("");
    const [playingVoiceId, setPlayingVoiceId] = useState("");
    const audioRef = useRef<HTMLAudioElement | null>(null);

    useEffect(
        () => () => {
            audioRef.current?.pause();
            audioRef.current = null;
        },
        [],
    );

    const filteredVoices = useMemo(() => filterMiMoAudioVoices({ query: query.trim(), language, gender }), [gender, language, query]);
    const filtered = Boolean(query.trim() || language || gender);
    const selectedVoiceId = findMiMoAudioVoice(value)?.voiceId || value.trim();

    const stopSample = () => {
        audioRef.current?.pause();
        audioRef.current = null;
        setPlayingVoiceId("");
    };
    const resetFilters = () => {
        stopSample();
        setQuery("");
        setLanguage("");
        setGender("");
    };
    const toggleSample = (voice: MiMoAudioVoice) => {
        if (playingVoiceId === voice.voiceId) {
            stopSample();
            return;
        }
        audioRef.current?.pause();
        const audio = new Audio();
        audio.preload = "none";
        audio.src = mimoAudioVoiceSampleUrl(voice.voiceId);
        audio.onended = () => {
            if (audioRef.current !== audio) return;
            audioRef.current = null;
            setPlayingVoiceId("");
        };
        audio.onerror = () => {
            if (audioRef.current !== audio) return;
            audioRef.current = null;
            setPlayingVoiceId("");
            message.error("音色试听加载失败，请稍后重试");
        };
        audioRef.current = audio;
        setPlayingVoiceId(voice.voiceId);
        void audio.play().catch(() => {
            if (audioRef.current !== audio) return;
            audioRef.current = null;
            setPlayingVoiceId("");
            message.error("音色试听播放失败，请稍后重试");
        });
    };

    const cardStyle = (selected: boolean) => ({
        borderColor: selected ? theme.node.activeStroke : theme.node.stroke,
        background: selected ? theme.accent.primarySoft : theme.node.fill,
        color: theme.node.text,
    });
    const chipStyle = { borderColor: theme.node.stroke, color: theme.node.muted };

    return (
        <AppModal open={open} title="MiMo 音色挑选" width="min(900px, calc(100vw - 24px))" centered footer={null} destroyOnHidden onCancel={onClose} styles={{ body: { color: theme.node.text } }}>
            <div className="space-y-3" style={{ color: theme.node.text }} data-canvas-no-zoom data-canvas-wheel-scroll onPointerDown={(event) => event.stopPropagation()} onMouseDown={(event) => event.stopPropagation()}>
                <div className="flex flex-wrap items-center justify-between gap-2">
                    <Input
                        allowClear
                        className="min-w-[220px] flex-1"
                        aria-label="搜索 MiMo 音色"
                        prefix={<Search className="size-4" />}
                        value={query}
                        placeholder="搜索中文名、英文名、音色 ID、语言或性别"
                        onChange={(event) => {
                            stopSample();
                            setQuery(event.target.value);
                        }}
                    />
                    <span className="rounded border px-2 py-0.5 text-xs" style={chipStyle}>
                        限时免费
                    </span>
                    <span className="text-xs" style={{ color: theme.node.muted }}>
                        {filtered ? `筛选到 ${filteredVoices.length} 个` : `${MIMO_AUDIO_VOICES.length} 个官方预置音色`}
                    </span>
                </div>

                <div className="grid grid-cols-2 gap-2 sm:grid-cols-3">
                    <Select
                        allowClear
                        aria-label="按语言筛选 MiMo 音色"
                        value={language || undefined}
                        placeholder="语言"
                        options={[
                            { value: "中文", label: "中文" },
                            { value: "英文", label: "英文" },
                        ]}
                        onChange={(next) => {
                            stopSample();
                            setLanguage(next || "");
                        }}
                    />
                    <Select
                        allowClear
                        aria-label="按性别筛选 MiMo 音色"
                        value={gender || undefined}
                        placeholder="性别"
                        options={[
                            { value: "F", label: "女声" },
                            { value: "M", label: "男声" },
                            { value: "N", label: "中性" },
                        ]}
                        onChange={(next) => {
                            stopSample();
                            setGender(next || "");
                        }}
                    />
                    <Button icon={<RotateCcw className="size-3.5" />} disabled={!filtered} onClick={resetFilters}>
                        清除筛选
                    </Button>
                </div>

                <p className="m-0 text-xs leading-5" style={{ color: theme.node.muted }}>
                    小米 MiMo-V2.5-TTS 官方预置音色，试听来自本次音色包；选择后会把官方 Voice ID 写入当前音频节点。
                </p>

                <div className="grid max-h-[54vh] grid-cols-1 gap-2 overflow-y-auto pr-1 md:grid-cols-2">
                    {filteredVoices.map((voice) => {
                        const selected = selectedVoiceId === voice.voiceId;
                        const playing = playingVoiceId === voice.voiceId;
                        const displayName = voice.nameZh || voice.name;
                        return (
                            <article key={voice.voiceId} className="rounded-lg border p-3" style={cardStyle(selected)}>
                                <div className="flex items-start justify-between gap-2">
                                    <div className="min-w-0">
                                        <div className="flex min-w-0 items-center gap-2">
                                            <h3 className="m-0 truncate text-sm font-semibold" title={`${displayName}${voice.nameZh !== voice.name ? ` / ${voice.name}` : ""}`}>
                                                {displayName}
                                            </h3>
                                            {voice.voiceId === MIMO_DEFAULT_AUDIO_VOICE ? (
                                                <span className="shrink-0 rounded border px-1.5 py-0.5 text-[11px]" style={chipStyle}>
                                                    默认
                                                </span>
                                            ) : null}
                                        </div>
                                        <p className="m-0 mt-1 text-xs" style={{ color: theme.node.muted }}>
                                            {[voice.language, voice.genderLabel, voice.description].filter(Boolean).join(" · ")}
                                        </p>
                                    </div>
                                    <span className="shrink-0 rounded border px-1.5 py-0.5 text-[11px]" style={chipStyle}>
                                        {voice.language}
                                    </span>
                                </div>

                                <div className="mt-2 flex items-center gap-1.5 rounded border px-2 py-1.5" style={{ borderColor: theme.node.stroke }}>
                                    <code className="min-w-0 flex-1 truncate text-[11px]" title={voice.voiceId}>
                                        {voice.voiceId}
                                    </code>
                                    <Button type="text" size="small" aria-label={`复制 ${displayName} 的音色 ID`} icon={<Copy className="size-3.5" />} onClick={() => copyText(voice.voiceId, "音色 ID 已复制")} />
                                </div>

                                <div className="mt-3 flex flex-wrap items-center justify-between gap-2">
                                    <Button size="small" aria-label={`${playing ? "停止" : "试听"} ${displayName}`} icon={playing ? <Pause className="size-3.5" /> : <Volume2 className="size-3.5" />} onClick={() => toggleSample(voice)}>
                                        {playing ? "停止" : "试听"}
                                    </Button>
                                    <Button size="small" type={selected ? "default" : "primary"} disabled={selected} icon={selected ? <Check className="size-3.5" /> : undefined} onClick={() => onSelect(voice.voiceId)}>
                                        {selected ? "当前使用" : "使用此音色"}
                                    </Button>
                                </div>
                            </article>
                        );
                    })}
                </div>

                {!filteredVoices.length ? (
                    <div className="grid place-items-center gap-2 py-10 text-center">
                        <LibraryBig className="size-8" style={{ color: theme.node.faint }} />
                        <p className="m-0 text-sm" style={{ color: theme.node.muted }}>
                            没有符合筛选条件的 MiMo 音色
                        </p>
                        <Button size="small" onClick={resetFilters}>
                            清除筛选
                        </Button>
                    </div>
                ) : null}
            </div>
        </AppModal>
    );
}
