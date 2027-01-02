import { Button } from "antd";
import { ShieldAlert } from "lucide-react";
import { useState } from "react";

import { AppModal } from "@/components/ui/product/app-modal";

import "./adult-content-gate.css";

export function AdultContentGate({ open, onCancel, onConfirm }: { open: boolean; onCancel: () => void; onConfirm: () => Promise<void> }) {
    const [loading, setLoading] = useState(false);
    const [error, setError] = useState("");

    const close = () => {
        if (loading) return;
        setError("");
        onCancel();
    };

    const confirm = async () => {
        if (loading) return;
        setLoading(true);
        setError("");
        try {
            await onConfirm();
        } catch (reason) {
            setError(reason instanceof Error ? reason.message : "特殊内容确认失败，请稍后重试");
        } finally {
            setLoading(false);
        }
    };

    return (
        <AppModal open={open} title={null} footer={null} centered width="min(480px, calc(100vw - 32px))" onCancel={close} closable={!loading} keyboard={!loading} mask={{ closable: !loading }} destroyOnHidden className="adult-content-gate">
            <div className="adult-content-gate-body">
                <span className="adult-content-gate-icon" aria-hidden>
                    <ShieldAlert />
                </span>
                <h2>特殊内容确认</h2>
                <p>此区域包含特殊姿势，仅限已满18周岁以上的用户参考。</p>
                <p>并且请勿用于非法用途，同时模型也不会协助生成。</p>
                {error ? (
                    <p className="adult-content-gate-error" role="alert">
                        {error}
                    </p>
                ) : null}
                <div className="adult-content-gate-actions">
                    <Button autoFocus onClick={close} disabled={loading}>
                        我未满18周岁，返回
                    </Button>
                    <Button type="primary" loading={loading} onClick={() => void confirm()}>
                        我已满18周岁，继续
                    </Button>
                </div>
            </div>
        </AppModal>
    );
}
