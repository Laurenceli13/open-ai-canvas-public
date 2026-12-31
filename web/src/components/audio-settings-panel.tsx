import { useCallback, useEffect, useId, useState, type ReactNode } from "react";
import { AutoComplete, Button, Input, InputNumber, Radio, Select } from "antd";
import { LibraryBig, Mic } from "lucide-react";
import { ImageSettingsTheme } from "@/components/image-settings-panel";
import {
    audioModeOptionsForConfig,
    audioFormatOptionsForConfig,
    audioTextStats,
    audioVoiceOptionSearchText,
    audioSpeedLabel,
    audioVoiceOptionsForConfig,
    isAliyunCosyVoiceConfig,
    isDoubaoAudioConfig,
    isEvoLinkSeedAudioConfig,
    isEvoLinkQwenAudioConfig,
    isMiniMaxSpeechConfig,
    isMiMoAudioConfig,
    isMiMoPresetAudioConfig,
    isMiMoVoiceCloneConfig,
    isMiMoVoiceDesignConfig,
    isMuse2APIAudioConfig,
    isTencentTTSConfig,
    mimoAudioModelDisplayName,
    mimoAudioVoiceLabel,
    normalizeAudioFormatForConfig,
    normalizeAudioModeForConfig,
    normalizeAudioSpeedForConfig,
    normalizeAudioSpeedValue,
    normalizeAudioVoiceForConfig,
    officialAudioVoiceProvider,
    resolveOfficialAudioVoiceSelection,
    tencentAudioVoiceTier,
    type OfficialAudioVoiceProvider,
} from "@/lib/audio-generation";
import type { CanvasTheme } from "@/lib/canvas-theme";
import { resolveModelRequestConfig, type AiConfig } from "@/stores/use-config-store";
import type { CanvasAudioSettingKey } from "@/components/canvas/canvas-audio-settings-popover";
import { canvasReferenceDisplayName, type CanvasResourceReference } from "@/lib/canvas/canvas-resource-references";
import type { CanvasAudioVoiceBinding } from "@/lib/canvas/canvas-audio-voice-bindings";
import { CanvasReferenceAudioPreview } from "@/components/canvas/canvas-reference-audio-preview";
import { museCanvasPickSampleUrl } from "@/lib/muse-canvas-pick-samples";
import { findMuseAudioVoice, museAudioVoiceOptionLabel, museAudioVoiceSearchText, type MuseAudioVoiceCatalog } from "@/lib/muse-audio-voices";
import { requestMuseAudioVoiceCatalog, requestOfficialAudioVoiceCatalog, type OfficialAudioVoice } from "@/services/api/audio";
import {
    audioVoiceCloneProvider,
    deleteAudioVoiceProfile,
    getAudioVoiceCloneConfig,
    listAudioVoiceCloneTasks,
    listAudioVoiceProfiles,
    refreshAudioVoiceCloneTask,
    updateAudioVoiceProfile,
    type AudioVoiceCloneConfig,
    type AudioVoiceCloneTask,
    type AudioVoiceProfile,
} from "@/services/api/audio-voice-clones";
import { AudioVoiceCloneModal } from "@/components/audio-voice-clone-modal";
import { AudioVoiceLibraryModal } from "@/components/audio-voice-library-modal";
import { AudioVoiceSampleButton } from "@/components/audio-voice-sample-button";
import { useUserStore } from "@/stores/use-user-store";
import { findMiMoAudioVoice, MIMO_AUDIO_VOICE_OPTIONS, mimoAudioVoiceOptionLabel, mimoAudioVoiceSampleUrl } from "@/lib/mimo-audio-voices";

type AudioSettingsPanelProps = {
    voicePicker?: ReactNode;
    config: AiConfig & { audioVoiceBindings?: CanvasAudioVoiceBinding[] };
    prompt?: string;
    estimatedCredits?: number | null;
    referenceAudioLabels?: string[];
    references?: CanvasResourceReference[];
    onBindingsChange?: (bindings: CanvasAudioVoiceBinding[]) => void;
    onConfigChange: (key: CanvasAudioSettingKey, value: string) => void;
    onOpenMuseVoicePicker?: () => void;
    onOpenMiMoVoicePicker?: () => void;
    theme: CanvasTheme;
    showTitle?: boolean;
    className?: string;
};

type OfficialVoiceOption = {
    value: string;
    label: string;
    search: string;
    voiceId?: string;
    sampleUrl?: string;
    profileId?: string;
};

function staticOfficialCatalog(config: AiConfig, provider: OfficialAudioVoiceProvider): OfficialAudioVoice[] {
    return audioVoiceOptionsForConfig(config).map((item) => ({
        provider,
        value: item.value,
        label: item.label,
        name: "name" in item ? String(item.name || "") : undefined,
        scene: "scene" in item ? String(item.scene || "") : undefined,
        language: "language" in item ? String(item.language || "") : undefined,
        age: "age" in item ? String(item.age || "") : undefined,
        trait: "trait" in item ? String(item.trait || "") : undefined,
        voiceType: "voiceType" in item ? String(item.voiceType || "") : undefined,
        tier: provider === "tencent" ? tencentAudioVoiceTier(item.value) : provider === "doubao" ? "tts_2" : "",
        sampleUrl: "sampleUrl" in item ? String(item.sampleUrl || "") : undefined,
        region: "region" in item ? String(item.region || "") : undefined,
        search: audioVoiceOptionSearchText(item),
    }));
}

function profileProvider(profile: AudioVoiceProfile) {
    return String(profile.providerData?.provider || profile.provider || "")
        .trim()
        .toLowerCase();
}

function profileMatchesConfig(profile: AudioVoiceProfile, provider: OfficialAudioVoiceProvider | null, model: string) {
    if (!provider || profile.status !== "active" || profileProvider(profile) !== provider) return false;
    if (!model) return true;
    const models = [profile.targetModel, ...(profile.compatibleModels || [])].filter(Boolean).map((item) => String(item).trim());
    return !models.length || models.includes(model);
}

function formatEstimatedCredits(value?: number | null) {
    if (value === null || value === undefined || !Number.isFinite(value)) return "";
    return value.toLocaleString("zh-CN", { maximumFractionDigits: 6 });
}

export function AudioSettingsPanel({
    config,
    voicePicker,
    prompt,
    estimatedCredits,
    referenceAudioLabels,
    references = [],
    onBindingsChange,
    onConfigChange,
    onOpenMuseVoicePicker,
    onOpenMiMoVoicePicker,
    theme,
    showTitle = true,
    className = "w-[var(--panel-width-compact)] space-y-4",
}: AudioSettingsPanelProps) {
    const listId = useId();
    const doubao = isDoubaoAudioConfig(config);
    const evoLinkSeed = isEvoLinkSeedAudioConfig(config);
    const qwenAudio = isEvoLinkQwenAudioConfig(config);
    const miniMax = isMiniMaxSpeechConfig(config);
    const tencentTTS = isTencentTTSConfig(config);
    const aliyunCosyVoice = isAliyunCosyVoiceConfig(config);
    const museAudio = isMuse2APIAudioConfig(config);
    const mimoAudio = isMiMoAudioConfig(config);
    const mimoPreset = isMiMoPresetAudioConfig(config);
    const mimoVoiceDesign = isMiMoVoiceDesignConfig(config);
    const mimoVoiceClone = isMiMoVoiceCloneConfig(config);
    const officialProvider = officialAudioVoiceProvider(config);
    const currentModel = String(resolveModelRequestConfig(config, config.model || config.audioModel).model || "")
        .trim()
        .replace(/^models\//i, "");
    const currentUser = useUserStore((state) => state.user);
    const isAdmin = currentUser?.role === "admin";
    const cloneProvider = audioVoiceCloneProvider(config);
    const [cloneConfig, setCloneConfig] = useState<AudioVoiceCloneConfig | null>(null);
    const [cloneOpen, setCloneOpen] = useState(false);
    const [libraryOpen, setLibraryOpen] = useState(false);
    const [museVoiceCatalog, setMuseVoiceCatalog] = useState<MuseAudioVoiceCatalog | null>(null);
    const [museVoiceCatalogState, setMuseVoiceCatalogState] = useState<"idle" | "loading" | "ready" | "failed">("idle");
    const [officialCatalog, setOfficialCatalog] = useState<OfficialAudioVoice[] | null>(null);
    const [officialCatalogState, setOfficialCatalogState] = useState<"idle" | "loading" | "ready" | "failed">("idle");
    const [officialCatalogVersion, setOfficialCatalogVersion] = useState<number | undefined>();
    const [officialCatalogSyncedAt, setOfficialCatalogSyncedAt] = useState<string | undefined>();
    const [voiceProfiles, setVoiceProfiles] = useState<AudioVoiceProfile[]>([]);
    const [voiceTasks, setVoiceTasks] = useState<AudioVoiceCloneTask[]>([]);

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

    useEffect(() => {
        if (!officialProvider) {
            setOfficialCatalog(null);
            setOfficialCatalogState("idle");
            setOfficialCatalogVersion(undefined);
            setOfficialCatalogSyncedAt(undefined);
            return;
        }
        let active = true;
        const controller = new AbortController();
        setOfficialCatalog(null);
        setOfficialCatalogState("loading");
        void requestOfficialAudioVoiceCatalog(config, { signal: controller.signal })
            .then((catalog) => {
                if (!active) return;
                setOfficialCatalog(catalog.data);
                setOfficialCatalogVersion(catalog.version);
                setOfficialCatalogSyncedAt(catalog.syncedAt);
                setOfficialCatalogState("ready");
            })
            .catch(() => {
                if (active) setOfficialCatalogState("failed");
            });
        return () => {
            active = false;
            controller.abort();
        };
    }, [officialProvider, config.apiFormat, config.apiKey, config.audioModel, config.baseUrl, config.channels, config.model]);

    useEffect(() => {
        if (!cloneProvider) {
            setCloneConfig(null);
            return;
        }
        let active = true;
        void getAudioVoiceCloneConfig(config)
            .then((value) => {
                if (active) setCloneConfig(value);
            })
            .catch(() => {
                if (active) setCloneConfig(null);
            });
        return () => {
            active = false;
        };
    }, [cloneProvider, config.apiFormat, config.apiKey, config.audioModel, config.baseUrl, config.channels, config.model, currentUser?.id]);

    const refreshProfiles = useCallback(
        async (signal?: AbortSignal) => {
            if (!officialProvider) {
                setVoiceProfiles([]);
                return;
            }
            const { profiles } = await listAudioVoiceProfiles({ source: "voice_clone", provider: officialProvider }, signal);
            setVoiceProfiles(profiles);
        },
        [officialProvider],
    );

    const refreshTasks = useCallback(async () => {
        const { tasks } = await listAudioVoiceCloneTasks();
        setVoiceTasks(tasks);
    }, []);

    useEffect(() => {
        if (!officialProvider) {
            setVoiceProfiles([]);
            return;
        }
        const controller = new AbortController();
        void refreshProfiles(controller.signal).catch(() => {});
        return () => controller.abort();
    }, [officialProvider, currentUser?.id, refreshProfiles]);

    useEffect(() => {
        if (!libraryOpen) return;
        void refreshProfiles().catch(() => {});
        void refreshTasks().catch(() => {});
    }, [libraryOpen, refreshProfiles, refreshTasks, currentUser?.id]);

    const refreshVoiceTask = useCallback(
        async (task: AudioVoiceCloneTask) => {
            try {
                const result = await refreshAudioVoiceCloneTask(task);
                const updated: AudioVoiceCloneTask = {
                    ...task,
                    status: result.status,
                    voiceValue: result.voiceValue || task.voiceValue,
                    voiceProfileId: result.voiceProfileId || task.voiceProfileId,
                    demoAudioUrl: result.demoAudioUrl || task.demoAudioUrl,
                    message: result.message || task.message,
                    error: result.status === "failed" ? result.message || task.error : undefined,
                };
                setVoiceTasks((current) => current.map((item) => (item.id === task.id ? updated : item)));
                if (updated.status === "ready") await refreshProfiles().catch(() => {});
            } catch (reason) {
                await refreshTasks().catch(() => {});
                throw reason;
            }
        },
        [refreshProfiles, refreshTasks],
    );

    const modeOptions = audioModeOptionsForConfig(config);
    const mode = normalizeAudioModeForConfig(config, config.audioMode, Boolean(referenceAudioLabels?.length));
    const textStats = audioTextStats(prompt || "", officialProvider);
    const voice = normalizeAudioVoiceForConfig(config, config.audioVoice);
    const voices = audioVoiceOptionsForConfig(config);
    const mimoVoiceItem = mimoPreset ? findMiMoAudioVoice(voice) : undefined;
    const mimoVoiceSampleUrl = mimoPreset ? mimoAudioVoiceSampleUrl(mimoVoiceItem?.voiceId || voice) : "";
    const mimoVoiceSampleLabel = mimoVoiceItem ? mimoAudioVoiceOptionLabel(mimoVoiceItem) : mimoAudioVoiceLabel(voice);
    const currentVoice = voices.some((item) => item.value === voice) ? voices : [{ value: voice, label: voice || "不指定音色" }, ...voices];
    const museVoiceOptions: OfficialVoiceOption[] = (museVoiceCatalog?.data || []).map((item) => ({ value: museAudioVoiceOptionLabel(item), label: museAudioVoiceOptionLabel(item), search: museAudioVoiceSearchText(item), voiceId: item.id }));
    const museVoiceItem = museVoiceCatalog?.data.find((item) => item.id === voice || item.officialVoiceId === voice);
    const museVoiceStatus =
        museVoiceCatalogState === "ready" ? `${museVoiceCatalog?.data.length || 0} 个官方音色 · 选中后可试听 · 留空为自由生成` : museVoiceCatalogState === "failed" ? "官方音色暂不可用 · 留空为自由生成" : "正在加载官方音色 · 留空为自由生成";
    const fallbackOfficialCatalog = officialProvider ? staticOfficialCatalog(config, officialProvider) : [];
    const officialCatalogData = officialCatalog !== null ? officialCatalog : fallbackOfficialCatalog;
    const myVoiceProfiles = voiceProfiles.filter((profile) => profileMatchesConfig(profile, officialProvider, currentModel));
    const officialCatalogOptions: OfficialVoiceOption[] = officialCatalogData.map((item) => ({ ...item, search: item.search || audioVoiceOptionSearchText(item) }));
    const myVoiceOptions: OfficialVoiceOption[] = myVoiceProfiles.map((profile) => ({
        value: profile.voiceKey,
        label: `${profile.name} · 我的音色`,
        search: audioVoiceOptionSearchText({ value: profile.voiceKey, label: profile.name, language: profile.language, scene: profile.scene, age: profile.age }),
        sampleUrl: profile.demoAudioUrl,
        profileId: profile.id,
    }));
    const officialVoiceOptions: OfficialVoiceOption[] = museAudio ? museVoiceOptions : Array.from(new Map([...officialCatalogOptions, ...myVoiceOptions].map((item) => [item.value, item])).values());
    const officialVoiceItem = museAudio ? museVoiceOptions.find((item) => item.voiceId === voice || item.value === voice) : officialVoiceOptions.find((item) => item.value === voice);
    const hasOfficialVoicePicker = museAudio || Boolean(officialProvider);
    const committedOfficialVoiceInput = officialVoiceItem?.label || (museVoiceItem ? museAudioVoiceOptionLabel(museVoiceItem) : voice);
    const officialVoiceKey = `${officialVoiceItem?.value || museVoiceItem?.id || voice}:${committedOfficialVoiceInput}`;
    const [officialVoiceInput, setOfficialVoiceInput] = useState(committedOfficialVoiceInput);
    useEffect(() => setOfficialVoiceInput(committedOfficialVoiceInput), [officialVoiceKey]);
    const findOfficialVoiceOption = (value: string) => officialVoiceOptions.find((item) => item.value === value || item.label === value);
    const officialVoiceInputIsOption = Boolean(findOfficialVoiceOption(officialVoiceInput));
    const officialVoiceSampleUrl = String((officialVoiceItem as { sampleUrl?: string } | undefined)?.sampleUrl || "") || (museAudio ? museCanvasPickSampleUrl(museVoiceItem?.officialVoiceId || museVoiceItem?.id || voice) : "");
    const officialVoiceSampleLabel = officialVoiceItem?.label || (museVoiceItem ? museAudioVoiceOptionLabel(museVoiceItem) : voice) || "当前音色";
    const officialVoiceStatus = museAudio
        ? museVoiceStatus
        : officialCatalogState === "failed"
          ? `${fallbackOfficialCatalog.length} 个内置官方音色 · 目录同步暂不可用 · 可搜索或手动输入`
          : `${officialCatalogData.length} 个官方音色 · ${myVoiceProfiles.length} 个我的音色 · 可搜索或手动输入`;
    const formats = audioFormatOptionsForConfig(config);
    const format = normalizeAudioFormatForConfig(config, config.audioFormat);
    const speed = museAudio ? normalizeAudioSpeedValue(config.audioSpeed) : normalizeAudioSpeedForConfig(config, config.audioSpeed);
    const clonePolicy = cloneProvider ? cloneConfig?.providers?.[cloneProvider] : undefined;
    const canClone = Boolean(cloneProvider && (isAdmin || (clonePolicy?.enabled && (clonePolicy.remaining === undefined || clonePolicy.remaining > 0))));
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
            if (option.profileId) {
                const profileId = option.profileId;
                void updateAudioVoiceProfile(profileId, { markUsed: true })
                    .then((updated) => setVoiceProfiles((current) => current.map((item) => (item.id === profileId ? { ...item, ...updated } : item))))
                    .catch(() => {});
            }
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
    const selectFromLibrary = (value: string, label: string) => {
        onConfigChange("audioVoice", value);
        setOfficialVoiceInput(label);
        const profile = voiceProfiles.find((item) => item.voiceKey === value);
        if (profile)
            void updateAudioVoiceProfile(profile.id, { markUsed: true })
                .then((updated) => setVoiceProfiles((current) => current.map((item) => (item.id === profile.id ? { ...item, ...updated } : item))))
                .catch(() => {});
    };
    const favoriteProfile = async (profile: AudioVoiceProfile, favorite: boolean) => {
        const updated = await updateAudioVoiceProfile(profile.id, { favorite });
        setVoiceProfiles((current) => current.map((item) => (item.id === profile.id ? { ...item, ...updated } : item)));
    };
    const renameProfile = async (profile: AudioVoiceProfile, name: string) => {
        if (!name.trim()) throw new Error("音色名称不能为空");
        const updated = await updateAudioVoiceProfile(profile.id, { name: name.trim() });
        setVoiceProfiles((current) => current.map((item) => (item.id === profile.id ? { ...item, ...updated } : item)));
    };
    const deleteProfile = async (profile: AudioVoiceProfile) => {
        await deleteAudioVoiceProfile(profile.id);
        setVoiceProfiles((current) => current.filter((item) => item.id !== profile.id));
        if (voice === profile.voiceKey) onConfigChange("audioVoice", "");
    };
    const referenceVoice = mode === "unified_edit" && Boolean(referenceAudioLabels?.length);
    const audioReferences = references.filter((reference) => reference.active && reference.kind === "audio");
    const characterReferences = references.filter((reference) => reference.active && reference.kind === "character");

    return (
        <ImageSettingsTheme theme={theme}>
            <section className={className} style={{ color: theme.node.text }} onPointerDown={(event) => event.stopPropagation()} onMouseDown={(event) => event.stopPropagation()} aria-label="音频生成参数">
                {showTitle ? <h3 className="text-base font-semibold">音频设置</h3> : null}
                <Radio.Group aria-label="音频生成模式" value={mode} onChange={(event) => onConfigChange("audioMode", event.target.value)} options={modeOptions} />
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
                    ) : mimoAudio ? (
                        mimoPreset ? (
                            <>
                                <Select
                                    aria-label="MiMo 预置音色"
                                    className="w-full"
                                    showSearch
                                    filterOption={(input, option) => String((option as { search?: string } | undefined)?.search || "").includes(input.trim().toLowerCase())}
                                    value={mimoVoiceItem?.voiceId || voice}
                                    options={MIMO_AUDIO_VOICE_OPTIONS}
                                    onChange={(value) => onConfigChange("audioVoice", value)}
                                />
                                <p className="text-xs leading-5" style={{ color: theme.node.muted }}>
                                    9 个官方预置音色 · 限时免费 · 试听来自当前音色包
                                </p>
                                <div className="flex flex-wrap items-center justify-between gap-2">
                                    <span className="min-w-0 text-xs leading-5" style={{ color: theme.node.muted }}>
                                        当前：{mimoVoiceSampleLabel}
                                    </span>
                                    <div className="flex shrink-0 flex-wrap justify-end gap-2">
                                        {mimoVoiceSampleUrl ? <AudioVoiceSampleButton url={mimoVoiceSampleUrl} label={mimoVoiceSampleLabel} /> : null}
                                        {onOpenMiMoVoicePicker ? (
                                            <Button size="small" icon={<LibraryBig className="size-3.5" />} onClick={onOpenMiMoVoicePicker}>
                                                MiMo 音色挑选
                                            </Button>
                                        ) : null}
                                    </div>
                                </div>
                            </>
                        ) : mimoVoiceDesign ? (
                            <p className="text-xs leading-5" style={{ color: theme.node.muted }}>
                                音色设计模型不使用预置音色；请在下方填写音色设计描述，由文字生成目标音色。
                            </p>
                        ) : mimoVoiceClone ? (
                            <p className="text-xs leading-5" style={{ color: theme.node.muted }}>
                                {referenceAudioLabels?.length ? `将使用参考音频：${referenceAudioLabels.join("、")}。` : "请连接 1 段 MP3 或 WAV 参考音频（Base64 后不超过 10 MB）。"}
                                参考音频会作为 Data URI 随本次任务发送给小米，不创建持久音色。
                            </p>
                        ) : null
                    ) : voicePicker ? (
                        voicePicker
                    ) : evoLinkSeed ? (
                        <p className="text-xs leading-5" style={{ color: theme.node.muted }}>
                            可连接最多 3 段参考音频；不连接时按提示词生成。参考音频将随本次任务发送给 EvoLink，不创建永久音色 ID。
                        </p>
                    ) : hasOfficialVoicePicker ? (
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
                            <div className="flex flex-wrap items-center justify-between gap-2">
                                <span className="min-w-0 text-xs leading-5" style={{ color: theme.node.muted }}>
                                    {museAudio ? "留空为自由生成" : "支持官方音色、我的音色和手动 ID"}
                                </span>
                                <div className="flex shrink-0 flex-wrap justify-end gap-2">
                                    {officialVoiceSampleUrl ? <AudioVoiceSampleButton url={officialVoiceSampleUrl} label={officialVoiceSampleLabel} /> : null}
                                    {museAudio && onOpenMuseVoicePicker ? (
                                        <Button size="small" icon={<LibraryBig className="size-3.5" />} onClick={onOpenMuseVoicePicker}>
                                            Muse 音色挑选
                                        </Button>
                                    ) : null}
                                    {officialProvider ? (
                                        <Button size="small" icon={<LibraryBig className="size-3.5" />} onClick={() => setLibraryOpen(true)}>
                                            音色库
                                        </Button>
                                    ) : null}
                                    {cloneProvider && canClone ? (
                                        <Button size="small" icon={<Mic className="size-3.5" />} onClick={() => setCloneOpen(true)}>
                                            声音克隆
                                        </Button>
                                    ) : null}
                                </div>
                            </div>
                            {doubao && referenceAudioLabels !== undefined ? (
                                <p className="text-xs leading-5" style={{ color: theme.node.muted }}>
                                    {mode === "unified_edit" ? "请连接参考音频后生成配音。" : "文本朗读使用所选音色；已连接的参考音频不参与本次生成。"}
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
                {prompt !== undefined && (officialProvider || mimoAudio) ? (
                    <div aria-label="音频计费信息" className="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs" style={{ color: theme.node.muted }}>
                        {mimoAudio ? <span>{mimoAudioModelDisplayName(currentModel)}</span> : null}
                        <span>正文 {textStats.characters.toLocaleString("zh-CN")} 字</span>
                        {mimoAudio ? (
                            <span title="小米官方当前标注限时免费，未公布截止日期；以官方价格页为准">限时免费</span>
                        ) : (
                            <>
                                {tencentTTS ? <span>{textStats.segments > 1 ? `自动分成 ${textStats.segments} 段合成并合并` : "单次合成"}</span> : null}
                                {estimatedCredits !== undefined && estimatedCredits !== null ? <span>预计 {formatEstimatedCredits(estimatedCredits)} 积分</span> : null}
                            </>
                        )}
                    </div>
                ) : null}
                <fieldset>
                    <legend className="mb-2 text-xs" style={{ color: theme.node.muted, fontSize: "var(--fs-caption)", lineHeight: 1.5 }}>
                        音频格式
                    </legend>
                    <Radio.Group aria-label="音频格式" value={format} options={formats} onChange={(event) => onConfigChange("audioFormat", event.target.value)} className="media-option-radios flex flex-wrap gap-2" />
                </fieldset>
                <fieldset className="space-y-2">
                    <legend className="mb-2 text-xs" style={{ color: theme.node.muted, fontSize: "var(--fs-caption)", lineHeight: 1.5 }}>
                        {mimoAudio ? "表演控制" : "语速"}
                    </legend>
                    {mimoAudio ? (
                        <p className="text-xs leading-5" style={{ color: theme.node.muted }}>
                            MiMo 没有独立的数值语速或情绪参数。请用自然语言或提示词中的风格/音频标签控制语速、情绪、停顿与气声。
                        </p>
                    ) : referenceVoice ? (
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
                {mimoAudio ? (
                    <div className="space-y-2 text-xs" style={{ color: theme.node.muted }}>
                        <label className="flex flex-col gap-2">
                            {mimoVoiceDesign ? "音色设计描述（必填）" : "风格 / 导演指令（可选）"}
                            <Input.TextArea
                                aria-label={mimoVoiceDesign ? "MiMo 音色设计描述" : "MiMo 风格指令"}
                                rows={mimoVoiceDesign ? 4 : 3}
                                value={config.audioInstructions || ""}
                                placeholder={mimoVoiceDesign ? "例如：青年女性，声音清亮温柔，语速偏慢，自然播音风格。" : "例如：用轻快、亲近的语气自然地说，语速稍快。"}
                                onChange={(event) => onConfigChange("audioInstructions", event.target.value)}
                            />
                        </label>
                        {mimoVoiceDesign ? (
                            <p className="leading-5">用 1–4 句描述声音本身，包含年龄段、性别、声音质感、语速节奏、情绪底色和风格锚点；不要写场景或动作。</p>
                        ) : (
                            <p className="leading-5">本栏会写入 user 消息，用于自然语言风格或导演指令，不会被朗读；节点提示词写入 assistant 消息，才是要朗读的正文。</p>
                        )}
                        {mimoVoiceDesign && !String(config.audioInstructions || "").trim() ? (
                            <p role="alert" className="leading-5">
                                请填写音色设计描述后再生成。
                            </p>
                        ) : null}
                        {mimoVoiceClone ? <p className="leading-5">音色复刻会在画布连接 1 段 MP3/WAV 参考音频，并作为 Data URI 发送；不创建持久音色 ID。</p> : null}
                        <details className="space-y-2">
                            <summary className="cursor-pointer">MiMo 风格与标签写法</summary>
                            <p className="leading-5">
                                在节点提示词中写要朗读的文本。可用 <code>(温柔)</code> 指定整体风格，用 <code>[轻笑]</code>、<code>[停顿]</code>、<code>[叹气]</code> 等标签控制句内表演；预置音色模型支持 <code>(唱歌)歌词</code>。
                            </p>
                            <p className="leading-5">
                                例如提示词：<code>(温柔)[轻笑]大家好，欢迎来到影策。</code>；本栏指令：<code>语速稍慢，语气亲近自然</code>。
                            </p>
                        </details>
                    </div>
                ) : evoLinkSeed ? (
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
                        腾讯云官方 TTS 使用 SecretId/SecretKey 鉴权，仅支持文本朗读。单次最多中文 150 字或英文 500 字母；长文本会自动分段合成并合并为一个音频，支持 MP3、WAV。
                    </p>
                ) : aliyunCosyVoice ? (
                    <p className="text-xs leading-5" style={{ color: theme.node.muted }}>
                        阿里云 CosyVoice 使用百炼 API Key 和 WebSocket 双向流，仅支持文本朗读；复刻或自定义音色 ID 需与当前模型绑定。请在渠道请求头配置 X-DashScope-WorkSpace（业务空间 ID），支持北京与新加坡地域和 MP3、WAV。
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
                        {voicePicker ? "提示词中只需填写要朗读的文字。" : "MiniMax 按输入文本与音色 ID 合成语音，可填写账号已有的复刻音色 ID。"}
                    </p>
                ) : (
                    <label className="flex flex-col gap-2 text-xs" style={{ color: theme.node.muted }}>
                        声音指令
                        <Input.TextArea aria-label="声音指令" rows={3} value={config.audioInstructions || ""} placeholder="例如：自然、温暖的旁白" onChange={(event) => onConfigChange("audioInstructions", event.target.value)} />
                    </label>
                )}
            </section>
            {cloneProvider && canClone ? (
                <AudioVoiceCloneModal
                    open={cloneOpen}
                    provider={cloneProvider}
                    config={config}
                    isAdmin={isAdmin}
                    policy={clonePolicy}
                    onClose={() => setCloneOpen(false)}
                    onCreated={(value) => {
                        onConfigChange("audioVoice", value);
                        setOfficialVoiceInput(value);
                        setCloneOpen(false);
                        void refreshProfiles().catch(() => {});
                        void refreshTasks().catch(() => {});
                    }}
                />
            ) : null}
            {officialProvider ? (
                <AudioVoiceLibraryModal
                    open={libraryOpen}
                    provider={officialProvider}
                    model={currentModel}
                    catalog={officialCatalogData}
                    catalogVersion={officialCatalogVersion}
                    catalogSyncedAt={officialCatalogSyncedAt}
                    scopeKey={currentUser?.id || "guest"}
                    profiles={voiceProfiles}
                    tasks={voiceTasks}
                    theme={theme}
                    onClose={() => setLibraryOpen(false)}
                    onSelect={selectFromLibrary}
                    onRefreshProfiles={refreshProfiles}
                    onRefreshTasks={refreshTasks}
                    onRefreshTask={refreshVoiceTask}
                    onFavoriteProfile={favoriteProfile}
                    onRenameProfile={renameProfile}
                    onDeleteProfile={deleteProfile}
                />
            ) : null}
        </ImageSettingsTheme>
    );
}
