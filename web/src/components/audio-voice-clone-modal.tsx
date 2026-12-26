import { useEffect, useMemo, useState } from "react";
import { Alert, Button, Checkbox, Input, Modal, Select, Upload } from "antd";
import { Mic, RefreshCw, UploadCloud } from "lucide-react";
import { audioVoiceCloneCapabilities, createAudioVoiceClone, getAudioVoiceCloneStatus, type AudioVoiceCloneProvider, type AudioVoiceCloneProviderPolicy, type AudioVoiceCloneResult } from "@/services/api/audio-voice-clones";
import type { AiConfig } from "@/stores/use-config-store";

type AudioVoiceCloneModalProps = {
    open: boolean;
    provider: AudioVoiceCloneProvider;
    config: AiConfig;
    isAdmin?: boolean;
    policy?: AudioVoiceCloneProviderPolicy;
    onClose: () => void;
    onCreated: (voiceValue: string, result?: AudioVoiceCloneResult) => void;
};

const providerNames: Record<AudioVoiceCloneProvider, string> = {
    doubao: "豆包声音复刻",
    aliyun: "阿里 CosyVoice 音色复刻",
    tencent: "腾讯云一句话声音复刻",
};

const providerBillingNotes: Record<AudioVoiceCloneProvider, string> = {
    doubao: "豆包自定义音色首次正式合成会收取音色槽位费；填写试听文本可能产生上游合成费用。",
    aliyun: "阿里创建音色免费，后续使用该音色合成时按目标模型计费。",
    tencent: "腾讯一句话复刻训练会消耗声音复刻音色资源包或免费额度，音色存储超过免费期后可能收费。",
};

const doubaoLanguages = [
    ["0", "中文"],
    ["1", "英文"],
    ["2", "日语"],
    ["3", "西班牙语"],
    ["4", "印尼语"],
    ["5", "葡萄牙语"],
    ["6", "德语"],
    ["7", "法语"],
    ["8", "韩语"],
    ["9", "意大利语"],
    ["10", "泰语"],
    ["11", "越南语"],
    ["12", "俄语"],
    ["13", "菲律宾语"],
    ["14", "马来西亚语"],
    ["15", "阿拉伯语"],
    ["16", "墨西哥西班牙语"],
    ["17", "巴西葡萄牙语"],
    ["19", "波兰语"],
    ["20", "土耳其语"],
    ["21", "瑞典语"],
];

const aliyunLanguages = [
    ["zh", "中文"],
    ["en", "英语"],
    ["fr", "法语"],
    ["de", "德语"],
    ["ja", "日语"],
    ["ko", "韩语"],
    ["ru", "俄语"],
    ["pt", "葡萄牙语"],
    ["th", "泰语"],
    ["id", "印尼语"],
    ["vi", "越南语"],
    ["it", "意大利语"],
    ["es", "西班牙语"],
    ["ms", "马来西亚语"],
    ["fil", "菲律宾语"],
    ["ar", "阿拉伯语"],
];

const doubaoReservedPrefixes = ["s_", "icl_", "mix_", "dit_", "bv", "wvae_", "moon_", "mercury_", "venus_", "earth_", "mars_", "jupiter_", "saturn_", "uranus_", "neptune_", "pluto_", "umm_"];
const doubaoReservedSuffixes = ["_bigtts", "_bigtts_cc", "_tob", "_cs_tob", "_streaming"];

function doubaoVoiceIDError(value: string) {
    if (!/^[A-Za-z][A-Za-z0-9_-]{6,254}[A-Za-z0-9]$/.test(value)) return "豆包自定义音色 ID 需为 8-256 位，以英文字母开头并以英文字母或数字结尾";
    const lower = value.toLowerCase();
    if (doubaoReservedPrefixes.some((prefix) => lower.startsWith(prefix)) || /^[a-z]{2}_/.test(lower)) return "豆包自定义音色 ID 不能使用官方音色保留前缀";
    if (doubaoReservedSuffixes.some((suffix) => lower.endsWith(suffix))) return "豆包自定义音色 ID 不能使用官方音色保留后缀";
    return "";
}

function formatCloneCredits(value?: number) {
    if (!Number.isFinite(Number(value))) return "0";
    return (Number(value) / 1_000_000).toLocaleString("zh-CN", { maximumFractionDigits: 6 });
}

export function AudioVoiceCloneModal({ open, provider, config, isAdmin = false, policy, onClose, onCreated }: AudioVoiceCloneModalProps) {
    const [file, setFile] = useState<File | null>(null);
    const [name, setName] = useState("");
    const [language, setLanguage] = useState(provider === "aliyun" ? "zh" : provider === "tencent" ? "1" : "0");
    const [gender, setGender] = useState("2");
    const [engine, setEngine] = useState("YTLX_V2");
    const [sampleRate, setSampleRate] = useState("16000");
    const [demoText, setDemoText] = useState("");
    const [promptText, setPromptText] = useState("");
    const [consent, setConsent] = useState(false);
    const [submitting, setSubmitting] = useState(false);
    const [error, setError] = useState("");
    const [status, setStatus] = useState("");
    const [result, setResult] = useState<AudioVoiceCloneResult | null>(null);
    const [idempotencyKey, setIdempotencyKey] = useState("");
    const capabilities = audioVoiceCloneCapabilities(provider);

    const maxBytes = provider === "tencent" ? 2 * 1024 * 1024 : 10 * 1024 * 1024;
    const acceptedExtensions = provider === "tencent" ? ["wav", "mp3", "aac", "m4a"] : ["wav", "mp3", "aac", "m4a", "ogg", "pcm"];

    useEffect(() => {
        if (!open) return;
        setFile(null);
        setName("");
        setLanguage(provider === "aliyun" ? "zh" : provider === "tencent" ? "1" : "0");
        setGender("2");
        setEngine("YTLX_V2");
        setSampleRate("16000");
        setDemoText("");
        setPromptText("");
        setConsent(false);
        setSubmitting(false);
        setError("");
        setStatus("");
        setResult((current) => (current?.provider === provider ? current : null));
    }, [open, provider]);

    useEffect(() => {
        setIdempotencyKey("");
    }, [file, name, language, gender, engine, sampleRate, demoText, promptText]);

    const languageOptions = useMemo(
        () =>
            (provider === "doubao"
                ? doubaoLanguages
                : provider === "aliyun"
                  ? aliyunLanguages
                  : [
                        ["1", "中文"],
                        ["2", "英文"],
                        ["3", "粤语"],
                    ]
            ).map(([value, label]) => ({
                value,
                label,
                disabled: provider === "tencent" && value === "3" && engine !== "YTLX_V2",
            })),
        [engine, provider],
    );

    const validate = () => {
        if (!file) return "请先上传参考音频";
        const extension = file.name.split(".").pop()?.toLowerCase() || "";
        if (!acceptedExtensions.includes(extension)) return `当前复刻仅支持 ${acceptedExtensions.map((item) => item.toUpperCase()).join("、")} 音频`;
        if (file.size > maxBytes) return `参考音频不能超过 ${provider === "tencent" ? "2" : "10"} MB`;
        if (!name.trim()) return provider === "aliyun" ? "请填写音色前缀" : provider === "doubao" ? "请填写自定义音色 ID" : "请填写音色名称";
        if (provider === "aliyun" && !/^[A-Za-z0-9]{1,10}$/.test(name.trim())) return "阿里音色前缀仅支持 1-10 位数字或英文字母";
        if (provider === "doubao") {
            const idError = doubaoVoiceIDError(name.trim());
            if (idError) return idError;
        }
        if (provider === "tencent" && language === "3" && engine !== "YTLX_V2") return "腾讯云粤语复刻仅支持 YTLX_V2 引擎";
        if (capabilities.demoAudio && demoText.trim() && (demoText.trim().length < 4 || demoText.trim().length > 300)) return "豆包试听文本需为 4-300 个字符";
        if (!consent) return "请确认已获得声音授权";
        return "";
    };

    const finish = (next: AudioVoiceCloneResult) => {
        if (next.status === "ready" && next.voiceValue) {
            setResult(next);
            setStatus("声音复刻完成，已自动保存到“我的音色”");
            return true;
        }
        if (next.status === "failed") {
            setResult(null);
            setError(next.message || "声音复刻失败");
            return true;
        }
        setResult(next);
        setStatus("声音复刻处理中，可关闭窗口后在我的音色中继续查看");
        return false;
    };

    const submit = async () => {
        const validation = validate();
        if (validation) {
            setError(validation);
            return;
        }
        setSubmitting(true);
        setError("");
        setResult(null);
        setStatus("正在提交声音样本");
        try {
            const requestKey =
                idempotencyKey || (globalThis.crypto && "randomUUID" in globalThis.crypto && typeof globalThis.crypto.randomUUID === "function" ? globalThis.crypto.randomUUID() : `clone-${Date.now()}-${Math.random().toString(36).slice(2)}`);
            if (!idempotencyKey) setIdempotencyKey(requestKey);
            let current = await createAudioVoiceClone(
                config,
                {
                    name,
                    language,
                    gender,
                    engine,
                    sampleRate,
                    ...(capabilities.demoAudio ? { demoText } : {}),
                    ...(capabilities.sampleTranscript ? { promptText } : {}),
                    consent,
                    idempotencyKey: requestKey,
                },
                file!,
            );
            if (finish(current)) return;
            for (let attempt = 0; attempt < 150; attempt += 1) {
                await new Promise((resolve) => window.setTimeout(resolve, 2000));
                current = await getAudioVoiceCloneStatus(config, current);
                if (finish(current)) return;
            }
            setError("声音复刻仍在处理，可稍后点击“刷新状态”继续查询");
        } catch (reason) {
            setError(reason instanceof Error ? reason.message : "声音复刻失败");
        } finally {
            setSubmitting(false);
        }
    };

    const refresh = async () => {
        if (!result) return;
        setSubmitting(true);
        setError("");
        try {
            finish(await getAudioVoiceCloneStatus(config, result));
        } catch (reason) {
            setError(reason instanceof Error ? reason.message : "声音复刻状态查询失败");
        } finally {
            setSubmitting(false);
        }
    };

    const ready = result?.status === "ready" && Boolean(result.voiceValue);
    const processing = result?.status === "processing";
    const cloneTaskId = result?.cloneTaskId || result?.taskId;
    const billingText = policy?.priceMicrocredits && policy.priceMicrocredits > 0 ? `本次平台预授权 ${formatCloneCredits(policy.priceMicrocredits)} 积分，上游明确失败会自动退回。` : "本次平台不额外收取音色创建费。";
    const availableText = policy?.availableCredits !== undefined ? `当前可用 ${formatCloneCredits(policy.availableCredits)} 积分。` : "";
    const quotaText = !isAdmin && policy && Number.isFinite(Number(policy.remaining)) && Number.isFinite(Number(policy.maxVoicesPerUser)) ? `当前账号还可创建 ${Math.max(0, Number(policy.remaining))} / ${Number(policy.maxVoicesPerUser)} 个音色。` : "";

    return (
        <Modal open={open} title={providerNames[provider]} onCancel={submitting ? undefined : onClose} mask={{ closable: !submitting }} keyboard={!submitting} footer={null} destroyOnHidden width={560}>
            <div className="space-y-4">
                <Alert
                    type="warning"
                    showIcon
                    message={isAdmin ? "管理员声音复刻" : "声音复刻会消耗平台音色额度"}
                    description={`${isAdmin ? "管理员创建的复刻音色同样会保存到“我的音色”。" : "复刻成功后会自动保存到“我的音色”，之后可在音频节点直接选择。"}${billingText}${availableText}${quotaText}${providerBillingNotes[provider]}样本仅用于本次复刻请求，不会写入公开日志，请确认声音本人已授权。`}
                />
                {!ready && !processing ? (
                    <>
                        <Upload.Dragger
                            accept={acceptedExtensions.map((extension) => `.${extension}`).join(",")}
                            maxCount={1}
                            fileList={file ? [{ uid: file.name, name: file.name, status: "done" }] : []}
                            beforeUpload={(next) => {
                                setFile(next);
                                setError("");
                                return false;
                            }}
                            onRemove={() => setFile(null)}
                            disabled={submitting}
                        >
                            <p className="mb-1 flex justify-center">
                                <UploadCloud className="size-6" />
                            </p>
                            <p className="text-sm">选择或拖入参考音频</p>
                            <p className="text-xs text-gray-500">{provider === "tencent" ? "支持 WAV、MP3、AAC、M4A，5-15 秒、单声道、16 bit，最大 2 MB" : "支持 WAV、MP3、AAC、M4A、OGG、PCM，最大 10 MB"}</p>
                        </Upload.Dragger>
                        <label className="flex flex-col gap-1 text-xs">
                            {provider === "aliyun" ? "音色前缀" : provider === "doubao" ? "自定义音色 ID" : "音色名称"}
                            <Input value={name} onChange={(event) => setName(event.target.value)} placeholder={provider === "aliyun" ? "例如 myvoice" : provider === "doubao" ? "例如 StudioVoice_01" : "例如 我的声音"} disabled={submitting} />
                        </label>
                        <div className="grid grid-cols-2 gap-3">
                            <label className="flex flex-col gap-1 text-xs">
                                样本语言
                                <Select value={language} options={languageOptions} onChange={setLanguage} disabled={submitting} />
                            </label>
                            {provider === "tencent" ? (
                                <label className="flex flex-col gap-1 text-xs">
                                    音色性别
                                    <Select
                                        value={gender}
                                        options={[
                                            { value: "1", label: "男声" },
                                            { value: "2", label: "女声" },
                                        ]}
                                        onChange={setGender}
                                        disabled={submitting}
                                    />
                                </label>
                            ) : null}
                            {provider === "tencent" ? (
                                <label className="flex flex-col gap-1 text-xs">
                                    复刻引擎
                                    <Select
                                        value={engine}
                                        options={[
                                            { value: "YTLX_V2", label: "YTLX_V2 新版" },
                                            { value: "WXZL", label: "WXZL 默认" },
                                        ]}
                                        onChange={(value) => {
                                            setEngine(value);
                                            if (value !== "YTLX_V2" && language === "3") setLanguage("1");
                                        }}
                                        disabled={submitting}
                                    />
                                </label>
                            ) : null}
                            {provider === "tencent" ? (
                                <label className="flex flex-col gap-1 text-xs">
                                    样本采样率
                                    <Select
                                        value={sampleRate}
                                        options={[
                                            { value: "16000", label: "16 kHz" },
                                            { value: "24000", label: "24 kHz" },
                                            { value: "48000", label: "48 kHz" },
                                        ]}
                                        onChange={setSampleRate}
                                        disabled={submitting}
                                    />
                                </label>
                            ) : null}
                        </div>
                        {capabilities.sampleTranscript ? (
                            <label className="flex flex-col gap-1 text-xs">
                                样本对应文本（可选）
                                <Input.TextArea rows={2} value={promptText} onChange={(event) => setPromptText(event.target.value)} placeholder="填写参考音频实际说出的文字，有助于提高复刻准确度" disabled={submitting} />
                            </label>
                        ) : null}
                        {capabilities.demoAudio ? (
                            <label className="flex flex-col gap-1 text-xs">
                                试听文本（可选，可能产生上游合成费用）
                                <Input.TextArea rows={2} value={demoText} onChange={(event) => setDemoText(event.target.value)} placeholder="复刻完成后用于生成试听音频的文字" disabled={submitting} />
                            </label>
                        ) : (
                            <p className="text-xs text-gray-500">
                                {provider === "aliyun" ? "阿里声音复刻只创建音色，不会生成试听音频；复刻完成后请使用该音色正式生成并确认效果。" : "腾讯一句话复刻只训练音色，不会生成试听音频；复刻完成后请使用该音色正式生成并确认效果。"}
                            </p>
                        )}
                        <Checkbox checked={consent} onChange={(event) => setConsent(event.target.checked)} disabled={submitting}>
                            我确认已获得声音本人授权，并理解上游可能收取音色或调用费用
                        </Checkbox>
                    </>
                ) : null}
                {processing ? (
                    <Alert
                        type="info"
                        showIcon
                        message="声音复刻处理中"
                        description={cloneTaskId ? `任务 ID：${cloneTaskId}。可关闭窗口，稍后在“音色库 → 复刻任务”中继续查看。` : "上游仍在训练或审核音色，可关闭窗口后稍后在“我的音色”中继续查看。"}
                        action={
                            <Button size="small" icon={<RefreshCw className="size-3.5" />} loading={submitting} onClick={() => void refresh()}>
                                刷新状态
                            </Button>
                        }
                    />
                ) : null}
                {ready ? (
                    <div className="space-y-3">
                        <Alert type="success" showIcon message="声音复刻完成" description={`已自动保存到“我的音色”${result?.voiceProfileId ? `（${result.voiceProfileId}）` : ""}。音色值：${result?.voiceValue}`} />
                        {result?.demoAudioUrl ? (
                            <audio className="w-full" controls preload="none" src={result.demoAudioUrl} />
                        ) : (
                            <p className="text-xs text-gray-500">{capabilities.demoAudio ? "上游未返回试听音频，可直接使用该音色生成后确认效果。" : "该供应商只创建音色，请使用此音色正式生成后确认效果。"}</p>
                        )}
                    </div>
                ) : null}
                {status ? <p className="text-xs text-gray-500">{status}</p> : null}
                {error ? <Alert type="error" showIcon message={error} /> : null}
                <div className="flex justify-end gap-2">
                    <Button onClick={onClose} disabled={submitting}>
                        取消
                    </Button>
                    {ready ? (
                        <>
                            <Button
                                onClick={() => {
                                    setResult(null);
                                    setStatus("");
                                    setError("");
                                }}
                                disabled={submitting}
                            >
                                重新复刻
                            </Button>
                            <Button type="primary" onClick={() => result?.voiceValue && onCreated(result.voiceValue, result)} disabled={submitting}>
                                使用此音色
                            </Button>
                        </>
                    ) : processing ? null : (
                        <Button type="primary" icon={<Mic className="size-4" />} loading={submitting} onClick={() => void submit()}>
                            开始复刻
                        </Button>
                    )}
                </div>
            </div>
        </Modal>
    );
}
