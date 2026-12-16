import { App, Button, Form, Input, InputNumber, Progress, Skeleton } from "antd";
import { useQueryClient } from "@tanstack/react-query";
import { useEffect, useState } from "react";

import { accountFileStorageUsageQueryKey, accountStorageMeter, accountStorageStateMessage, formatStorageCapacity, formatStorageDate, formatStorageDuration } from "@/lib/account-storage-usage";
import { clearAdminUserStorageLimit, getAdminUserStorage, grantAdminUserStorage, revokeAdminStorageGrant, setAdminUserStorageLimit, storageGrantActive, type AdminUserStorage, type UserStorageGrant } from "@/services/api/storage-grants";

import { AdminDataTable, AdminStatusBadge, AdminTableEmpty } from "./admin-ui";

type GrantFormValues = { storageGB: number; durationDays: number; note?: string };
type LimitFormValues = { limitGB?: number; note?: string };

/** 管理端查看用户有效文件容量、赠送与撤销扩容。撤销后已用超额同样进入 7 天宽限期。 */
export function AdminUserStoragePanel({ userId }: { userId: string }) {
    const { message, modal } = App.useApp();
    const queryClient = useQueryClient();
    const [form] = Form.useForm<GrantFormValues>();
    const [limitForm] = Form.useForm<LimitFormValues>();
    const [data, setData] = useState<AdminUserStorage | null>(null);
    const [loading, setLoading] = useState(false);
    const [granting, setGranting] = useState(false);
    const [savingLimit, setSavingLimit] = useState(false);

    const load = async () => {
        setLoading(true);
        try {
            const next = await getAdminUserStorage(userId);
            setData(next);
            limitForm.setFieldsValue({ limitGB: next.limit ? next.limit.bytes / 1024 ** 3 : undefined, note: next.limit?.note || "" });
        } catch (error) {
            message.error(error instanceof Error ? error.message : "读取存储空间失败");
        } finally {
            setLoading(false);
        }
    };

    useEffect(() => {
        setData(null);
        form.setFieldsValue({ storageGB: 10, durationDays: 30, note: "" });
        limitForm.setFieldsValue({ limitGB: undefined, note: "" });
        void load();
    }, [userId]);

    const grant = async () => {
        const values = await form.validateFields();
        setGranting(true);
        try {
            await grantAdminUserStorage(userId, { bytes: values.storageGB * 1024 ** 3, durationDays: values.durationDays || 0, note: values.note?.trim() });
            message.success("已赠送存储空间");
            await load();
        } catch (error) {
            message.error(error instanceof Error ? error.message : "赠送存储空间失败");
        } finally {
            setGranting(false);
        }
    };

    const revoke = (item: UserStorageGrant) => {
        let reason = "";
        modal.confirm({
            title: `撤销 ${formatStorageCapacity(item.bytes)} 扩容？`,
            content: (
                <div className="space-y-2">
                    <p className="text-sm text-foreground/60">撤销后立即减少该用户的有效容量；如已用超出新容量，将进入 7 天宽限期后只读。</p>
                    <Input.TextArea rows={3} maxLength={500} placeholder="撤销原因（必填），例如：线下退款" onChange={(event) => (reason = event.target.value)} />
                </div>
            ),
            okText: "撤销",
            okButtonProps: { danger: true },
            onOk: async () => {
                if (!reason.trim()) {
                    message.error("请填写撤销原因");
                    throw new Error("missing reason");
                }
                await revokeAdminStorageGrant(item.id, reason.trim());
                message.success("已撤销扩容");
                await load();
            },
        });
    };

    const saveLimit = async () => {
        const values = await limitForm.validateFields();
        if (!values.limitGB) return;
        setSavingLimit(true);
        try {
            await setAdminUserStorageLimit(userId, {
                bytes: Math.round(values.limitGB * 1024 ** 3),
                note: values.note?.trim(),
            });
            message.success("个人容量上限已保存");
            await load();
            void queryClient.invalidateQueries({ queryKey: accountFileStorageUsageQueryKey });
        } catch (error) {
            message.error(error instanceof Error ? error.message : "保存个人容量上限失败");
        } finally {
            setSavingLimit(false);
        }
    };

    const clearLimit = () => {
        modal.confirm({
            title: "清除个人容量上限？",
            content: "清除后，该账号恢复为“全局基础容量 + 生效扩容”的有效容量；如当前用量超出恢复后的容量，将进入 7 天宽限期。",
            okText: "清除上限",
            cancelText: "取消",
            okButtonProps: { danger: true },
            onOk: async () => {
                setSavingLimit(true);
                try {
                    await clearAdminUserStorageLimit(userId);
                    message.success("个人容量上限已清除");
                    await load();
                    void queryClient.invalidateQueries({ queryKey: accountFileStorageUsageQueryKey });
                } catch (error) {
                    message.error(error instanceof Error ? error.message : "清除个人容量上限失败");
                    throw error;
                } finally {
                    setSavingLimit(false);
                }
            },
        });
    };

    if (loading && !data) return <Skeleton active paragraph={{ rows: 6 }} />;
    const meter = accountStorageMeter(data?.usage);
    const stateMessage = accountStorageStateMessage(meter);
    const unlimited = Boolean(data && !data.usage.limitEnabled);
    const currentLimit = data?.limit;
    const capacityStatus = unlimited ? <AdminStatusBadge label="全局容量限制已关闭" tone="warning" /> : currentLimit ? <AdminStatusBadge label="个人上限生效" tone="info" /> : <AdminStatusBadge label="跟随全局容量" tone="neutral" />;

    return (
        <div className="space-y-5">
            {data ? (
                <div className="rounded-md border border-border p-4">
                    <div className="mb-2 flex flex-wrap items-center justify-between gap-2">
                        <div className="flex flex-wrap items-center gap-2">
                            <span className="text-sm font-medium">当前有效容量</span>
                            {capacityStatus}
                        </div>
                        <span className="shrink-0 tabular-nums text-foreground/75">{unlimited ? `已用 ${meter.usedLabel} · 不限容量` : `${meter.usedLabel} / ${meter.totalLabel}`}</span>
                    </div>
                    {!unlimited ? <Progress percent={Math.round(meter.percent)} size="small" showInfo={false} status={meter.state !== "ok" || meter.full ? "exception" : "normal"} /> : null}
                    <div className="mt-2 flex flex-wrap gap-x-4 gap-y-1 text-xs text-foreground/55">
                        <span>全局基础 {meter.baseLabel}</span>
                        {meter.purchasedLabel ? <span>生效扩容 +{meter.purchasedLabel}</span> : null}
                        {meter.customLimitLabel ? <span>个人上限 {meter.customLimitLabel}</span> : null}
                    </div>
                    {stateMessage ? <div className="mt-2 text-xs text-status-error">{stateMessage}</div> : null}
                    {unlimited ? <div className="mt-2 text-xs text-foreground/55">全局容量限制已暂停；个人上限和扩容记录仍保留，重新开启后继续生效。</div> : null}
                </div>
            ) : null}

            <section className="rounded-md border border-border p-4">
                <div className="mb-3">
                    <div className="flex flex-wrap items-center gap-2">
                        <h3 className="text-sm font-medium">个人容量上限</h3>
                        {currentLimit ? <AdminStatusBadge label={`${formatStorageCapacity(currentLimit.bytes)} 生效中`} tone="success" /> : <AdminStatusBadge label="未设置" tone="neutral" />}
                    </div>
                    <p className="mt-1 text-xs leading-5 text-foreground/55">有效容量取“全局基础容量 + 生效扩容”和这里上限中的较小值。个人上限不会额外赠送容量；清除后恢复为“全局基础容量 + 生效扩容”。</p>
                </div>
                <Form form={limitForm} layout="inline" className="flex flex-wrap gap-y-2">
                    <Form.Item
                        name="limitGB"
                        label="容量上限（GB）"
                        rules={[
                            { required: true, message: "请输入容量上限" },
                            { type: "integer", min: 1, max: 100_000, message: "1-100000 GB" },
                        ]}
                    >
                        <InputNumber min={1} max={100_000} precision={0} placeholder="例如 30" />
                    </Form.Item>
                    <Form.Item name="note" rules={[{ max: 500 }]}>
                        <Input placeholder="备注（可选）" />
                    </Form.Item>
                    <Button type="primary" loading={savingLimit} onClick={() => void saveLimit()}>
                        {currentLimit ? "更新上限" : "保存上限"}
                    </Button>
                    {currentLimit ? (
                        <Button danger disabled={savingLimit} onClick={clearLimit}>
                            清除上限
                        </Button>
                    ) : null}
                </Form>
            </section>

            <div>
                <h3 className="text-sm font-medium">扩容记录</h3>
                <p className="mt-1 text-xs leading-5 text-foreground/55">赠送空间会叠加到全局基础容量；设置个人上限后，实际可用容量不会超过个人上限。</p>
            </div>

            <Form form={form} layout="inline" className="flex flex-wrap gap-y-2">
                <Form.Item name="storageGB" label="容量（GB）" rules={[{ required: true }, { type: "integer", min: 1, max: 100_000, message: "1-100000 GB" }]}>
                    <InputNumber min={1} max={100_000} precision={0} />
                </Form.Item>
                <Form.Item name="durationDays" label="有效天数" tooltip="0 表示永久有效" rules={[{ required: true }, { type: "integer", min: 0, max: 3650, message: "0-3650 天" }]}>
                    <InputNumber min={0} max={3650} precision={0} />
                </Form.Item>
                <Form.Item name="note" rules={[{ max: 500 }]}>
                    <Input placeholder="备注（可选）" />
                </Form.Item>
                <Button type="primary" loading={granting} onClick={() => void grant()}>
                    赠送空间
                </Button>
            </Form>

            <AdminDataTable
                table={{
                    rowKey: "id",
                    size: "small",
                    dataSource: data?.grants || [],
                    pagination: false,
                    columns: [
                        { title: "生效时间", dataIndex: "startsAt", width: 150, render: (value) => formatStorageDate(value) },
                        { title: "来源", key: "source", width: 160, ellipsis: true, render: (_, item) => item.productName || (item.source === "admin" ? "管理员赠送" : item.source) },
                        { title: "容量", dataIndex: "bytes", width: 100, align: "right", render: (value) => `+${formatStorageCapacity(value)}` },
                        { title: "有效期", key: "duration", width: 170, render: (_, item) => (item.expiresAt ? `${formatStorageDuration(item.durationDays)} · ${formatStorageDate(item.expiresAt)} 到期` : "永久有效") },
                        {
                            title: "状态",
                            key: "status",
                            width: 90,
                            render: (_, item) => (item.revokedAt ? <AdminStatusBadge label="已撤销" tone="neutral" /> : storageGrantActive(item) ? <AdminStatusBadge label="生效中" tone="success" /> : <AdminStatusBadge label="已到期" tone="neutral" />),
                        },
                        { title: "备注", key: "note", ellipsis: true, render: (_, item) => (item.revokeReason ? `撤销：${item.revokeReason}` : item.note || "--") },
                        {
                            title: "操作",
                            key: "actions",
                            width: 80,
                            align: "center",
                            render: (_, item) =>
                                !item.revokedAt && storageGrantActive(item) ? (
                                    <Button size="small" danger onClick={() => revoke(item)}>
                                        撤销
                                    </Button>
                                ) : null,
                        },
                    ],
                    scroll: { x: 860 },
                }}
                empty={<AdminTableEmpty />}
            />
        </div>
    );
}
