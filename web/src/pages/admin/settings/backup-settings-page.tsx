import { App, Button, Form, Input, InputNumber, Skeleton, Switch, Table } from "antd";
import { Archive, Cloud, Download, HardDrive, Play, RefreshCw, Save, ShieldCheck } from "lucide-react";
import { useCallback, useEffect, useRef, useState } from "react";

import { downloadAdminBackup, getAdminBackupSettings, getAdminBackupStatus, listAdminBackupRuns, runAdminBackup, testAdminBackupDestination, updateAdminBackupSettings, type BackupRun, type BackupSettings } from "@/services/api/backup";
import { AdminPageFrame } from "../components/admin-shell";
import { AdminStatusBadge, SettingsSectionCard } from "../components/admin-ui";

type BackupFormValues = {
    enabled: boolean;
    cron: string;
    retentionDays: number;
    prefix: string;
    data: boolean;
    imageMedia: boolean;
    videoMedia: boolean;
    audioMedia: boolean;
    provider: "s3" | "volcengine";
    region: string;
    endpoint: string;
    bucket: string;
    accessKeyId: string;
    accessKeySecret: string;
    sessionToken: string;
    pathPrefix: string;
    pathStyle: boolean;
};

export default function BackupSettingsPage() {
    const { message, modal } = App.useApp();
    const [form] = Form.useForm<BackupFormValues>();
    const [setting, setSetting] = useState<BackupSettings | null>(null);
    const [runs, setRuns] = useState<BackupRun[]>([]);
    const [loading, setLoading] = useState(true);
    const [busy, setBusy] = useState(false);
    const [testing, setTesting] = useState(false);
    const [running, setRunning] = useState(false);
    const mountedRef = useRef(true);

    const load = useCallback(
        async (initial = false) => {
            if (initial) setLoading(true);
            try {
                const [settingsResult, runsResult, status] = await Promise.all([getAdminBackupSettings(), listAdminBackupRuns(), getAdminBackupStatus()]);
                if (!mountedRef.current) return;
                setSetting(settingsResult.setting);
                setRuns(runsResult.runs || []);
                setRunning(status.running);
                form.setFieldsValue(toForm(settingsResult.setting));
            } catch (error) {
                if (mountedRef.current) message.error(error instanceof Error ? error.message : "读取备份配置失败");
            } finally {
                if (mountedRef.current && initial) setLoading(false);
            }
        },
        [form, message],
    );

    useEffect(() => {
        mountedRef.current = true;
        void load(true);
        return () => {
            mountedRef.current = false;
        };
    }, [load]);

    useEffect(() => {
        if (!running) return;
        const timer = window.setInterval(() => void load(false), 2500);
        return () => window.clearInterval(timer);
    }, [load, running]);

    const save = async () => {
        if (!setting) return;
        const values = await form.validateFields();
        setBusy(true);
        try {
            const result = await updateAdminBackupSettings(fromForm(values));
            setSetting(result.setting);
            form.setFieldsValue(toForm(result.setting));
            message.success("备份与容灾配置已保存");
        } catch (error) {
            message.error(error instanceof Error ? error.message : "保存备份配置失败");
        } finally {
            setBusy(false);
        }
    };

    const testDestination = async () => {
        setTesting(true);
        try {
            const result = await testAdminBackupDestination();
            message.success(result.message || "备份目标可用");
        } catch (error) {
            message.error(error instanceof Error ? error.message : "备份目标测试失败");
        } finally {
            setTesting(false);
        }
    };

    const startBackup = () => {
        modal.confirm({
            title: "立即运行一次备份？",
            content: "会读取当前数据库和已勾选的媒体范围，并写入备份目标。配置不完整时不会启动。",
            okText: "开始备份",
            cancelText: "取消",
            onOk: async () => {
                try {
                    await runAdminBackup();
                    setRunning(true);
                    message.success("备份任务已启动");
                    await load(false);
                } catch (error) {
                    message.error(error instanceof Error ? error.message : "启动备份失败");
                    throw error;
                }
            },
        });
    };

    const download = async (run: BackupRun) => {
        try {
            const blob = await downloadAdminBackup(run.id);
            const url = URL.createObjectURL(blob);
            const link = document.createElement("a");
            link.href = url;
            link.download = run.objectKey?.split("/").pop() || `open-ai-canvas-backup-${run.id}.tar.gz`;
            link.click();
            window.setTimeout(() => URL.revokeObjectURL(url), 1000);
        } catch (error) {
            message.error(error instanceof Error ? error.message : "下载备份失败");
        }
    };

    if (loading && !setting) {
        return (
            <AdminPageFrame title="备份与容灾" description="用户数据与媒体对象的独立备份" scroll>
                <div className="admin-settings-stack">
                    <Skeleton active paragraph={{ rows: 8 }} />
                </div>
            </AdminPageFrame>
        );
    }

    return (
        <AdminPageFrame title="备份与容灾" description="用户数据与媒体对象的独立备份" scroll>
            <div className="admin-settings-stack">
                <Form form={form} layout="vertical" requiredMark={false} disabled={busy}>
                    <SettingsSectionCard
                        icon={<Archive className="size-4" aria-hidden="true" />}
                        title="自动备份"
                        description="用户数据默认开启；图片、视频、音频可按需加入。备份目标与媒体上传目标相互独立。"
                        status={<AdminStatusBadge label={setting?.enabled ? "自动备份已开启" : "自动备份已关闭"} tone={setting?.enabled ? "success" : "neutral"} />}
                    >
                        <>
                            <div className="grid gap-4 md:grid-cols-3">
                                <Form.Item name="enabled" label="启用自动备份" valuePropName="checked">
                                    <Switch checkedChildren="开启" unCheckedChildren="关闭" />
                                </Form.Item>
                                <Form.Item name="cron" label="定时 Cron" rules={[{ required: true, message: "请输入 Cron 表达式" }]}>
                                    <Input placeholder="0 20 * * *" />
                                </Form.Item>
                                <Form.Item name="retentionDays" label="保留天数" rules={[{ required: true, type: "integer", min: 1, max: 3650 }]}>
                                    <InputNumber min={1} max={3650} className="w-full" />
                                </Form.Item>
                            </div>
                            <Form.Item name="prefix" label="备份前缀" rules={[{ required: true, message: "请输入备份前缀" }]}>
                                <Input placeholder="open-ai-canvas-app-backup" />
                            </Form.Item>
                            <div className="grid gap-3 md:grid-cols-4">
                                <Form.Item name="data" valuePropName="checked">
                                    <ScopeSwitch label="用户数据" hint="用户、积分、画布、工作流、兑换码、订单和系统配置" />
                                </Form.Item>
                                <Form.Item name="imageMedia" valuePropName="checked">
                                    <ScopeSwitch label="图片媒体" hint="服务端已落库的图片资源" />
                                </Form.Item>
                                <Form.Item name="videoMedia" valuePropName="checked">
                                    <ScopeSwitch label="视频媒体" hint="服务端已落库的视频资源" />
                                </Form.Item>
                                <Form.Item name="audioMedia" valuePropName="checked">
                                    <ScopeSwitch label="音频媒体" hint="服务端已落库的音频资源" />
                                </Form.Item>
                            </div>
                        </>
                    </SettingsSectionCard>

                    <SettingsSectionCard
                        icon={<Cloud className="size-4" aria-hidden="true" />}
                        title="S3 / R2 备份目标"
                        description="使用与媒体主存储分离的 Bucket。停用媒体上传不会影响这里的备份。"
                        status={<AdminStatusBadge label={setting?.destination.hasAccessKeySecret ? "密钥已保存" : "待配置"} tone={setting?.destination.hasAccessKeySecret ? "success" : "warning"} />}
                        footer={
                            <div className="flex flex-wrap gap-2">
                                <Button icon={<RefreshCw className="size-4" />} onClick={() => void load(false)}>
                                    刷新
                                </Button>
                                <Button icon={<ShieldCheck className="size-4" />} loading={testing} onClick={() => void testDestination()}>
                                    测试目标
                                </Button>
                                <Button type="primary" icon={<Save className="size-4" />} loading={busy} onClick={() => void save()}>
                                    保存配置
                                </Button>
                            </div>
                        }
                    >
                        <>
                            <div className="grid gap-4 md:grid-cols-4">
                                <Form.Item name="provider" label="存储协议" rules={[{ required: true }]}>
                                    <select className="h-8 w-full rounded-md border border-input bg-background px-3 text-sm">
                                        <option value="s3">S3 / R2</option>
                                        <option value="volcengine">火山引擎 TOS</option>
                                    </select>
                                </Form.Item>
                                <Form.Item name="region" label="Region" extra="R2 可填写 auto">
                                    <Input placeholder="auto" />
                                </Form.Item>
                                <Form.Item name="bucket" label="Bucket" rules={[{ required: true, message: "请输入 Bucket" }]}>
                                    <Input placeholder="infinite-canvas-app-backup" />
                                </Form.Item>
                                <Form.Item name="pathPrefix" label="对象路径前缀">
                                    <Input placeholder="open-ai-canvas" />
                                </Form.Item>
                            </div>
                            <Form.Item name="endpoint" label="Endpoint" rules={[{ required: true, message: "请输入 Endpoint" }]}>
                                <Input placeholder="https://<account>.r2.cloudflarestorage.com" />
                            </Form.Item>
                            <div className="grid gap-4 md:grid-cols-3">
                                <Form.Item name="accessKeyId" label="Access Key ID" rules={[{ required: true, message: "请输入 Access Key ID" }]}>
                                    <Input autoComplete="off" />
                                </Form.Item>
                                <Form.Item name="accessKeySecret" label={`Secret Access Key${setting?.destination.hasAccessKeySecret ? "（已保存）" : ""}`} rules={[{ required: !setting?.destination.hasAccessKeySecret }]}>
                                    <Input.Password autoComplete="new-password" placeholder={setting?.destination.hasAccessKeySecret ? "留空保留原密钥" : ""} />
                                </Form.Item>
                                <Form.Item name="sessionToken" label={`Session Token${setting?.destination.hasSessionToken ? "（已保存）" : ""}`}>
                                    <Input.Password autoComplete="new-password" placeholder="可选，临时凭证使用" />
                                </Form.Item>
                            </div>
                            <Form.Item name="pathStyle" label="Path Style" valuePropName="checked" extra="自托管 S3 通常需要开启；Cloudflare R2 默认自动。">
                                <Switch checkedChildren="强制" unCheckedChildren="自动" />
                            </Form.Item>
                        </>
                    </SettingsSectionCard>

                    <SettingsSectionCard
                        icon={<HardDrive className="size-4" aria-hidden="true" />}
                        title="手动运行与恢复入口"
                        description="手动备份用于验收和切换前快照。恢复需要下载归档后在服务器按 manifest 操作，不在浏览器内直接覆盖数据库。"
                        status={<AdminStatusBadge label={running ? "备份进行中" : "空闲"} tone={running ? "warning" : "neutral"} />}
                        footer={
                            <Button type="primary" danger={running} icon={<Play className="size-4" />} disabled={running || !setting?.destination.hasAccessKeySecret} loading={running} onClick={startBackup}>
                                立即备份
                            </Button>
                        }
                    >
                        <div className="mb-4 rounded-md border border-amber-200 bg-amber-50 p-3 text-sm text-amber-900">下载归档后请先核对 `manifest.json` 与数据库摘要；恢复操作应在停机维护窗口执行，并保留旧数据库回滚点。</div>
                        <Table<BackupRun>
                            rowKey="id"
                            size="small"
                            pagination={false}
                            dataSource={runs}
                            locale={{ emptyText: "暂无备份记录" }}
                            columns={[
                                { title: "开始时间", dataIndex: "startedAt", render: (value) => formatTime(value) },
                                { title: "触发", dataIndex: "trigger" },
                                { title: "状态", dataIndex: "status", render: (value) => <AdminStatusBadge label={statusLabel(value)} tone={value === "success" ? "success" : value === "failed" ? "error" : value === "partial" ? "warning" : "info"} /> },
                                { title: "大小", dataIndex: "totalBytes", render: (value) => formatBytes(value) },
                                { title: "媒体", render: (_, run) => `${run.imageCount} 图 / ${run.videoCount} 视频 / ${run.audioCount} 音频` },
                                { title: "说明", dataIndex: "error", render: (value, run) => value || run.message || "-" },
                                {
                                    title: "操作",
                                    width: 100,
                                    render: (_, run) =>
                                        run.objectKey ? (
                                            <Button size="small" icon={<Download className="size-3.5" />} onClick={() => void download(run)}>
                                                下载
                                            </Button>
                                        ) : null,
                                },
                            ]}
                        />
                    </SettingsSectionCard>
                </Form>
            </div>
        </AdminPageFrame>
    );
}

function ScopeSwitch({ label, hint, checked, onChange }: { label: string; hint: string; checked?: boolean; onChange?: (value: boolean) => void }) {
    return (
        <div className="flex items-start justify-between gap-3 rounded-md border p-3">
            <div>
                <strong className="block text-sm">{label}</strong>
                <span className="text-xs text-muted-foreground">{hint}</span>
            </div>
            <Switch size="small" checked={Boolean(checked)} onChange={onChange} />
        </div>
    );
}

function toForm(setting: BackupSettings): BackupFormValues {
    return {
        enabled: setting.enabled,
        cron: setting.cron || "0 20 * * *",
        retentionDays: setting.retentionDays || 14,
        prefix: setting.prefix || "open-ai-canvas-app-backup",
        data: setting.scope.data !== false,
        imageMedia: setting.scope.imageMedia === true,
        videoMedia: setting.scope.videoMedia === true,
        audioMedia: setting.scope.audioMedia === true,
        provider: setting.destination.provider === "volcengine" ? "volcengine" : "s3",
        region: setting.destination.region || "auto",
        endpoint: setting.destination.endpoint || "",
        bucket: setting.destination.bucket || "",
        accessKeyId: setting.destination.accessKeyId || "",
        accessKeySecret: "",
        sessionToken: "",
        pathPrefix: setting.destination.pathPrefix || "open-ai-canvas",
        pathStyle: setting.destination.pathStyle === true,
    };
}

function fromForm(values: BackupFormValues) {
    return {
        enabled: values.enabled,
        cron: values.cron,
        retentionDays: values.retentionDays,
        prefix: values.prefix,
        scope: { data: values.data, imageMedia: values.imageMedia, videoMedia: values.videoMedia, audioMedia: values.audioMedia },
        destination: {
            enabled: true,
            provider: values.provider,
            region: values.region,
            endpoint: values.endpoint,
            bucket: values.bucket,
            accessKeyId: values.accessKeyId,
            accessKeySecret: values.accessKeySecret || undefined,
            sessionToken: values.sessionToken || undefined,
            hasAccessKeySecret: Boolean(values.accessKeySecret),
            hasSessionToken: Boolean(values.sessionToken),
            pathPrefix: values.pathPrefix,
            pathStyle: values.pathStyle,
        },
    };
}

function formatBytes(value: number) {
    if (!value) return "0 B";
    const units = ["B", "KiB", "MiB", "GiB"];
    let size = value;
    let index = 0;
    while (size >= 1024 && index < units.length - 1) {
        size /= 1024;
        index++;
    }
    return `${size.toFixed(index ? 1 : 0)} ${units[index]}`;
}

function formatTime(value: string) {
    const date = new Date(value);
    return Number.isNaN(date.getTime()) ? "-" : date.toLocaleString("zh-CN", { hour12: false });
}

function statusLabel(value: string) {
    return value === "running" ? "进行中" : value === "success" ? "成功" : value === "partial" ? "部分成功" : value === "failed" ? "失败" : value;
}
