import { useEffect, useId, useMemo, useRef, useState, type ReactNode } from "react";
import { AutoComplete, Input, InputNumber, Select, type RefSelectProps } from "antd";
import { ImageSettingsTheme } from "@/components/image-settings-panel";
import {
    audioFormatOptionsForConfig,
    audioSpeedLabel,
    audioVoiceOptionsForConfig,
    isAliyunCosyVoiceConfig,
    isDoubaoAudioConfig,
    isEvoLinkSeedAudioConfig,
    isEvoLinkQwenAudioConfig,
    isMiniMaxSpeechConfig,
    isMuse2APIAudioConfig,
    isMuse2APIAsyncAudioConfig,
    isTencentTTSConfig,
    museAudioModeOptions,
    normalizeAudioFormatForConfig,
    normalizeAudioSpeedForConfig,
    normalizeAudioVoiceForConfig,
    normalizeMuseAudioDuration,
    normalizeMuseAudioMode,
    normalizeMuseAudioSpeed,
    normalizeMuseAudioTimeout,
    normalizeMuseAudioVoice,
} from "@/lib/audio-generation";
import type { CanvasTheme } from "@/lib/canvas-theme";
import type { AiConfig } from "@/stores/use-config-store";
import type { CanvasAudioSettingKey } from "@/components/canvas/canvas-audio-settings-popover";
import { canvasReferenceDisplayName, type CanvasResourceReference } from "@/lib/canvas/canvas-resource-references";
import type { CanvasAudioVoiceBinding } from "@/lib/canvas/canvas-audio-voice-bindings";
import { CanvasReferenceAudioPreview } from "@/components/canvas/canvas-reference-audio-preview";
import { findMuseAudioVoice, museAudioVoiceOptionLabel, museAudioVoiceSearchText, type MuseAudioVoiceCatalog } from "@/lib/muse-audio-voices";
import { requestMuseAudioVoiceCatalog } from "@/services/api/audio";
import { resolveModelRequestConfig } from "@/stores/use-config-store";

const MUSE_FREE_VOICE_OPTION = "__muse_free_voice__";
const NOTE_CLASS = "text-[var(--fs-label)] leading-4";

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

export function AudioSettingsPanel({ config, referenceAudioLabels, references = [], onBindingsChange, onConfigChange, theme, showTitle = true, className = "w-[304px] space-y-3" }: AudioSettingsPanelProps) {
    const listId = useId();
    const doubao = isDoubaoAudioConfig(config);
    const evoLinkSeed = isEvoLinkSeedAudioConfig(config);
    const qwenAudio = isEvoLinkQwenAudioConfig(config);
    const miniMax = isMiniMaxSpeechConfig(config);
    const tencentTTS = isTencentTTSConfig(config);
    const aliyunCosyVoice = isAliyunCosyVoiceConfig(config);
    const museAudio = isMuse2APIAudioConfig(config);
    const voice = normalizeAudioVoiceForConfig(config, config.audioVoice);
    const voices = audioVoiceOptionsForConfig(config);
    const currentVoice = voices.some((item) => item.value === voice) ? voices : [{ value: voice, label: voice || "不指定音色" }, ...voices];
    const formats = audioFormatOptionsForConfig(config);
    const format = normalizeAudioFormatForConfig(config, config.audioFormat);
    const speed = normalizeAudioSpeedForConfig(config, config.audioSpeed);
    const selectVoice = (value: string) => onConfigChange("audioVoice", value);
    const referenceVoice = config.audioMode === "unified_edit" && Boolean(referenceAudioLabels?.length);
    const audioReferences = references.filter((reference) => reference.active && reference.kind === "audio");
    const characterReferences = references.filter((reference) => reference.active && reference.kind === "character");
    const activeAudioMode = config.audioMode === "tts" || config.audioMode === "unified_edit" ? config.audioMode : referenceAudioLabels?.length ? "unified_edit" : "tts";

    if (museAudio) {
        return (
            <ImageSettingsTheme theme={theme}>
                <section className={className} style={{ color: theme.node.text }} onPointerDown={(event) => event.stopPropagation()} onMouseDown={(event) => event.stopPropagation()} aria-label="MUSE2API 音频生成参数">
                    {showTitle ? <div className="text-sm font-semibold">音频设置</div> : null}
                    <MuseAudioSettings config={config} asyncMode={isMuse2APIAsyncAudioConfig(config)} onConfigChange={onConfigChange} theme={theme} />
                </section>
            </ImageSettingsTheme>
        );
    }

    return (
        <ImageSettingsTheme theme={theme}>
            <section className={className} style={{ color: theme.node.text }} onPointerDown={(event) => event.stopPropagation()} onMouseDown={(event) => event.stopPropagation()} aria-label="音频生成参数">
                {showTitle ? <div className="text-sm font-semibold">音频设置</div> : null}
                <SettingGroup title="生成模式" theme={theme}>
                    <div role="group" aria-label="音频生成模式" className="grid grid-cols-2 gap-2">
                        {[
                            { label: "朗读", value: "tts" },
                            { label: "配音", value: "unified_edit" },
                        ].map((item) => (
                            <OptionPill key={item.value} selected={activeAudioMode === item.value} theme={theme} onClick={() => onConfigChange("audioMode", item.value)}>
                                {item.label}
                            </OptionPill>
                        ))}
                    </div>
                </SettingGroup>
                {referenceVoice && characterReferences.length && onBindingsChange ? (
                    <SettingGroup title="角色音色对应" aside="仅本次生成" theme={theme}>
                        <div className="space-y-2">
                            {characterReferences.map((character) => {
                                const audioNodeId = config.audioVoiceBindings?.find((binding) => binding.characterNodeId === character.nodeId)?.audioNodeId || "";
                                const boundAudio = audioReferences.find((audio) => audio.nodeId === audioNodeId);
                                return (
                                    <div key={character.nodeId} className="grid grid-cols-[minmax(48px,96px)_28px_minmax(0,1fr)] items-center gap-2 text-xs">
                                        <span className="truncate" title={character.title}>
                                            {character.title || character.label}
                                        </span>
                                        <div className="flex w-7 items-center justify-center">{boundAudio ? <CanvasReferenceAudioPreview reference={boundAudio} compact buttonOnly /> : null}</div>
                                        <Select
                                            aria-label={`${character.title || character.label}的参考音频`}
                                            variant="filled"
                                            className="min-w-0 w-full"
                                            styles={filledSelectStyles(theme)}
                                            value={boundAudio?.nodeId}
                                            placeholder="选择参考音频"
                                            options={audioReferences.map((audio) => ({ value: audio.nodeId, label: canvasReferenceDisplayName(audio) }))}
                                            onChange={(value) => onBindingsChange([...(config.audioVoiceBindings || []).filter((binding) => binding.characterNodeId !== character.nodeId), { characterNodeId: character.nodeId, audioNodeId: value }])}
                                        />
                                        {!boundAudio && audioNodeId ? (
                                            <span role="alert" className="col-span-3 text-[var(--fs-label)]">
                                                引用已失效，请重新选择参考音频
                                            </span>
                                        ) : null}
                                    </div>
                                );
                            })}
                        </div>
                    </SettingGroup>
                ) : null}
                <SettingGroup title="音色" theme={theme}>
                    {referenceVoice ? (
                        <AudioNote theme={theme}>当前使用参考音色：{referenceAudioLabels!.join("、")}。可用 @音频编号或上方角色对应指定音色；本次不使用音色 ID。</AudioNote>
                    ) : evoLinkSeed ? (
                        <AudioNote theme={theme}>可连接最多 3 段参考音频；不连接时按提示词生成。参考音频将随本次任务发送给 EvoLink，不创建永久音色 ID。</AudioNote>
                    ) : doubao ? (
                        <>
                            <AudioNote theme={theme}>无参考素材时按提示词生成；可连接最多 3 段音频或 1 张图片，图片与音频不能混用。</AudioNote>
                            <Input aria-label="豆包音色 ID" variant="filled" styles={filledInputStyles(theme)} value={voice} allowClear placeholder="留空按提示词生成，或输入可用的音色 ID" onChange={(event) => selectVoice(event.target.value.trim())} />
                            {referenceAudioLabels !== undefined ? <AudioNote theme={theme}>{config.audioMode === "unified_edit" ? "请连接参考音频后生成配音。" : "文本朗读使用所选音色；已连接的参考音频不参与本次生成。"}</AudioNote> : null}
                            <AudioNote theme={theme}>仅填写当前模型已开通的音色或复刻音色 ID；不自动套用旧版音色列表。图片参考模式不使用此音色。</AudioNote>
                        </>
                    ) : (
                        <>
                            <Input
                                aria-label="渠道音色 ID"
                                variant="filled"
                                styles={filledInputStyles(theme)}
                                value={qwenAudio ? voice : config.audioVoice || ""}
                                list={listId}
                                placeholder="输入渠道音色 ID"
                                onChange={(event) => selectVoice(event.target.value)}
                            />
                            <datalist id={listId}>
                                {currentVoice.map((item) => (
                                    <option value={item.value} key={item.value}>
                                        {item.label}
                                    </option>
                                ))}
                            </datalist>
                            <div role="group" aria-label="常用音色" className="grid grid-cols-2 gap-2">
                                {currentVoice.map((item) => (
                                    <OptionPill key={item.value} selected={voice === item.value} theme={theme} onClick={() => selectVoice(item.value)}>
                                        {item.label}
                                    </OptionPill>
                                ))}
                            </div>
                        </>
                    )}
                </SettingGroup>
                <SettingGroup title="音频格式" theme={theme}>
                    <div role="group" aria-label="音频格式" className={`grid gap-2 ${optionGridClass(formats.length)}`}>
                        {formats.map((item) => (
                            <OptionPill key={item.value} selected={format === item.value} theme={theme} onClick={() => onConfigChange("audioFormat", item.value)}>
                                {item.label}
                            </OptionPill>
                        ))}
                    </div>
                </SettingGroup>
                <SettingGroup title="语速" theme={theme}>
                    {referenceVoice ? (
                        <AudioNote theme={theme}>参考音色模式请在提示词中描述语速和停顿；当前反代不使用语速倍率参数。</AudioNote>
                    ) : (
                        <>
                            <div role="group" aria-label="常用语速" className="grid grid-cols-4 gap-2">
                                {["0.75", "1", "1.25", "1.5"].map((value) => (
                                    <OptionPill key={value} selected={speed === value} theme={theme} onClick={() => onConfigChange("audioSpeed", value)}>
                                        {audioSpeedLabel(value)}
                                    </OptionPill>
                                ))}
                            </div>
                            <InputNumber
                                aria-label="自定义语速"
                                variant="filled"
                                styles={filledInputStyles(theme)}
                                min={tencentTTS ? 0.6 : miniMax || evoLinkSeed || qwenAudio || aliyunCosyVoice ? 0.5 : 0.25}
                                max={tencentTTS ? 2.5 : miniMax || evoLinkSeed || qwenAudio || aliyunCosyVoice ? 2 : 4}
                                step={0.05}
                                value={Number(speed)}
                                className="w-full"
                                onChange={(value) => {
                                    if (value !== null) onConfigChange("audioSpeed", normalizeAudioSpeedForConfig(config, String(value)));
                                }}
                            />
                            {doubao ? <AudioNote theme={theme}>1x 为正常语速。情绪克制、低声不等于慢速；提示词也不要重复要求放慢或拖长尾音。</AudioNote> : null}
                        </>
                    )}
                </SettingGroup>
                {evoLinkSeed ? (
                    <AudioNote theme={theme}>在画布连接参考音频，提示词写清要说的台词与语气。第 1 段参考音频在提示词中写作 @audio1；未写时影策会自动补上。当前插件仅支持参考音频，不支持参考图片。</AudioNote>
                ) : qwenAudio ? (
                    <SettingGroup title="声音指令（可选）" theme={theme}>
                        <Input.TextArea
                            aria-label="声音指令"
                            variant="filled"
                            styles={filledInputStyles(theme)}
                            rows={3}
                            value={config.audioInstructions || ""}
                            placeholder="例如：用自然、平静的语气说"
                            onChange={(event) => onConfigChange("audioInstructions", event.target.value)}
                        />
                        <AudioNote theme={theme}>提示词只写要朗读的文本。可填写系统音色或已有的自定义音色 ID；自定义音色由独立的 Voice Enrollment 接口创建，有效期由 EvoLink 控制。</AudioNote>
                    </SettingGroup>
                ) : tencentTTS ? (
                    <AudioNote theme={theme}>腾讯云官方 TTS 使用 SecretId/SecretKey 鉴权；在音色栏选择或输入官方数字音色 ID。单次最多中文 150 字或英文 500 字母，支持 MP3、WAV。</AudioNote>
                ) : aliyunCosyVoice ? (
                    <AudioNote theme={theme}>阿里云 CosyVoice 使用百炼 API Key 和 WebSocket 双向流；请在渠道请求头配置 X-DashScope-WorkSpace（业务空间 ID），支持北京与新加坡地域和 MP3、WAV。</AudioNote>
                ) : doubao ? (
                    <details className={`${NOTE_CLASS} space-y-2 rounded-md px-2 py-1.5`} style={{ background: theme.toolbar.itemHover, color: theme.node.muted }}>
                        <summary className="cursor-pointer">豆包提示词写法</summary>
                        <p>在节点的提示词输入框中写声音要求和台词，不是在这里填写。以下为写法建议，效果需试听确认。</p>
                        <p>建议结构：说话方式 + 情绪与节奏 + 要说的原文。默认自然语速、停顿简短，避免堆叠“缓慢、舒缓、娓娓道来”等要求。</p>
                        <p>例如：用自然、亲切的语气说，正常语速，句间短暂停顿，不拖尾音。只说：“大家好，欢迎来到影策工作台。”</p>
                        <p>参考音频：连接素材后使用 @Audio1、@Audio2、@Audio3，编号与参考顺序对应。例如：参考 @Audio1 的音色，以正常语速说：“我们出发吧。”</p>
                        <p>参考图片：最多连接 1 张图片，写清要说的台词；不要与参考音频混用。</p>
                        <p>当前豆包协议没有独立发送声音指令、语言和方言参数；这些要求写入节点提示词，不保证每项都能精确执行。</p>
                    </details>
                ) : miniMax ? (
                    <AudioNote theme={theme}>MiniMax 按输入文本与音色 ID 合成语音；如需复刻音色，可在音色栏填写账号已有的复刻音色 ID。</AudioNote>
                ) : (
                    <SettingGroup title="声音指令" theme={theme}>
                        <Input.TextArea
                            aria-label="声音指令"
                            variant="filled"
                            styles={filledInputStyles(theme)}
                            rows={2}
                            value={config.audioInstructions || ""}
                            placeholder="例如：自然、温暖的旁白"
                            onChange={(event) => onConfigChange("audioInstructions", event.target.value)}
                        />
                    </SettingGroup>
                )}
            </section>
        </ImageSettingsTheme>
    );
}

function MuseAudioSettings({ config, asyncMode, onConfigChange, theme }: { config: AiConfig; asyncMode: boolean; onConfigChange: AudioSettingsPanelProps["onConfigChange"]; theme: CanvasTheme }) {
    const mode = normalizeMuseAudioMode(config.audioMuseMode);
    const duration = normalizeMuseAudioDuration(config.audioMuseDuration);
    const timeout = normalizeMuseAudioTimeout(config.audioMuseTimeout);
    const speed = normalizeMuseAudioSpeed(config.audioSpeed);
    const voice = normalizeMuseAudioVoice(config.audioVoice);
    const voiceInputRef = useRef<RefSelectProps>(null);
    const [voiceCatalog, setVoiceCatalog] = useState<MuseAudioVoiceCatalog | null>(null);
    const [voiceCatalogLoading, setVoiceCatalogLoading] = useState(false);
    const [voiceCatalogError, setVoiceCatalogError] = useState("");
    const catalogConfig = useMemo(() => resolveModelRequestConfig(config, config.model || config.audioModel), [config.apiFormat, config.apiKey, config.audioModel, config.baseUrl, config.channels, config.model]);
    useEffect(() => {
        let active = true;
        const controller = new AbortController();
        setVoiceCatalog(null);
        setVoiceCatalogLoading(true);
        setVoiceCatalogError("");
        requestMuseAudioVoiceCatalog(catalogConfig, { signal: controller.signal })
            .then((catalog) => {
                if (active) setVoiceCatalog(catalog);
            })
            .catch((error: unknown) => {
                if (active && !(error instanceof DOMException && error.name === "AbortError")) {
                    setVoiceCatalogError(error instanceof Error ? error.message : "音色目录加载失败");
                }
            })
            .finally(() => {
                if (active) setVoiceCatalogLoading(false);
            });
        return () => {
            active = false;
            controller.abort();
        };
    }, [catalogConfig]);
    const voiceOptions = useMemo(
        () => [{ value: MUSE_FREE_VOICE_OPTION, label: "自由生成 · 手动输入音色描述", search: "自由生成 自定义 手动 输入" }, ...(voiceCatalog?.data || []).map((item) => ({ value: item.id, label: museAudioVoiceOptionLabel(item) }))],
        [voiceCatalog],
    );
    const selectedVoice = findMuseAudioVoice(voiceCatalog, voice);
    const selectVoice = (value: string) => {
        const next = normalizeMuseAudioVoice(value);
        onConfigChange("audioVoice", next);
        const matched = findMuseAudioVoice(voiceCatalog, next);
        if (matched?.language) onConfigChange("audioLanguage", matched.language);
    };
    return (
        <>
            {asyncMode ? (
                <SettingGroup title="生成模式" theme={theme}>
                    <div role="group" aria-label="MUSE2API 音频模式" className="grid grid-cols-2 gap-2">
                        {museAudioModeOptions.map((item) => (
                            <OptionPill key={item.value} selected={mode === item.value} theme={theme} onClick={() => onConfigChange("audioMuseMode", item.value)}>
                                {item.label}
                            </OptionPill>
                        ))}
                    </div>
                    {mode === "mix" ? <InfoStrip theme={theme}>Muse 会在同一条音轨中一次性生成旁白与背景音乐，不是两段拼接，也不是客户端二次混音。</InfoStrip> : null}
                </SettingGroup>
            ) : null}
            <SettingGroup title="音色（可选）" aside="可自由输入" theme={theme}>
                <AutoComplete
                    ref={voiceInputRef}
                    aria-label="MUSE2API 音色"
                    variant="filled"
                    styles={filledSelectStyles(theme)}
                    allowClear
                    className="w-full"
                    filterOption={(inputValue, option) => {
                        const query = inputValue.trim().toLowerCase();
                        if (!query) return true;
                        const voiceOption = voiceCatalog?.data.find((item) => item.id === String(option?.value || ""));
                        const search = voiceOption ? museAudioVoiceSearchText(voiceOption) : String((option as { search?: string } | undefined)?.search || option?.label || option?.value || "");
                        return search.toLowerCase().includes(query);
                    }}
                    options={voiceOptions}
                    placeholder="搜索官方音色，或直接输入自定义描述"
                    value={voice}
                    notFoundContent="没有匹配的官方音色，可直接输入自定义描述"
                    onChange={(next) => {
                        const value = String(next || "");
                        if (value !== MUSE_FREE_VOICE_OPTION) selectVoice(value);
                    }}
                    onSelect={(next) => {
                        if (next === MUSE_FREE_VOICE_OPTION) {
                            selectVoice("");
                            voiceInputRef.current?.focus();
                        }
                    }}
                />
                {selectedVoice ? (
                    <InfoStrip theme={theme}>
                        {selectedVoice.officialName} · {selectedVoice.languageZh || selectedVoice.language}
                        {selectedVoice.toneZh || selectedVoice.tone ? ` · ${selectedVoice.toneZh || selectedVoice.tone}` : ""}
                        {selectedVoice.scenarioZh ? ` · ${selectedVoice.scenarioZh}` : ""}
                    </InfoStrip>
                ) : null}
                {voiceCatalogLoading ? <AudioNote theme={theme}>正在加载官方音色…</AudioNote> : null}
                {voiceCatalogError ? <AudioNote theme={theme}>音色目录暂不可用，可继续手动输入音色描述</AudioNote> : null}
            </SettingGroup>
            {asyncMode ? (
                <>
                    <SettingGroup title="语言（可选）" theme={theme}>
                        <Input aria-label="MUSE2API 语言" variant="filled" styles={filledInputStyles(theme)} value={config.audioLanguage || ""} placeholder="例如 zh-CN、en" onChange={(event) => onConfigChange("audioLanguage", event.target.value)} />
                    </SettingGroup>
                    <SettingGroup title="语气 / 风格 / 情绪（可选）" theme={theme}>
                        <div className="space-y-2">
                            <Input aria-label="MUSE2API 语气" variant="filled" styles={filledInputStyles(theme)} value={config.audioMuseTone || ""} placeholder="语气：温暖、沉稳" onChange={(event) => onConfigChange("audioMuseTone", event.target.value)} />
                            <Input
                                aria-label="MUSE2API 风格"
                                variant="filled"
                                styles={filledInputStyles(theme)}
                                value={config.audioMuseStyle || ""}
                                placeholder="风格：纪录片旁白、轻爵士"
                                onChange={(event) => onConfigChange("audioMuseStyle", event.target.value)}
                            />
                            <Input
                                aria-label="MUSE2API 情绪"
                                variant="filled"
                                styles={filledInputStyles(theme)}
                                value={config.audioMuseEmotion || ""}
                                placeholder="情绪：平静、开心、克制"
                                onChange={(event) => onConfigChange("audioMuseEmotion", event.target.value)}
                            />
                        </div>
                    </SettingGroup>
                    <SettingGroup title="背景 / 音乐 / 音效（可选）" theme={theme}>
                        <div className="space-y-2">
                            <Input
                                aria-label="MUSE2API 背景"
                                variant="filled"
                                styles={filledInputStyles(theme)}
                                value={config.audioMuseBackground || ""}
                                placeholder="背景：雨夜、咖啡馆环境声"
                                onChange={(event) => onConfigChange("audioMuseBackground", event.target.value)}
                            />
                            <Input
                                aria-label="MUSE2API 背景音乐"
                                variant="filled"
                                styles={filledInputStyles(theme)}
                                value={config.audioMuseMusic || ""}
                                placeholder="音乐：轻柔钢琴、慢速"
                                onChange={(event) => onConfigChange("audioMuseMusic", event.target.value)}
                            />
                            <Input
                                aria-label="MUSE2API 音效"
                                variant="filled"
                                styles={filledInputStyles(theme)}
                                value={config.audioMuseSound || ""}
                                placeholder="音效：远处鸟鸣、脚步声"
                                onChange={(event) => onConfigChange("audioMuseSound", event.target.value)}
                            />
                        </div>
                    </SettingGroup>
                    <div className="grid grid-cols-2 gap-2">
                        <SettingGroup title="目标时长（秒）" theme={theme}>
                            <InputNumber
                                aria-label="MUSE2API 目标时长"
                                variant="filled"
                                styles={filledInputStyles(theme)}
                                min={1}
                                max={300}
                                precision={0}
                                className="w-full"
                                value={duration ? Number(duration) : null}
                                placeholder="留空由上游决定"
                                onChange={(value) => onConfigChange("audioMuseDuration", value === null ? "" : normalizeMuseAudioDuration(String(value)))}
                            />
                        </SettingGroup>
                        <SettingGroup title="等待超时（秒）" theme={theme}>
                            <InputNumber
                                aria-label="MUSE2API 等待超时"
                                variant="filled"
                                styles={filledInputStyles(theme)}
                                min={30}
                                max={3600}
                                precision={0}
                                className="w-full"
                                value={Number(timeout)}
                                onChange={(value) => {
                                    if (value !== null) onConfigChange("audioMuseTimeout", normalizeMuseAudioTimeout(String(value)));
                                }}
                            />
                        </SettingGroup>
                    </div>
                </>
            ) : null}
            <SettingGroup title="语速" theme={theme}>
                <Input
                    aria-label="MUSE2API 语速"
                    variant="filled"
                    styles={filledInputStyles(theme)}
                    value={speed}
                    placeholder="1、1.25 或 稍快、自然"
                    onChange={(event) => onConfigChange("audioSpeed", event.target.value)}
                    onBlur={(event) => onConfigChange("audioSpeed", normalizeMuseAudioSpeed(event.target.value))}
                />
            </SettingGroup>
            <SettingGroup title="声音指令（可选）" theme={theme}>
                <Input.TextArea
                    aria-label="MUSE2API 声音指令"
                    variant="filled"
                    styles={filledInputStyles(theme)}
                    rows={2}
                    value={config.audioInstructions || ""}
                    placeholder="例如：自然、温暖、适合旁白"
                    onChange={(event) => onConfigChange("audioInstructions", event.target.value)}
                />
            </SettingGroup>
            <InfoStrip theme={theme}>{asyncMode ? "MUSE2API 异步音频实测约 60–112 秒；超时默认 300 秒。" : "MUSE2API Speech 同步兼容当前只支持 MP3。"} 输出格式固定为 MP3。</InfoStrip>
        </>
    );
}

function SettingGroup({ title, aside, theme, children }: { title: string; aside?: ReactNode; theme: CanvasTheme; children: ReactNode }) {
    return (
        <div className="space-y-2">
            <div className="flex min-h-4 items-center justify-between gap-2">
                <div className="text-[var(--fs-tiny)] font-semibold" style={{ color: theme.node.muted }}>
                    {title}
                </div>
                {aside ? (
                    <div className="text-[var(--fs-tiny)] font-normal" style={{ color: theme.node.muted }}>
                        {aside}
                    </div>
                ) : null}
            </div>
            {children}
        </div>
    );
}

function OptionPill({ selected, theme, onClick, children }: { selected: boolean; theme: CanvasTheme; onClick: () => void; children: ReactNode }) {
    return (
        <button
            type="button"
            aria-pressed={selected}
            title={typeof children === "string" ? children : undefined}
            className="media-option-card flex h-8 min-w-0 cursor-pointer items-center justify-center rounded-md px-2 text-center text-[var(--fs-label)] font-medium leading-tight transition-colors hover:brightness-110 focus-visible:outline focus-visible:outline-1 focus-visible:outline-offset-1"
            style={{ background: `var(${selected ? "--media-option-selected" : "--media-option-bg"}, ${selected ? theme.toolbar.activeBg : "transparent"})`, color: theme.node.text, outlineColor: theme.node.muted }}
            onMouseDown={(event) => event.stopPropagation()}
            onClick={onClick}
        >
            {children}
        </button>
    );
}

function AudioNote({ theme, children }: { theme: CanvasTheme; children: ReactNode }) {
    return (
        <p className={`m-0 ${NOTE_CLASS}`} style={{ color: theme.node.muted }}>
            {children}
        </p>
    );
}

function InfoStrip({ theme, children }: { theme: CanvasTheme; children: ReactNode }) {
    return (
        <div className={`rounded-md px-2 py-1.5 ${NOTE_CLASS}`} style={{ background: theme.toolbar.itemHover, color: theme.node.muted }}>
            {children}
        </div>
    );
}

function optionGridClass(count: number) {
    if (count <= 1) return "grid-cols-1";
    if (count === 2) return "grid-cols-2";
    if (count === 3) return "grid-cols-3";
    return "grid-cols-4";
}

function filledInputStyles(theme: CanvasTheme) {
    return {
        root: { borderRadius: "var(--r-md)", background: theme.toolbar.itemHover, color: theme.node.text },
        input: { fontSize: "var(--fs-label)", color: theme.node.text },
    };
}

function filledSelectStyles(theme: CanvasTheme) {
    return {
        root: { width: "100%" },
        content: { minHeight: 32, borderRadius: "var(--r-md)", background: theme.toolbar.itemHover, paddingInline: 8 },
        input: { fontSize: "var(--fs-label)", color: theme.node.text },
        placeholder: { fontSize: "var(--fs-label)", color: theme.node.muted },
    };
}
