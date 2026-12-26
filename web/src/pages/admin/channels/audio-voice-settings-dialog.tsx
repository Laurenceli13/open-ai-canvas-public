import { App, Alert, Button, InputNumber, Spin, Switch } from "antd";
import { RefreshCw } from "lucide-react";
import { useEffect, useState } from "react";
import { AdminModal } from "@/pages/admin/ui/overlays";
import { getAdminAudioVoiceClonePolicy, listAdminAudioVoiceCatalogs, syncAdminAudioVoiceCatalog, updateAdminAudioVoiceClonePolicy, type AudioVoiceCatalogSummary, type AudioVoiceClonePolicy } from "@/services/api/audio-voice-admin";

const providers = [
    { id: "doubao", label: "豆包语音合成 2.0" },
    { id: "aliyun", label: "阿里云 CosyVoice" },
    { id: "tencent", label: "腾讯云 TTS" },
] as const;

function changeSummary(item: AudioVoiceCatalogSummary) {
    const changes = item.pendingChanges;
    return `新增 ${changes.added.length} · 删除 ${changes.removed.length} · 改名 ${changes.renamed.length} · 更新 ${changes.updated?.length || 0}`;
}

export function AudioVoiceSettingsDialog({ onClose }: { onClose: () => void }) {
    const { message } = App.useApp();
    const [catalogs, setCatalogs] = useState<AudioVoiceCatalogSummary[]>([]);
    const [policy, setPolicy] = useState<AudioVoiceClonePolicy | null>(null);
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState("");
    const [syncing, setSyncing] = useState<string>("");
    const [saving, setSaving] = useState(false);

    const load = async () => {
        setLoading(true);
        setError("");
        try {
            const [catalogResult, policyResult] = await Promise.all([listAdminAudioVoiceCatalogs(), getAdminAudioVoiceClonePolicy()]);
            setCatalogs(catalogResult.providers);
            setPolicy(policyResult);
        } catch (reason) {
            setError(reason instanceof Error ? reason.message : "读取音频音色设置失败");
        } finally {
            setLoading(false);
        }
    };

    useEffect(() => {
        void load();
    }, []);

    const sync = async (provider: AudioVoiceCatalogSummary["provider"]) => {
        setSyncing(provider);
        try {
            const result = await syncAdminAudioVoiceCatalog(provider);
            setCatalogs((current) => current.map((item) => (item.provider === provider ? { ...result, pendingChanges: { added: [], removed: [], renamed: [] } } : item)));
            const changes = result.pendingChanges;
            message.success(changes.added.length || changes.removed.length || changes.renamed.length || changes.updated?.length ? `同步完成：${changeSummary(result)}` : "官方音色已是最新版本");
        } catch (reason) {
            message.error(reason instanceof Error ? reason.message : "同步官方音色失败");
        } finally {
            setSyncing("");
        }
    };

    const save = async () => {
        if (!policy) return;
        setSaving(true);
        try {
            const next = await updateAdminAudioVoiceClonePolicy(policy);
            setPolicy(next);
            message.success("声音复刻开放策略已保存");
        } catch (reason) {
            message.error(reason instanceof Error ? reason.message : "保存声音复刻策略失败");
        } finally {
            setSaving(false);
        }
    };

    return (
        <AdminModal open title="音频音色与复刻" width={720} onCancel={onClose} footer={null}>
            <div className="space-y-6 py-1">
                {loading ? (
                    <div className="flex min-h-48 items-center justify-center">
                        <Spin />
                    </div>
                ) : error ? (
                    <Alert
                        type="error"
                        showIcon
                        message={error}
                        action={
                            <Button size="small" onClick={() => void load()}>
                                重试
                            </Button>
                        }
                    />
                ) : (
                    <>
                        <section className="space-y-3">
                            <div>
                                <h3 className="text-sm font-semibold">官方音色目录</h3>
                                <p className="mt-1 text-xs text-muted-foreground">目录随版本内置，点击同步后才会更新当前线上版本。</p>
                            </div>
                            <div className="divide-y rounded-lg border">
                                {providers.map((provider) => {
                                    const item = catalogs.find((catalog) => catalog.provider === provider.id);
                                    if (!item) return null;
                                    return (
                                        <div key={provider.id} className="flex flex-wrap items-center gap-3 px-3 py-3">
                                            <div className="min-w-0 flex-1">
                                                <div className="flex flex-wrap items-center gap-2 text-sm font-medium">
                                                    <span>{provider.label}</span>
                                                    <span className="text-xs font-normal text-muted-foreground">
                                                        v{item.version} · {item.voiceCount} 个音色
                                                    </span>
                                                    {item.hasUpdate ? <span className="text-xs text-amber-600">{changeSummary(item)}</span> : null}
                                                </div>
                                                <p className="mt-1 text-xs text-muted-foreground">
                                                    来源 {item.sourceVersion} · 上次同步 {new Date(item.syncedAt).toLocaleString("zh-CN", { hour12: false })}
                                                </p>
                                            </div>
                                            <Button size="small" icon={<RefreshCw className={syncing === provider.id ? "size-3.5 animate-spin" : "size-3.5"} />} loading={syncing === provider.id} onClick={() => void sync(provider.id)}>
                                                {item.hasUpdate ? "同步更新" : "检查更新"}
                                            </Button>
                                        </div>
                                    );
                                })}
                            </div>
                        </section>

                        <section className="space-y-3">
                            <div>
                                <h3 className="text-sm font-semibold">普通用户声音复刻</h3>
                                <p className="mt-1 text-xs text-muted-foreground">复刻费用在模型价格档的“声音复刻”计费项中配置；管理员始终可以创建。</p>
                            </div>
                            {policy ? (
                                <div className="divide-y rounded-lg border">
                                    {providers.map((provider) => {
                                        const value = policy.providers[provider.id];
                                        return (
                                            <div key={provider.id} className="grid grid-cols-[minmax(0,1fr)_auto_180px] items-center gap-3 px-3 py-3">
                                                <span className="text-sm font-medium">{provider.label}</span>
                                                <Switch
                                                    aria-label={`允许普通用户使用${provider.label}声音复刻`}
                                                    checked={value.enabled}
                                                    onChange={(enabled) =>
                                                        setPolicy({
                                                            ...policy,
                                                            providers: { ...policy.providers, [provider.id]: { ...value, enabled } },
                                                        })
                                                    }
                                                />
                                                <label className="flex items-center justify-end gap-2 text-xs text-muted-foreground">
                                                    每用户上限
                                                    <InputNumber
                                                        aria-label={`${provider.label}每用户音色上限`}
                                                        className="w-24"
                                                        min={0}
                                                        max={1000}
                                                        precision={0}
                                                        value={value.maxVoicesPerUser}
                                                        onChange={(maxVoicesPerUser) =>
                                                            setPolicy({
                                                                ...policy,
                                                                providers: { ...policy.providers, [provider.id]: { ...value, maxVoicesPerUser: maxVoicesPerUser ?? 0 } },
                                                            })
                                                        }
                                                    />
                                                    个
                                                </label>
                                            </div>
                                        );
                                    })}
                                </div>
                            ) : null}
                        </section>
                    </>
                )}
            </div>
            <div className="mt-5 flex justify-end gap-2 border-t pt-4">
                <Button onClick={onClose}>关闭</Button>
                {policy ? (
                    <Button type="primary" loading={saving} onClick={() => void save()}>
                        保存复刻策略
                    </Button>
                ) : null}
            </div>
        </AdminModal>
    );
}
