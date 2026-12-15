import { Popover } from "antd";
import { MessageCircle } from "lucide-react";
import type { CSSProperties } from "react";

export function CustomerServicePopover({ className, style, iconClassName = "size-4" }: { className?: string; style?: CSSProperties; iconClassName?: string }) {
    return (
        <Popover
            trigger="click"
            placement="bottomRight"
            arrow={false}
            rootClassName="workspace-customer-service-popover"
            content={
                <div className="w-[min(232px,calc(100vw-48px))] text-center" role="dialog" aria-label="客服微信二维码">
                    <div className="mb-2 text-sm font-semibold">联系客服</div>
                    <img src="/wechat-support-qr.png" alt="客服微信二维码" width={620} height={620} className="mx-auto block aspect-square w-full rounded-lg border border-black/10 bg-white object-contain" />
                    <div className="mt-2 text-xs opacity-55">微信扫码添加客服</div>
                </div>
            }
        >
            <button type="button" className={className} style={style} aria-label="联系客服" aria-haspopup="dialog" title="联系客服">
                <MessageCircle className={iconClassName} aria-hidden="true" />
            </button>
        </Popover>
    );
}
