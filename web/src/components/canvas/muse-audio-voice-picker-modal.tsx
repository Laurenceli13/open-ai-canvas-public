import { useDeferredValue, useEffect, useMemo, useRef, useState } from "react";
import { App, Button, Input, Pagination, Segmented, Select } from "antd";
import { Check, Copy, LibraryBig, Pause, RotateCcw, Search, Volume2 } from "lucide-react";

import { AppModal } from "@/components/ui/product/app-modal";
import { useCopyText } from "@/hooks/use-copy-text";
import type { CanvasTheme } from "@/lib/canvas-theme";
import { findMuseCanvasPickSample } from "@/lib/muse-canvas-pick-samples";
import rawVoicePack from "@/lib/muse-audio-voices-486-v4.json";
import rawStarterPack from "@/lib/muse-audio-voices-starter-37-v2.json";
import { filterMuseVoicePack, museVoiceSampleUrl, normalizeMuseVoicePack, type MuseVoicePackFilter, type MuseVoiceSample, type MuseVoicePackVoice } from "@/lib/muse-voice-pack";

const PAGE_SIZE = 36;
const VOICE_PACK = normalizeMuseVoicePack(rawVoicePack, rawStarterPack);

type QuickUse = "" | "首选" | "画布精选" | "chinese" | "短剧角色" | "口播讲解" | "直播带货";

type MuseAudioVoicePickerModalProps = {
    open: boolean;
    value?: string;
    theme: CanvasTheme;
    onClose: () => void;
    onSelect: (voiceId: string) => void;
};

function sampleKey(voice: MuseVoicePackVoice, sample: MuseVoiceSample) {
    return `${voice.id}:${sample.file}`;
}

function sampleLabel(voice: MuseVoicePackVoice, sample: MuseVoiceSample) {
    if (sample.kind === "canvas_pick") return "画布精选试听";
    if (sample.kind === "short") return "短版试听";
    return voice.samples.length > 1 ? (voice.canvasPick ? "扩展试听" : "完整试听") : `${voice.name} 试听`;
}

function sampleButtonText(voice: MuseVoicePackVoice, sample: MuseVoiceSample) {
    if (sample.kind === "canvas_pick") return "画布精选";
    if (sample.kind === "short") return "短版";
    if (voice.samples.length > 1) return voice.canvasPick ? "扩展" : "完整";
    return "试听";
}

export function MuseAudioVoicePickerModal({ open, value = "", theme, onClose, onSelect }: MuseAudioVoicePickerModalProps) {
    const { message } = App.useApp();
    const copyText = useCopyText();
    const [query, setQuery] = useState("");
    const deferredQuery = useDeferredValue(query);
    const [quickUse, setQuickUse] = useState<QuickUse>("");
    const [gender, setGender] = useState("");
    const [accent, setAccent] = useState("");
    const [category, setCategory] = useState("");
    const [page, setPage] = useState(1);
    const [playingSample, setPlayingSample] = useState("");
    const audioRef = useRef<HTMLAudioElement | null>(null);

    useEffect(
        () => () => {
            audioRef.current?.pause();
            audioRef.current = null;
        },
        [],
    );

    const accentOptions = useMemo(
        () =>
            Array.from(new Map(VOICE_PACK.voices.filter((voice) => voice.accent).map((voice) => [voice.accent, voice.accentLabel || voice.accent])).entries())
                .map(([optionValue, label]) => ({ value: optionValue, label }))
                .sort((left, right) => left.label.localeCompare(right.label, "zh-CN")),
        [],
    );
    const categoryOptions = useMemo(
        () =>
            Array.from(new Map(VOICE_PACK.voices.filter((voice) => voice.category).map((voice) => [voice.category, voice.categoryLabel || voice.category])).entries())
                .map(([optionValue, label]) => ({ value: optionValue, label }))
                .sort((left, right) => left.label.localeCompare(right.label, "zh-CN")),
        [],
    );
    const quickOptions = useMemo<Array<{ value: QuickUse; label: string }>>(
        () => [
            { value: "", label: `全部 ${VOICE_PACK.voices.length}` },
            { value: "首选", label: `首选 ${VOICE_PACK.starterCount}` },
            { value: "画布精选", label: `画布精选 ${VOICE_PACK.canvasPickCount}` },
            { value: "chinese", label: `中文专属 ${VOICE_PACK.voices.filter((voice) => voice.chinese).length}` },
            { value: "短剧角色", label: "短剧角色" },
            { value: "口播讲解", label: "口播讲解" },
            { value: "直播带货", label: "直播带货" },
        ],
        [],
    );
    const filter = useMemo<MuseVoicePackFilter>(
        () => ({
            query: deferredQuery.trim(),
            use: quickUse,
            gender,
            accent,
            category,
        }),
        [accent, category, deferredQuery, gender, quickUse],
    );
    const filteredVoices = useMemo(() => filterMuseVoicePack(VOICE_PACK.voices, filter), [filter]);
    const pageCount = Math.max(1, Math.ceil(filteredVoices.length / PAGE_SIZE));
    const currentPage = Math.min(page, pageCount);
    const visibleVoices = filteredVoices.slice((currentPage - 1) * PAGE_SIZE, currentPage * PAGE_SIZE);
    const filtered = Boolean(query.trim() || quickUse || gender || accent || category);
    const duplicateCount = VOICE_PACK.duplicateCount;
    const selectedVoiceId = findMuseCanvasPickSample(value)?.officialVoiceId || value.trim();

    const stopSample = () => {
        audioRef.current?.pause();
        audioRef.current = null;
        setPlayingSample("");
    };
    const resetView = () => {
        stopSample();
        setPage(1);
    };
    const resetFilters = () => {
        resetView();
        setQuery("");
        setQuickUse("");
        setGender("");
        setAccent("");
        setCategory("");
    };
    const toggleSample = (voice: MuseVoicePackVoice, sample: MuseVoiceSample) => {
        const key = sampleKey(voice, sample);
        if (playingSample === key) {
            stopSample();
            return;
        }
        audioRef.current?.pause();
        const audio = new Audio();
        audio.preload = "none";
        audio.src = museVoiceSampleUrl(sample.file);
        audio.onended = () => {
            if (audioRef.current !== audio) return;
            audioRef.current = null;
            setPlayingSample("");
        };
        audio.onerror = () => {
            if (audioRef.current !== audio) return;
            audioRef.current = null;
            setPlayingSample("");
            message.error("音色试听加载失败，请稍后重试");
        };
        audioRef.current = audio;
        setPlayingSample(key);
        void audio.play().catch(() => {
            if (audioRef.current !== audio) return;
            audioRef.current = null;
            setPlayingSample("");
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
        <AppModal open={open} title="Muse 音色挑选" width="min(980px, calc(100vw - 24px))" centered footer={null} destroyOnHidden onCancel={onClose} styles={{ body: { color: theme.node.text } }}>
            <div className="space-y-3" style={{ color: theme.node.text }} data-canvas-no-zoom data-canvas-wheel-scroll onPointerDown={(event) => event.stopPropagation()} onMouseDown={(event) => event.stopPropagation()}>
                <div className="flex flex-wrap items-center justify-between gap-2">
                    <Input
                        allowClear
                        className="min-w-[220px] flex-1"
                        aria-label="搜索 Muse 音色"
                        prefix={<Search className="size-4" />}
                        value={query}
                        placeholder="搜索中文名、英文名、ID、口音、语言或使用场景"
                        onChange={(event) => {
                            resetView();
                            setQuery(event.target.value);
                        }}
                    />
                    <span className="text-xs" style={{ color: theme.node.muted }}>
                        {filtered ? `筛选到 ${filteredVoices.length} 个` : `${VOICE_PACK.voices.length} 个可用音色`}
                    </span>
                </div>

                <div className="overflow-x-auto pb-0.5">
                    <Segmented<QuickUse>
                        value={quickUse}
                        options={quickOptions}
                        onChange={(next) => {
                            resetView();
                            setQuickUse(next);
                        }}
                    />
                </div>

                <div className="grid grid-cols-2 gap-2 sm:grid-cols-4">
                    <Select
                        allowClear
                        showSearch
                        optionFilterProp="label"
                        aria-label="按性别筛选音色"
                        value={gender || undefined}
                        placeholder="性别"
                        options={[
                            { value: "F", label: "女声" },
                            { value: "M", label: "男声" },
                            { value: "N", label: "中性" },
                        ]}
                        onChange={(next) => {
                            resetView();
                            setGender(next || "");
                        }}
                    />
                    <Select
                        allowClear
                        showSearch
                        optionFilterProp="label"
                        aria-label="按口音筛选音色"
                        value={accent || undefined}
                        placeholder="口音 / 语言"
                        options={accentOptions}
                        onChange={(next) => {
                            resetView();
                            setAccent(next || "");
                        }}
                    />
                    <Select
                        allowClear
                        showSearch
                        optionFilterProp="label"
                        aria-label="按角色风格筛选音色"
                        value={category || undefined}
                        placeholder="角色 / 风格"
                        options={categoryOptions}
                        onChange={(next) => {
                            resetView();
                            setCategory(next || "");
                        }}
                    />
                    <Button icon={<RotateCcw className="size-3.5" />} disabled={!filtered} onClick={resetFilters}>
                        清除筛选
                    </Button>
                </div>

                <div className="flex flex-wrap items-center justify-between gap-x-3 gap-y-1 text-xs" style={{ color: theme.node.muted }}>
                    <span>
                        源包 {VOICE_PACK.sourceCount} 条{duplicateText(duplicateCount)}；首选 {VOICE_PACK.starterCount} 个，画布精选 {VOICE_PACK.canvasPickCount} 个均保留独立试听
                    </span>
                    <span>留空仍可自由生成；点击“使用此音色”会直接写入当前音频节点</span>
                </div>

                <div className="grid max-h-[54vh] grid-cols-1 gap-2 overflow-y-auto pr-1 xl:grid-cols-2" aria-busy={deferredQuery !== query}>
                    {visibleVoices.map((voice) => {
                        const selected = selectedVoiceId === voice.id;
                        const displayName = voice.nameZh || voice.name;
                        const meta = [voice.nameZh ? voice.name : "", voice.languageLabel || voice.accentLabel, voice.toneLabel, voice.categoryLabel].filter(Boolean).join(" · ") || voice.description;
                        return (
                            <article key={voice.id} className="rounded-lg border p-3" style={cardStyle(selected)}>
                                <div className="flex items-start justify-between gap-2">
                                    <div className="min-w-0">
                                        <div className="flex min-w-0 items-center gap-2">
                                            <h3 className="m-0 truncate text-sm font-semibold" title={`${displayName}${voice.nameZh ? ` / ${voice.name}` : ""}`}>
                                                {displayName}
                                            </h3>
                                            {voice.starter ? (
                                                <span className="shrink-0 rounded border px-1.5 py-0.5 text-[11px]" style={chipStyle}>
                                                    首选
                                                </span>
                                            ) : null}
                                            {voice.canvasPick ? (
                                                <span className="shrink-0 rounded border px-1.5 py-0.5 text-[11px]" style={chipStyle}>
                                                    画布精选
                                                </span>
                                            ) : null}
                                            {voice.chinese ? (
                                                <span className="shrink-0 rounded border px-1.5 py-0.5 text-[11px]" style={chipStyle}>
                                                    中文专属
                                                </span>
                                            ) : null}
                                        </div>
                                        <p className="m-0 mt-1 truncate text-xs" style={{ color: theme.node.muted }} title={meta}>
                                            {meta}
                                        </p>
                                    </div>
                                    <span className="shrink-0 text-xs" style={{ color: theme.node.muted }}>
                                        {voice.genderLabel}
                                    </span>
                                </div>

                                <div className="mt-2 flex flex-wrap gap-1.5">
                                    {voice.uses
                                        .filter((use) => use !== "画布精选")
                                        .map((use) => (
                                            <span key={use} className="rounded border px-1.5 py-0.5 text-[11px]" style={chipStyle}>
                                                {use}
                                            </span>
                                        ))}
                                    {voice.archetype && voice.archetype !== voice.categoryLabel ? (
                                        <span className="rounded border px-1.5 py-0.5 text-[11px]" style={chipStyle}>
                                            {voice.archetype}
                                        </span>
                                    ) : null}
                                </div>

                                <div className="mt-2 flex items-center gap-1.5 rounded border px-2 py-1.5" style={{ borderColor: theme.node.stroke }}>
                                    <code className="min-w-0 flex-1 truncate text-[11px]" title={voice.id}>
                                        {voice.id}
                                    </code>
                                    <Button type="text" size="small" aria-label={`复制 ${displayName} 的音色 ID`} icon={<Copy className="size-3.5" />} onClick={() => copyText(voice.id, "音色 ID 已复制")} />
                                </div>

                                <div className="mt-3 flex flex-wrap items-center justify-between gap-2">
                                    <div className="flex flex-wrap items-center gap-1.5">
                                        {voice.samples.map((sample) => {
                                            const playing = playingSample === sampleKey(voice, sample);
                                            return (
                                                <Button
                                                    key={sample.file}
                                                    size="small"
                                                    aria-label={`${playing ? "停止" : "试听"} ${sampleLabel(voice, sample)}`}
                                                    icon={playing ? <Pause className="size-3.5" /> : <Volume2 className="size-3.5" />}
                                                    onClick={() => toggleSample(voice, sample)}
                                                >
                                                    {sampleButtonText(voice, sample)}
                                                </Button>
                                            );
                                        })}
                                    </div>
                                    <Button size="small" type={selected ? "default" : "primary"} disabled={selected} icon={selected ? <Check className="size-3.5" /> : undefined} onClick={() => onSelect(voice.id)}>
                                        {selected ? "当前使用" : "使用此音色"}
                                    </Button>
                                </div>
                            </article>
                        );
                    })}
                </div>

                {!visibleVoices.length ? (
                    <div className="grid place-items-center gap-2 py-10 text-center">
                        <LibraryBig className="size-8" style={{ color: theme.node.faint }} />
                        <p className="m-0 text-sm" style={{ color: theme.node.muted }}>
                            没有符合筛选条件的 Muse 音色
                        </p>
                        {filtered ? (
                            <Button size="small" onClick={resetFilters}>
                                清除筛选
                            </Button>
                        ) : null}
                    </div>
                ) : null}

                <div className="flex flex-wrap items-center justify-between gap-2">
                    <span className="text-xs" style={{ color: theme.node.muted }}>
                        第 {currentPage} / {pageCount} 页
                    </span>
                    <Pagination
                        size="small"
                        current={currentPage}
                        pageSize={PAGE_SIZE}
                        total={filteredVoices.length}
                        showSizeChanger={false}
                        showLessItems
                        onChange={(next) => {
                            resetView();
                            setPage(next);
                        }}
                    />
                </div>
            </div>
        </AppModal>
    );
}

function duplicateText(count: number) {
    return count > 0 ? `，合并 ${count} 个重复 ID` : "";
}
