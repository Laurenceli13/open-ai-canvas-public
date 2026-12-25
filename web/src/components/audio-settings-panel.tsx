import { useEffect, useId, useRef, useState } from "react";
import { AutoComplete, Button, Input, InputNumber, Radio, Select } from "antd";
import { Mic, Pause, Volume2 } from "lucide-react";
import { ImageSettingsTheme } from "@/components/image-settings-panel";
import {
    audioFormatOptionsForConfig,
    audioVoiceOptionSearchText,
    audioSpeedLabel,
    audioVoiceOptionsForConfig,
    isAliyunCosyVoiceConfig,
    isDoubaoAudioConfig,
    isEvoLinkSeedAudioConfig,
    isEvoLinkQwenAudioConfig,
    isMiniMaxSpeechConfig,
    isMuse2APIAudioConfig,
    isTencentTTSConfig,
    normalizeAudioFormatForConfig,
    normalizeAudioSpeedForConfig,
    normalizeAudioSpeedValue,
    normalizeAudioVoiceForConfig,
    resolveOfficialAudioVoiceSelection,
} from "@/lib/audio-generation";
import type { CanvasTheme } from "@/lib/canvas-theme";
import type { AiConfig } from "@/stores/use-config-store";
import type { CanvasAudioSettingKey } from "@/components/canvas/canvas-audio-settings-popover";
import { canvasReferenceDisplayName, type CanvasResourceReference } from "@/lib/canvas/canvas-resource-references";
import type { CanvasAudioVoiceBinding } from "@/lib/canvas/canvas-audio-voice-bindings";
import { CanvasReferenceAudioPreview } from "@/components/canvas/canvas-reference-audio-preview";
import { findMuseAudioVoice, museAudioVoiceOptionLabel, museAudioVoiceSearchText, type MuseAudioVoiceCatalog } from "@/lib/muse-audio-voices";
import { requestMuseAudioVoiceCatalog } from "@/services/api/audio";
import { audioVoiceCloneProvider } from "@/services/api/audio-voice-clones";
import { AudioVoiceCloneModal } from "@/components/audio-voice-clone-modal";
import { useUserStore } from "@/stores/use-user-store";

type AudioSettingsPanelProps = {
    config: AiConfig & { audioVoiceBindings?: CanvasAudioVoiceBinding[] };
    referenceAudioLabels?: string[];
    references?: CanvasResourceReference[];
    onBindingsChange?: (bindings: CanvasAudioVoiceBinding[]) => void;
    onConfigChange: (key: CanvasAudioSettingKey, value: string) => void;
    theme: CanvasTheme;
    showTitle?: boolean;
    className?: string;
};

export function AudioSettingsPanel({ config, referenceAudioLabels, references = [], onBindingsChange, onConfigChange, theme, showTitle = true, className = "w-[var(--panel-width-compact)] space-y-4" }: AudioSettingsPanelProps) {
    const listId = useId();
    const doubao = isDoubaoAudioConfig(config);
    const evoLinkSeed = isEvoLinkSeedAudioConfig(config);
    const qwenAudio = isEvoLinkQwenAudioConfig(config);
    const miniMax = isMiniMaxSpeechConfig(config);
    const tencentTTS = isTencentTTSConfig(config);
    const aliyunCosyVoice = isAliyunCosyVoiceConfig(config);
    const museAudio = isMuse2APIAudioConfig(config);
    const isAdmin = useUserStore((state) => state.user?.role === "admin");
    const cloneProvider = isAdmin ? audioVoiceCloneProvider(config) : null;
    const [cloneOpen, setCloneOpen] = useState(false);
    const [museVoiceCatalog, setMuseVoiceCatalog] = useState<MuseAudioVoiceCatalog | null>(null);
    const [museVoiceCatalogState, setMuseVoiceCatalogState] = useState<"idle" | "loading" | "ready" | "failed">("idle");

    useEffect(() => {
        if (!museAudio) {
            setMuseVoiceCatalog(null);
            setMuseVoiceCatalogState("idle");
            return;
        }
        let active = true;
        const controller = new AbortController();
        setMuseVoiceCatalog(null);
        setMuseVoiceCatalogState("loading");
        void requestMuseAudioVoiceCatalog(config, { signal: controller.signal })
            .then((catalog) => {
                if (!active) return;
                setMuseVoiceCatalog(catalog);
                setMuseVoiceCatalogState("ready");
            })
            .catch(() => {
                if (active) setMuseVoiceCatalogState("failed");
            });
        return () => {
            active = false;
            controller.abort();
        };
    }, [museAudio, config.apiFormat, config.apiKey, config.audioModel, config.baseUrl, config.channels, config.model]);

    const voice = normalizeAudioVoiceForConfig(config, config.audioVoice);
    const voices = audioVoiceOptionsForConfig(config);
    const currentVoice = voices.some((item) => item.value === voice) ? voices : [{ value: voice, label: voice || "不指定音色" }, ...voices];
    const museVoiceOptions = (museVoiceCatalog?.data || []).map((item) => ({ value: museAudioVoiceOptionLabel(item), label: museAudioVoiceOptionLabel(item), search: museAudioVoiceSearchText(item), voiceId: item.id }));
    const museVoiceItem = museVoiceCatalog?.data.find((item) => item.id === voice || item.officialVoiceId === voice);
    const museVoiceInputValue = museVoiceItem ? museAudioVoiceOptionLabel(museVoiceItem) : voice;
    const museVoiceInputIsOption = museVoiceOptions.some((item) => item.value === museVoiceInputValue);
    const museVoiceStatus = museVoiceCatalogState === "ready" ? `${museVoiceCatalog?.data.length || 0} 个官方音色 · 留空为自由生成` : museVoiceCatalogState === "failed" ? "官方音色暂不可用 · 留空为自由生成" : "正在加载官方音色 · 留空为自由生成";
    const officialVoiceProvider = museAudio || doubao || tencentTTS || aliyunCosyVoice;
    const officialVoiceOptions = museAudio ? museVoiceOptions : audioVoiceOptionsForConfig(config).map((item) => ({ ...item, search: audioVoiceOptionSearchText(item) }));
    const officialVoiceItem = museAudio ? museVoiceOptions.find((item) => item.voiceId === voice || item.value === voice) : officialVoiceOptions.find((item) => item.value === voice);
    const committedOfficialVoiceInput = officialVoiceItem?.label || voice;
    const officialVoiceKey = officialVoiceItem ? `${officialVoiceItem.value}:${officialVoiceItem.label}` : voice;
    const [officialVoiceInput, setOfficialVoiceInput] = useState(committedOfficialVoiceInput);
    useEffect(() => setOfficialVoiceInput(committedOfficialVoiceInput), [officialVoiceKey]);
    const findOfficialVoiceOption = (value: string) => officialVoiceOptions.find((item) => item.value === value || item.label === value);
    const officialVoiceInputIsOption = Boolean(findOfficialVoiceOption(officialVoiceInput));
    const officialVoiceSampleUrl = String((officialVoiceItem as { sampleUrl?: string } | undefined)?.sampleUrl || "");
    const officialVoiceStatus = museAudio ? museVoiceStatus : `${officialVoiceOptions.length} 个官方音色 · 可搜索，也可手动输入音色 ID`;
    const formats = audioFormatOptionsForConfig(config);
    const format = normalizeAudioFormatForConfig(config, config.audioFormat);
    const speed = museAudio ? normalizeAudioSpeedValue(config.audioSpeed) : normalizeAudioSpeedForConfig(config, config.audioSpeed);
    const selectVoice = (value: string) => {
        onConfigChange("audioVoice", value);
        if (!museAudio) return;
        const matched = findMuseAudioVoice(museVoiceCatalog, value);
        if (matched?.language) onConfigChange("audioLanguage", matched.language);
    };
    const selectMuseVoice = (value: string) => {
        const option = museVoiceOptions.find((item) => item.value === value);
        const matched = option ? museVoiceCatalog?.data.find((item) => item.id === option.voiceId) : findMuseAudioVoice(museVoiceCatalog, value);
        onConfigChange("audioVoice", option?.voiceId || value);
        if (matched?.language) onConfigChange("audioLanguage", matched.language);
    };
    const selectOfficialVoice = (value: string, commitManual = false) => {
        const option = findOfficialVoiceOption(value);
        if (museAudio) {
            selectMuseVoice(option?.value || value);
            setOfficialVoiceInput(option?.label || value);
            return;
        }
        if (option) {
            onConfigChange("audioVoice", option.value);
            setOfficialVoiceInput(option.label);
            return;
        }
        if (!commitManual) {
            setOfficialVoiceInput(value);
            return;
        }
        const selection = resolveOfficialAudioVoiceSelection(config, value);
        onConfigChange("audioVoice", selection.voice);
        setOfficialVoiceInput(selection.input);
    };
    const referenceVoice = config.audioMode === "unified_edit" && Boolean(referenceAudioLabels?.length);
    const audioReferences = references.filter((reference) => reference.active && reference.kind === "audio");
    const characterReferences = references.filter((reference) => reference.active && reference.kind === "character");

    return (
        <ImageSettingsTheme theme={theme}>
            <section className={className} style={{ color: theme.node.text }} onPointerDown={(event) => event.stopPropagation()} onMouseDown={(event) => event.stopPropagation()} aria-label="音频生成参数">
                {showTitle ? <h3 className="text-base font-semibold">音频设置</h3> : null}
                <Radio.Group
                    aria-label="音频生成模式"
                    value={config.audioMode === "tts" || config.audioMode === "unified_edit" ? config.audioMode : referenceAudioLabels?.length ? "unified_edit" : "tts"}
                    onChange={(event) => onConfigChange("audioMode", event.target.value)}
                    options={[
                        { label: "朗读", value: "tts" },
                        { label: "配音", value: "unified_edit" },
                    ]}
                />
                {referenceVoice && characterReferences.length && onBindingsChange ? (
                    <fieldset className="space-y-2">
                        <legend className="text-xs" style={{ color: theme.node.muted, fontSize: "var(--fs-caption)", lineHeight: 1.5 }}>
                            角色音色对应 <span className="opacity-70">仅本次生成</span>
                        </legend>
                        {characterReferences.map((character) => {
                            const audioNodeId = config.audioVoiceBindings?.find((binding) => binding.characterNodeId === character.nodeId)?.audioNodeId || "";
                            const boundAudio = audioReferences.find((audio) => audio.nodeId === audioNodeId);
                            return (
                                <div key={character.nodeId} className="grid grid-cols-[minmax(48px,96px)_28px_minmax(0,160px)] items-center gap-2 text-xs">
                                    <span className="truncate" title={character.title}>
                                        {character.title || character.label}
                                    </span>
                                    <div className="flex w-7 items-center justify-center">{boundAudio ? <CanvasReferenceAudioPreview reference={boundAudio} compact buttonOnly /> : null}</div>
                                    <Select
                                        aria-label={`${character.title || character.label}的参考音频`}
                                        size="small"
                                        className="min-w-0 w-full"
                                        value={boundAudio?.nodeId}
                                        placeholder="选择参考音频"
                                        options={audioReferences.map((audio) => ({ value: audio.nodeId, label: canvasReferenceDisplayName(audio) }))}
                                        onChange={(value) => onBindingsChange([...(config.audioVoiceBindings || []).filter((binding) => binding.characterNodeId !== character.nodeId), { characterNodeId: character.nodeId, audioNodeId: value }])}
                                    />
                                    {!boundAudio && audioNodeId ? (
                                        <span role="alert" className="col-span-3 text-xs">
                                            引用已失效，请重新选择参考音频
                                        </span>
                                    ) : null}
                                </div>
                            );
                        })}
                    </fieldset>
                ) : null}
                <fieldset className="space-y-2">
                    <legend className="mb-2 text-xs" style={{ color: theme.node.muted, fontSize: "var(--fs-caption)", lineHeight: 1.5 }}>
                        音色
                    </legend>
                    {referenceVoice ? (
                        <p className="text-xs leading-5" style={{ color: theme.node.muted }}>
                            当前使用参考音色：{referenceAudioLabels!.join("、")}。可用 @音频编号或上方角色对应指定音色；本次不使用音色 ID。
                        </p>
                    ) : evoLinkSeed ? (
                        <p className="text-xs leading-5" style={{ color: theme.node.muted }}>
                            可连接最多 3 段参考音频；不连接时按提示词生成。参考音频将随本次任务发送给 EvoLink，不创建永久音色 ID。
                        </p>
                    ) : officialVoiceProvider ? (
                        <>
                            <AutoComplete
                                aria-label="渠道音色 ID"
                                className="w-full"
                                value={officialVoiceInput}
                                options={officialVoiceOptions}
                                allowClear
                                placeholder={museAudio ? "搜索官方音色，或输入自定义描述" : "搜索官方音色，或输入音色 ID"}
                                popupMatchSelectWidth={false}
                                styles={{
                                    root: { color: theme.node.text },
                                    content: { color: theme.node.text },
                                    input: { color: theme.node.text, WebkitTextFillColor: theme.node.text },
                                    popup: {
                                        root: { width: "min(420px, calc(100vw - 48px))" },
                                        listItem: { whiteSpace: "normal", lineHeight: 1.45 },
                                    },
                                }}
                                filterOption={(input, option) => {
                                    const query = input.trim().toLowerCase();
                                    if (!query || (officialVoiceInputIsOption && query === officialVoiceInput.trim().toLowerCase())) return true;
                                    return String((option as { search?: string } | undefined)?.search || "").includes(query);
                                }}
                                onChange={(value) => selectOfficialVoice(value)}
                                onBlur={() => selectOfficialVoice(officialVoiceInput, true)}
                                onSelect={(value) => {
                                    selectOfficialVoice(value);
                                    window.setTimeout(() => (document.activeElement instanceof HTMLElement ? document.activeElement.blur() : undefined), 0);
                                }}
                            />
                            <p className="text-xs leading-5" style={{ color: theme.node.muted }}>
                                {officialVoiceStatus}
                            </p>
                            <div className="flex items-center justify-between gap-2">
                                <span className="min-w-0 text-xs leading-5" style={{ color: theme.node.muted }}>
                                    {museAudio ? "留空为自由生成" : "支持官方音色、复刻音色和手动 ID"}
                                </span>
                                <div className="flex shrink-0 gap-2">
                                    {officialVoiceSampleUrl ? <OfficialVoiceSampleButton url={officialVoiceSampleUrl} label={officialVoiceItem?.label || "当前音色"} /> : null}
                                    {cloneProvider ? (
                                        <Button size="small" icon={<Mic className="size-3.5" />} onClick={() => setCloneOpen(true)}>
                                            声音克隆
                                        </Button>
                                    ) : null}
                                </div>
                            </div>
                            {doubao && referenceAudioLabels !== undefined ? (
                                <p className="text-xs leading-5" style={{ color: theme.node.muted }}>
                                    {config.audioMode === "unified_edit" ? "请连接参考音频后生成配音。" : "文本朗读使用所选音色；已连接的参考音频不参与本次生成。"}
                                </p>
                            ) : null}
                        </>
                    ) : (
                        <>
                            <Input aria-label="渠道音色 ID" value={qwenAudio ? voice : config.audioVoice || ""} list={listId} placeholder="输入渠道音色 ID" onChange={(event) => selectVoice(event.target.value)} />
                            <datalist id={listId}>
                                {currentVoice.map((item) => (
                                    <option value={item.value} key={item.value}>
                                        {item.label}
                                    </option>
                                ))}
                            </datalist>
                            <Radio.Group aria-label="常用音色" value={voice} onChange={(event) => selectVoice(event.target.value)} options={currentVoice} className="media-option-radios flex flex-wrap gap-2" />
                        </>
                    )}
                </fieldset>
                <fieldset>
                    <legend className="mb-2 text-xs" style={{ color: theme.node.muted, fontSize: "var(--fs-caption)", lineHeight: 1.5 }}>
                        音频格式
                    </legend>
                    <Radio.Group aria-label="音频格式" value={format} options={formats} onChange={(event) => onConfigChange("audioFormat", event.target.value)} className="media-option-radios flex flex-wrap gap-2" />
                </fieldset>
                <fieldset className="space-y-2">
                    <legend className="mb-2 text-xs" style={{ color: theme.node.muted, fontSize: "var(--fs-caption)", lineHeight: 1.5 }}>
                        语速
                    </legend>
                    {referenceVoice ? (
                        <p className="text-xs leading-5" style={{ color: theme.node.muted }}>
                            参考音色模式请在提示词中描述语速和停顿；当前反代不使用语速倍率参数。
                        </p>
                    ) : (
                        <>
                            <Radio.Group aria-label="常用语速" value={speed} options={["0.75", "1", "1.25", "1.5"].map((value) => ({ value, label: audioSpeedLabel(value) }))} onChange={(event) => onConfigChange("audioSpeed", event.target.value)} />
                            <InputNumber
                                aria-label="自定义语速"
                                min={tencentTTS ? 0.6 : miniMax || evoLinkSeed || qwenAudio || aliyunCosyVoice ? 0.5 : 0.25}
                                max={tencentTTS ? 2.5 : miniMax || evoLinkSeed || qwenAudio || aliyunCosyVoice ? 2 : 4}
                                step={0.05}
                                value={Number(speed)}
                                className="w-full"
                                onChange={(value) => {
                                    if (value !== null) onConfigChange("audioSpeed", normalizeAudioSpeedForConfig(config, String(value)));
                                }}
                            />
                            {doubao ? (
                                <p className="text-xs leading-5" style={{ color: theme.node.muted }}>
                                    1x 为正常语速。情绪克制、低声不等于慢速；提示词也不要重复要求放慢或拖长尾音。
                                </p>
                            ) : null}
                        </>
                    )}
                </fieldset>
                {evoLinkSeed ? (
                    <p className="text-xs leading-5" style={{ color: theme.node.muted }}>
                        在画布连接参考音频，提示词写清要说的台词与语气。第 1 段参考音频在提示词中写作 @audio1；未写时影策会自动补上。当前插件仅支持参考音频，不支持参考图片。
                    </p>
                ) : qwenAudio ? (
                    <label className="flex flex-col gap-2 text-xs" style={{ color: theme.node.muted }}>
                        声音指令（可选）
                        <Input.TextArea aria-label="声音指令" rows={3} value={config.audioInstructions || ""} placeholder="例如：用自然、平静的语气说" onChange={(event) => onConfigChange("audioInstructions", event.target.value)} />
                        <span>提示词只写要朗读的文本。可填写系统音色或已有的自定义音色 ID；自定义音色由独立的 Voice Enrollment 接口创建，有效期由 EvoLink 控制。</span>
                    </label>
                ) : tencentTTS ? (
                    <p className="text-xs leading-5" style={{ color: theme.node.muted }}>
                        腾讯云官方 TTS 使用 SecretId/SecretKey 鉴权；在音色栏选择或输入官方数字音色 ID。单次最多中文 150 字或英文 500 字母，支持 MP3、WAV。
                    </p>
                ) : aliyunCosyVoice ? (
                    <p className="text-xs leading-5" style={{ color: theme.node.muted }}>
                        阿里云 CosyVoice 使用百炼 API Key 和 WebSocket 双向流；请在渠道请求头配置 X-DashScope-WorkSpace（业务空间 ID），支持北京与新加坡地域和 MP3、WAV。
                    </p>
                ) : doubao ? (
                    <details className="space-y-2 text-xs" style={{ color: theme.node.muted }}>
                        <summary className="cursor-pointer">豆包提示词写法</summary>
                        <p className="leading-5">在节点的提示词输入框中写声音要求和台词，不是在这里填写。以下为写法建议，效果需试听确认。</p>
                        <p className="leading-5">建议结构：说话方式 + 情绪与节奏 + 要说的原文。默认自然语速、停顿简短，避免堆叠“缓慢、舒缓、娓娓道来”等要求。</p>
                        <p className="leading-5">例如：用自然、亲切的语气说，正常语速，句间短暂停顿，不拖尾音。只说：“大家好，欢迎来到影策工作台。”</p>
                        <p className="leading-5">参考音频：连接素材后使用 @Audio1、@Audio2、@Audio3，编号与参考顺序对应。例如：参考 @Audio1 的音色，以正常语速说：“我们出发吧。”</p>
                        <p className="leading-5">参考图片：最多连接 1 张图片，写清要说的台词；不要与参考音频混用。</p>
                        <p className="leading-5">当前豆包协议没有独立发送声音指令、语言和方言参数；这些要求写入节点提示词，不保证每项都能精确执行。</p>
                    </details>
                ) : miniMax ? (
                    <p className="text-xs leading-5" style={{ color: theme.node.muted }}>
                        MiniMax 按输入文本与音色 ID 合成语音；如需复刻音色，可在音色栏填写账号已有的复刻音色 ID。
                    </p>
                ) : (
                    <label className="flex flex-col gap-2 text-xs" style={{ color: theme.node.muted }}>
                        声音指令
                        <Input.TextArea aria-label="声音指令" rows={3} value={config.audioInstructions || ""} placeholder="例如：自然、温暖的旁白" onChange={(event) => onConfigChange("audioInstructions", event.target.value)} />
                    </label>
                )}
            </section>
            {cloneProvider ? (
                <AudioVoiceCloneModal
                    open={cloneOpen}
                    provider={cloneProvider}
                    config={config}
                    onClose={() => setCloneOpen(false)}
                    onCreated={(value) => {
                        onConfigChange("audioVoice", value);
                        setCloneOpen(false);
                    }}
                />
            ) : null}
        </ImageSettingsTheme>
    );
}

function OfficialVoiceSampleButton({ url, label }: { url: string; label: string }) {
    const audioRef = useRef<HTMLAudioElement | null>(null);
    const [playing, setPlaying] = useState(false);

    useEffect(() => {
        audioRef.current?.pause();
        audioRef.current = null;
        setPlaying(false);
        return () => audioRef.current?.pause();
    }, [url]);

    const toggle = async () => {
        if (playing) {
            audioRef.current?.pause();
            setPlaying(false);
            return;
        }
        const audio = audioRef.current || new Audio(url);
        audioRef.current = audio;
        audio.onended = () => setPlaying(false);
        try {
            await audio.play();
            setPlaying(true);
        } catch {
            setPlaying(false);
        }
    };

    return (
        <Button size="small" icon={playing ? <Pause className="size-3.5" /> : <Volume2 className="size-3.5" />} aria-label={`${playing ? "停止" : "试听"} ${label}`} onClick={() => void toggle()}>
            {playing ? "停止" : "试听"}
        </Button>
    );
}
