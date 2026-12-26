import { useEffect, useMemo, useState } from "react";
import { Button, Input, Modal, Segmented, Select } from "antd";
import { Clock3, Mic2, Pencil, RefreshCw, Search, Star, Trash2 } from "lucide-react";
import { AudioVoiceSampleButton } from "@/components/audio-voice-sample-button";
import type { CanvasTheme } from "@/lib/canvas-theme";
import type { OfficialAudioVoice } from "@/services/api/audio";
import type { AudioVoiceCloneTask, AudioVoiceProfile } from "@/services/api/audio-voice-clones";

type VoiceLibraryTab = "official" | "mine" | "tasks";

type AudioVoiceLibraryModalProps = {
    open: boolean;
    provider: string;
    model: string;
    catalog: OfficialAudioVoice[];
    catalogVersion?: number;
    catalogSyncedAt?: string;
    scopeKey?: string;
    profiles: AudioVoiceProfile[];
    tasks: AudioVoiceCloneTask[];
    theme: CanvasTheme;
    onClose: () => void;
    onSelect: (voiceValue: string, label: string) => void;
    onRefreshProfiles: () => void | Promise<void>;
    onRefreshTasks: () => void | Promise<void>;
    onRefreshTask: (task: AudioVoiceCloneTask) => Promise<void>;
    onFavoriteProfile: (profile: AudioVoiceProfile, favorite: boolean) => Promise<void>;
    onRenameProfile: (profile: AudioVoiceProfile, name: string) => Promise<void>;
    onDeleteProfile: (profile: AudioVoiceProfile) => Promise<void>;
};

const providerLabels: Record<string, string> = { doubao: "豆包", aliyun: "阿里", tencent: "腾讯" };
const tierLabels: Record<string, string> = {
    super_natural_2: "超自然 2.0",
    super_natural_1: "超自然 1.0",
    large_model: "大模型",
    premium: "精品",
    clone_2: "复刻 2.0",
    clone_1: "复刻 1.0",
    clone_basic: "复刻基础",
    tts_2: "TTS 2.0",
    default: "其他",
};
const taskStatusLabels: Record<AudioVoiceCloneTask["status"], string> = { processing: "处理中", ready: "已完成", failed: "失败" };
const FAVORITES_KEY = "yingce.audio-voice.favorites";
const RECENT_KEY = "yingce.audio-voice.recent";

function scopedPreferenceKey(base: string, scopeKey?: string) {
    return `${base}:${scopeKey || "guest"}`;
}

function readLocalStrings(key: string) {
    if (typeof window === "undefined") return [];
    try {
        const parsed = JSON.parse(window.localStorage.getItem(key) || "[]");
        return Array.isArray(parsed) ? parsed.filter((item): item is string => typeof item === "string").slice(0, 64) : [];
    } catch {
        return [];
    }
}

function writeLocalStrings(key: string, values: string[]) {
    if (typeof window === "undefined") return;
    try {
        window.localStorage.setItem(key, JSON.stringify(values.slice(0, 64)));
    } catch {
        // 本地收藏仅用于界面偏好，存储不可用时不影响音色选择。
    }
}

function inferGender(voice: Pick<OfficialAudioVoice, "gender" | "trait" | "scene" | "label" | "name">) {
    const explicit = String(voice.gender || "")
        .trim()
        .toLowerCase();
    if (["male", "男", "男声"].includes(explicit)) return "male";
    if (["female", "女", "女声"].includes(explicit)) return "female";
    const text = [voice.trait, voice.scene, voice.label, voice.name].filter(Boolean).join(" ");
    if (text.includes("女") || text.includes("女孩") || text.includes("妈妈") || text.includes("姐")) return "female";
    if (text.includes("男") || text.includes("男孩") || text.includes("爸爸") || text.includes("叔")) return "male";
    return "";
}

function inferAge(voice: Pick<OfficialAudioVoice, "age" | "label" | "trait">) {
    if (voice.age?.trim()) return voice.age.trim();
    return /(\d+\s*[~～-]\s*\d+\s*岁|\d+\s*岁)/u.exec(`${voice.label || ""} ${voice.trait || ""}`)?.[1] || "";
}

function voiceTier(voice: OfficialAudioVoice) {
    if (voice.tier) return voice.tier;
    const text = [voice.voiceType, voice.label, voice.scene].filter(Boolean).join(" ");
    if (text.includes("2.0") && text.includes("超自然")) return "super_natural_2";
    if (text.includes("超自然")) return "super_natural_1";
    if (text.includes("大模型")) return "large_model";
    if (text.includes("精品")) return "premium";
    return "";
}

function voiceSearchText(voice: OfficialAudioVoice) {
    return [voice.search, voice.value, voice.voiceId, voice.label, voice.name, voice.scene, voice.language, voice.trait, voice.voiceType, voice.age, voice.tier].filter(Boolean).join(" ").toLowerCase();
}

function formatCredits(value?: number) {
    return (Number(value || 0) / 1_000_000).toLocaleString("zh-CN", { maximumFractionDigits: 6 });
}

function profileProvider(profile: AudioVoiceProfile) {
    return String(profile.providerData?.provider || profile.provider || "")
        .trim()
        .toLowerCase();
}

function profileVoiceValue(profile: AudioVoiceProfile) {
    return String(profile.providerData?.voiceValue || profile.voiceKey || "").trim();
}

function profileMatchesModel(profile: AudioVoiceProfile, model: string) {
    if (!model) return true;
    const models = [profile.targetModel, ...(profile.compatibleModels || [])].filter(Boolean).map((item) => String(item).trim());
    return !models.length || models.includes(model);
}

export function AudioVoiceLibraryModal({
    open,
    provider,
    model,
    catalog,
    catalogVersion,
    catalogSyncedAt,
    scopeKey,
    profiles,
    tasks,
    theme,
    onClose,
    onSelect,
    onRefreshProfiles,
    onRefreshTasks,
    onRefreshTask,
    onFavoriteProfile,
    onRenameProfile,
    onDeleteProfile,
}: AudioVoiceLibraryModalProps) {
    const [tab, setTab] = useState<VoiceLibraryTab>("official");
    const [query, setQuery] = useState("");
    const [language, setLanguage] = useState("");
    const [gender, setGender] = useState("");
    const [scene, setScene] = useState("");
    const [age, setAge] = useState("");
    const [tier, setTier] = useState("");
    const [sort, setSort] = useState<"default" | "recent" | "name">("default");
    const [onlyFavorites, setOnlyFavorites] = useState(false);
    const favoriteKey = scopedPreferenceKey(FAVORITES_KEY, scopeKey);
    const recentKey = scopedPreferenceKey(RECENT_KEY, scopeKey);
    const [favorites, setFavorites] = useState<string[]>(() => readLocalStrings(favoriteKey));
    const [recent, setRecent] = useState<string[]>(() => readLocalStrings(recentKey));
    const [busyId, setBusyId] = useState("");
    const [editingId, setEditingId] = useState("");
    const [editingName, setEditingName] = useState("");
    const [deletingId, setDeletingId] = useState("");
    const [error, setError] = useState("");

    useEffect(() => {
        setFavorites(readLocalStrings(favoriteKey));
        setRecent(readLocalStrings(recentKey));
    }, [favoriteKey, recentKey]);

    const favoriteSet = useMemo(() => new Set(favorites), [favorites]);
    const recentIndex = useMemo(() => new Map(recent.map((value, index) => [value, index])), [recent]);
    const languageOptions = useMemo(() => Array.from(new Set(catalog.map((item) => item.language).filter(Boolean))).sort() as string[], [catalog]);
    const sceneOptions = useMemo(() => Array.from(new Set(catalog.map((item) => item.scene).filter(Boolean))).sort() as string[], [catalog]);
    const ageOptions = useMemo(() => Array.from(new Set(catalog.map(inferAge).filter(Boolean))).sort() as string[], [catalog]);
    const tierOptions = useMemo(() => Array.from(new Set(catalog.map(voiceTier).filter(Boolean))).sort() as string[], [catalog]);
    const filteredCatalog = useMemo(() => {
        const keyword = query.trim().toLowerCase();
        const filtered = catalog.filter((item) => {
            const itemTier = voiceTier(item);
            const itemGender = inferGender(item);
            if (keyword && !voiceSearchText(item).includes(keyword)) return false;
            if (language && item.language !== language) return false;
            if (gender && itemGender !== gender) return false;
            if (scene && item.scene !== scene) return false;
            if (age && inferAge(item) !== age) return false;
            if (tier && itemTier !== tier) return false;
            if (onlyFavorites && !favoriteSet.has(item.value)) return false;
            return true;
        });
        return [...filtered].sort((left, right) => {
            if (sort === "recent") return (recentIndex.get(left.value) ?? Number.MAX_SAFE_INTEGER) - (recentIndex.get(right.value) ?? Number.MAX_SAFE_INTEGER);
            if (sort === "name") return left.label.localeCompare(right.label, "zh-CN");
            return 0;
        });
    }, [age, catalog, favoriteSet, gender, language, onlyFavorites, query, recentIndex, scene, sort, tier]);
    const mineProfiles = useMemo(() => {
        const keyword = query.trim().toLowerCase();
        return profiles
            .filter((profile) => profile.status === "active" && profileProvider(profile) === provider && profileMatchesModel(profile, model))
            .filter((profile) => !onlyFavorites || profile.favorite)
            .filter((profile) => !keyword || [profile.name, profile.language, profile.timbre, profile.targetModel, profile.voiceKey].filter(Boolean).join(" ").toLowerCase().includes(keyword))
            .sort((left, right) => {
                if (sort === "recent") return new Date(right.lastUsedAt || 0).getTime() - new Date(left.lastUsedAt || 0).getTime();
                if (sort === "name") return left.name.localeCompare(right.name, "zh-CN");
                return Number(Boolean(right.favorite)) - Number(Boolean(left.favorite)) || new Date(right.updatedAt || right.createdAt || 0).getTime() - new Date(left.updatedAt || left.createdAt || 0).getTime();
            });
    }, [model, onlyFavorites, profiles, provider, query, sort]);

    const choose = (value: string, label: string) => {
        const next = [value, ...recent.filter((item) => item !== value)].slice(0, 24);
        setRecent(next);
        writeLocalStrings(recentKey, next);
        onSelect(value, label);
        onClose();
    };

    const toggleFavorite = (value: string) => {
        const next = favoriteSet.has(value) ? favorites.filter((item) => item !== value) : [value, ...favorites];
        setFavorites(next);
        writeLocalStrings(favoriteKey, next);
    };

    const run = async (id: string, action: () => Promise<void>) => {
        setBusyId(id);
        setError("");
        try {
            await action();
        } catch (reason) {
            setError(reason instanceof Error ? reason.message : "操作失败，请稍后重试");
        } finally {
            setBusyId("");
        }
    };

    const cardStyle = { borderColor: theme.node.stroke, background: theme.node.panel, color: theme.node.text };
    const mutedStyle = { color: theme.node.muted };

    return (
        <Modal open={open} title="音色库" width={820} footer={null} destroyOnHidden onCancel={onClose} styles={{ body: { color: theme.node.text } }}>
            <div className="space-y-3" style={{ color: theme.node.text }}>
                <div className="flex flex-wrap items-center justify-between gap-2">
                    <Segmented<VoiceLibraryTab>
                        value={tab}
                        onChange={setTab}
                        options={[
                            { label: `官方音色 ${catalog.length}`, value: "official" },
                            { label: `我的音色 ${mineProfiles.length}`, value: "mine" },
                            { label: `复刻任务 ${tasks.length}`, value: "tasks" },
                        ]}
                    />
                    <div className="flex items-center gap-2">
                        <Input
                            allowClear
                            value={query}
                            prefix={<Search className="size-3.5" />}
                            placeholder={tab === "official" ? "搜索名称、场景、语种或音色 ID" : tab === "mine" ? "搜索我的音色" : "搜索复刻任务"}
                            onChange={(event) => setQuery(event.target.value)}
                            style={{ width: 240 }}
                        />
                        {tab !== "tasks" ? (
                            <Button icon={<Star className={`size-3.5 ${onlyFavorites ? "fill-current" : ""}`} />} aria-pressed={onlyFavorites} onClick={() => setOnlyFavorites((value) => !value)}>
                                收藏
                            </Button>
                        ) : null}
                    </div>
                </div>
                {tab !== "tasks" ? (
                    <div className="grid grid-cols-2 gap-2 sm:grid-cols-3 lg:grid-cols-6">
                        {tab === "official" ? (
                            <>
                                <Select showSearch optionFilterProp="label" allowClear value={language || undefined} placeholder="语言" options={languageOptions.map((value) => ({ value, label: value }))} onChange={(value) => setLanguage(value || "")} />
                                <Select
                                    allowClear
                                    value={gender || undefined}
                                    placeholder="性别"
                                    options={[
                                        { value: "female", label: "女声" },
                                        { value: "male", label: "男声" },
                                    ]}
                                    onChange={(value) => setGender(value || "")}
                                />
                                <Select showSearch optionFilterProp="label" allowClear value={scene || undefined} placeholder="场景" options={sceneOptions.map((value) => ({ value, label: value }))} onChange={(value) => setScene(value || "")} />
                                <Select showSearch optionFilterProp="label" allowClear value={age || undefined} placeholder="年龄" options={ageOptions.map((value) => ({ value, label: value }))} onChange={(value) => setAge(value || "")} />
                                <Select
                                    showSearch
                                    optionFilterProp="label"
                                    allowClear
                                    value={tier || undefined}
                                    placeholder="音色档位"
                                    options={tierOptions.map((value) => ({ value, label: tierLabels[value] || value }))}
                                    onChange={(value) => setTier(value || "")}
                                />
                            </>
                        ) : null}
                        <Select
                            value={sort}
                            aria-label="排序方式"
                            options={[
                                { value: "default", label: "默认排序" },
                                { value: "recent", label: "最近使用" },
                                { value: "name", label: "按名称" },
                            ]}
                            onChange={setSort}
                        />
                    </div>
                ) : null}
                {error ? (
                    <p role="alert" className="m-0 text-xs" style={{ color: theme.accent.danger }}>
                        {error}
                    </p>
                ) : null}
                {tab === "official" ? (
                    <>
                        <div className="grid max-h-[58vh] grid-cols-1 gap-2 overflow-y-auto pr-1 sm:grid-cols-2">
                            {filteredCatalog.map((voice) => {
                                const itemTier = voiceTier(voice);
                                const itemGender = inferGender(voice);
                                return (
                                    <article key={voice.value} className="rounded-lg border p-3" style={cardStyle}>
                                        <div className="flex items-start justify-between gap-2">
                                            <div className="min-w-0">
                                                <h3 className="m-0 truncate text-sm font-medium" title={voice.label}>
                                                    {voice.name || voice.label}
                                                </h3>
                                                <p className="m-0 mt-1 line-clamp-2 text-xs leading-5" style={mutedStyle}>
                                                    {voice.label}
                                                </p>
                                            </div>
                                            <Button
                                                type="text"
                                                size="small"
                                                aria-label={`${favoriteSet.has(voice.value) ? "取消收藏" : "收藏"} ${voice.name || voice.label}`}
                                                icon={<Star className={`size-3.5 ${favoriteSet.has(voice.value) ? "fill-current" : ""}`} />}
                                                onClick={() => toggleFavorite(voice.value)}
                                            />
                                        </div>
                                        <div className="mt-2 flex flex-wrap gap-1.5 text-[11px]" style={mutedStyle}>
                                            {itemTier ? <span>{tierLabels[itemTier] || itemTier}</span> : null}
                                            {itemGender ? <span>{itemGender === "female" ? "女声" : "男声"}</span> : null}
                                            {voice.language ? <span>{voice.language}</span> : null}
                                            {voice.scene ? <span>{voice.scene}</span> : null}
                                        </div>
                                        <div className="mt-3 flex items-center justify-between gap-2">
                                            <div>
                                                {voice.sampleUrl ? (
                                                    <AudioVoiceSampleButton url={voice.sampleUrl} label={voice.name || voice.label} />
                                                ) : (
                                                    <span className="text-xs" style={mutedStyle}>
                                                        暂无官方试听
                                                    </span>
                                                )}
                                            </div>
                                            <Button size="small" type="primary" onClick={() => choose(voice.value, voice.label)}>
                                                使用
                                            </Button>
                                        </div>
                                    </article>
                                );
                            })}
                        </div>
                        {!filteredCatalog.length ? (
                            <p className="py-10 text-center text-sm" style={mutedStyle}>
                                没有符合筛选条件的官方音色
                            </p>
                        ) : null}
                        <p className="m-0 text-xs" style={mutedStyle}>
                            {catalogVersion ? `官方目录 v${catalogVersion}` : "官方音色目录"}
                            {catalogSyncedAt ? ` · 同步于 ${new Date(catalogSyncedAt).toLocaleString("zh-CN")}` : ""}
                            {model ? ` · 当前模型 ${model}` : ""}
                        </p>
                    </>
                ) : null}
                {tab === "mine" ? (
                    <>
                        <div className="mb-2 flex justify-end">
                            <Button
                                size="small"
                                icon={<RefreshCw className="size-3.5" />}
                                loading={busyId === "profiles"}
                                onClick={() =>
                                    void run("profiles", async () => {
                                        await onRefreshProfiles();
                                    })
                                }
                            >
                                刷新
                            </Button>
                        </div>
                        <div className="grid max-h-[58vh] grid-cols-1 gap-2 overflow-y-auto pr-1 sm:grid-cols-2">
                            {mineProfiles.map((profile) => {
                                const value = profileVoiceValue(profile);
                                const editing = editingId === profile.id;
                                return (
                                    <article key={profile.id} className="rounded-lg border p-3" style={cardStyle}>
                                        <div className="flex items-start justify-between gap-2">
                                            <div className="min-w-0 flex-1">
                                                {editing ? (
                                                    <div className="flex gap-1">
                                                        <Input
                                                            size="small"
                                                            value={editingName}
                                                            maxLength={80}
                                                            onChange={(event) => setEditingName(event.target.value)}
                                                            onPressEnter={() =>
                                                                void run(profile.id, () =>
                                                                    onRenameProfile(profile, editingName.trim()).then(() => {
                                                                        setEditingId("");
                                                                    }),
                                                                )
                                                            }
                                                        />
                                                        <Button
                                                            size="small"
                                                            type="primary"
                                                            loading={busyId === profile.id}
                                                            onClick={() =>
                                                                void run(profile.id, () =>
                                                                    onRenameProfile(profile, editingName.trim()).then(() => {
                                                                        setEditingId("");
                                                                    }),
                                                                )
                                                            }
                                                        >
                                                            保存
                                                        </Button>
                                                    </div>
                                                ) : (
                                                    <>
                                                        <h3 className="m-0 truncate text-sm font-medium">{profile.name}</h3>
                                                        <p className="m-0 mt-1 text-xs" style={mutedStyle}>
                                                            {providerLabels[provider] || provider} · {profile.targetModel || model || "通用模型"}
                                                            {profile.language ? ` · ${profile.language}` : ""}
                                                        </p>
                                                    </>
                                                )}
                                            </div>
                                            <Button
                                                type="text"
                                                size="small"
                                                aria-label={profile.favorite ? `取消收藏 ${profile.name}` : `收藏 ${profile.name}`}
                                                icon={<Star className={`size-3.5 ${profile.favorite ? "fill-current" : ""}`} />}
                                                onClick={() => void run(`favorite:${profile.id}`, () => onFavoriteProfile(profile, !profile.favorite))}
                                            />
                                        </div>
                                        <div className="mt-3 flex flex-wrap items-center justify-between gap-2">
                                            <div>
                                                {profile.demoAudioUrl ? (
                                                    <AudioVoiceSampleButton url={profile.demoAudioUrl} label={profile.name} />
                                                ) : (
                                                    <span className="text-xs" style={mutedStyle}>
                                                        暂无试听
                                                    </span>
                                                )}
                                            </div>
                                            <div className="flex gap-1">
                                                <Button
                                                    type="text"
                                                    size="small"
                                                    aria-label={`重命名 ${profile.name}`}
                                                    icon={<Pencil className="size-3.5" />}
                                                    onClick={() => {
                                                        setEditingId(profile.id);
                                                        setEditingName(profile.name);
                                                    }}
                                                />
                                                {deletingId === profile.id ? (
                                                    <Button danger size="small" loading={busyId === profile.id} onClick={() => void run(profile.id, () => onDeleteProfile(profile).then(() => setDeletingId("")))}>
                                                        确认删除
                                                    </Button>
                                                ) : (
                                                    <Button type="text" danger size="small" aria-label={`删除 ${profile.name}`} icon={<Trash2 className="size-3.5" />} onClick={() => setDeletingId(profile.id)} />
                                                )}
                                                <Button size="small" type="primary" onClick={() => choose(value, profile.name)}>
                                                    使用
                                                </Button>
                                            </div>
                                        </div>
                                    </article>
                                );
                            })}
                        </div>
                        {!mineProfiles.length ? (
                            <p className="py-10 text-center text-sm" style={mutedStyle}>
                                还没有适配当前模型的复刻音色
                            </p>
                        ) : null}
                    </>
                ) : null}
                {tab === "tasks" ? (
                    <>
                        <div className="mb-2 flex justify-end">
                            <Button
                                size="small"
                                icon={<RefreshCw className="size-3.5" />}
                                loading={busyId === "tasks"}
                                onClick={() =>
                                    void run("tasks", async () => {
                                        await onRefreshTasks();
                                    })
                                }
                            >
                                刷新任务
                            </Button>
                        </div>
                        <div className="grid max-h-[58vh] grid-cols-1 gap-2 overflow-y-auto pr-1 sm:grid-cols-2">
                            {tasks
                                .filter((task) => !query.trim() || [task.name, task.provider, task.status, task.voiceValue].filter(Boolean).join(" ").toLowerCase().includes(query.trim().toLowerCase()))
                                .map((task) => (
                                    <article key={task.id} className="rounded-lg border p-3" style={cardStyle}>
                                        <div className="flex items-start justify-between gap-2">
                                            <div className="min-w-0">
                                                <h3 className="m-0 truncate text-sm font-medium">{task.name}</h3>
                                                <p className="m-0 mt-1 text-xs" style={mutedStyle}>
                                                    {providerLabels[task.provider] || task.provider} · {taskStatusLabels[task.status]}
                                                    {task.createdAt ? ` · ${new Date(task.createdAt).toLocaleString("zh-CN")}` : ""}
                                                </p>
                                            </div>
                                            <span className="text-xs" style={mutedStyle}>
                                                {taskStatusLabels[task.status]}
                                            </span>
                                        </div>
                                        {task.error || task.message ? (
                                            <p className="m-0 mt-2 text-xs" style={{ color: task.status === "failed" ? theme.accent.danger : theme.node.muted }}>
                                                {task.error || task.message}
                                            </p>
                                        ) : null}
                                        {task.priceMicrocredits !== undefined || task.chargedMicrocredits !== undefined || task.refundedMicrocredits ? (
                                            <p className="m-0 mt-2 text-xs" style={mutedStyle}>
                                                预授权 {formatCredits(task.priceMicrocredits)} 积分
                                                {task.chargedMicrocredits !== undefined ? ` · 实扣 ${formatCredits(task.chargedMicrocredits)}` : ""}
                                                {task.refundedMicrocredits ? ` · 已退 ${formatCredits(task.refundedMicrocredits)}` : ""}
                                            </p>
                                        ) : null}
                                        <div className="mt-3 flex items-center justify-between gap-2">
                                            <div className="flex items-center gap-1 text-xs" style={mutedStyle}>
                                                <Clock3 className="size-3.5" />
                                                {task.updatedAt ? new Date(task.updatedAt).toLocaleTimeString("zh-CN") : "等待处理"}
                                            </div>
                                            <div className="flex gap-1">
                                                {task.demoAudioUrl ? <AudioVoiceSampleButton url={task.demoAudioUrl} label={task.name} /> : null}
                                                {task.status === "processing" ? (
                                                    <Button size="small" icon={<RefreshCw className="size-3.5" />} loading={busyId === `task:${task.id}`} onClick={() => void run(`task:${task.id}`, () => onRefreshTask(task))}>
                                                        查询
                                                    </Button>
                                                ) : null}
                                                {task.status === "ready" && task.voiceValue ? (
                                                    <Button size="small" type="primary" onClick={() => choose(task.voiceValue!, task.name)}>
                                                        使用
                                                    </Button>
                                                ) : null}
                                            </div>
                                        </div>
                                    </article>
                                ))}
                        </div>
                        {!tasks.length ? (
                            <p className="py-10 text-center text-sm" style={mutedStyle}>
                                暂无声音复刻任务
                            </p>
                        ) : null}
                    </>
                ) : null}
                <div className="flex items-center gap-2 text-xs" style={mutedStyle}>
                    <Mic2 className="size-3.5" />
                    官方音色由管理员同步目录；复刻成功后会保存在“我的音色”并可按当前模型筛选。
                </div>
            </div>
        </Modal>
    );
}
