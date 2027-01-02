// 官方素材库管理员页面（迁移 v61）。
//
// 外壳与交互复用现有管理页写法（`plugins-page.tsx` 的范本）：
// `AdminPageFrame` + `AdminDataTable` + `PaginationBar`，筛选、确认弹窗、
// 错误提示全部走现有组件；不新增设计系统，不写死色值，只用现有 token 类。
//
// 本页不受官方素材库插件开关影响（草案 §4）：管理员停用插件后，用户侧
// 列表/导入返回“管理员已停用该插件”，但管理端仍可进入本页重新开放。
// 文件本身不经本页直接传给官方素材接口：先走现有 `uploadResourceFile`
// （`@/services/api/resources`，分片/直传两条路径）拿到 Resource ID，
// 再调创建/编辑接口；`resourceId` 也可手动填写已上传资源的 ID。
import { App, Button, Form, Input, InputNumber, Modal, Progress } from "antd";
import type { ColumnsType } from "antd/es/table";
import { AudioLines, Box, CloudDownload, CloudUpload, Eye, GitBranch, Image as ImageIcon, Pencil, RefreshCw, Search, Trash2, Video } from "lucide-react";
import { useEffect, useRef, useState } from "react";

import { CachedResourceImage } from "@/components/cached-resource-image";
import { resourceFileUrl, uploadResourceFile } from "@/services/api/resources";
import { ASSET_CATEGORY_OPTIONS, assetCategoryLabel, normalizeAssetCategory } from "@/lib/asset-category";
import { cn } from "@/lib/utils";
import { Select } from "@/components/ui/base/select";
import {
    createOfficialAsset,
    deleteOfficialAsset,
    fetchAdminOfficialAssets,
    publishOfficialAsset,
    unpublishOfficialAsset,
    updateOfficialAsset,
    updateOfficialAssetSortOrder,
    type CreateOfficialAssetBody,
    type GitHubAssetFeed,
    type GitHubAssetFeedKind,
    type GitHubAssetSource,
    fetchGitHubAssetSource,
    syncGitHubAssets,
    updateGitHubAssetSource,
    type OfficialAsset,
    type OfficialAssetMediaType,
    type OfficialAssetRemoteReferencePolicy,
    type OfficialAssetStatus,
} from "@/services/api/official-assets";

import { AdminPageFrame } from "./components/admin-shell";
import { AdminDataTable, AdminStatusBadge, AdminTableEmpty, PaginationBar } from "./components/admin-ui";
import { AdminDrawer } from "./ui/overlays";
import { AdminFieldTag, AdminRecordCell, AdminRecordFacts, AdminRecordTime } from "./ui/record";

const STATUS_META: Record<OfficialAssetStatus, { label: string; tone: "neutral" | "success" | "warning" }> = {
    draft: { label: "草稿", tone: "neutral" },
    published: { label: "已发布", tone: "success" },
    unpublished: { label: "已下架", tone: "warning" },
};

const MEDIA_TYPE_LABELS: Record<OfficialAssetMediaType, string> = { image: "图片", video: "视频", audio: "音频", entity: "角色卡" };

const GITHUB_FEED_KIND_OPTIONS: Array<{ value: GitHubAssetFeedKind; label: string }> = [
    { value: "generic", label: "通用图片" },
    { value: "costume", label: "服装" },
    { value: "pose", label: "姿势" },
    { value: "portrait", label: "脸型" },
    { value: "depth", label: "深度图" },
    { value: "anime", label: "二次元" },
];

const REMOTE_REFERENCE_POLICY_OPTIONS: Array<{ value: OfficialAssetRemoteReferencePolicy; label: string }> = [
    { value: "url_only", label: "仅远程 URL · 不读取图片字节" },
    { value: "on_demand", label: "按需临时读取 · 不保存不缓存" },
];

const DEEYU_RAW_BASE = "https://raw.githubusercontent.com/Deeyu/ai-costume-gallery-zh/main";
const DEEYU_FEEDS: GitHubAssetFeed[] = [
    { id: "real-costume", name: "写实服装", kind: "costume", dataUrl: `${DEEYU_RAW_BASE}/data/costume-zh.json`, assetBaseUrl: "https://ai-costume-gallery.pages.dev", remoteReferencePolicy: "on_demand" },
    { id: "anime-costume", name: "动画服装", kind: "costume", dataUrl: `${DEEYU_RAW_BASE}/costume-anime/data/costume-zh.json`, assetBaseUrl: "https://ai-costume-anime-gallery.pages.dev", remoteReferencePolicy: "on_demand" },
    { id: "pose", name: "人物姿势", kind: "pose", dataUrl: `${DEEYU_RAW_BASE}/pose/data/pose-zh.json`, assetBaseUrl: "https://ai-pose-gallery.pages.dev", remoteReferencePolicy: "on_demand" },
    { id: "portrait", name: "人物脸型", kind: "portrait", dataUrl: `${DEEYU_RAW_BASE}/portrait/data/portrait-zh.json`, assetBaseUrl: "https://ai-portrait-gallery.pages.dev", remoteReferencePolicy: "on_demand" },
    { id: "depth", name: "姿势深度图", kind: "depth", dataUrl: `${DEEYU_RAW_BASE}/depth/data/depth-zh.json`, assetBaseUrl: "https://ai-pose-depth-gallery.pages.dev", remoteReferencePolicy: "on_demand" },
    { id: "anime", name: "二次元角色素材", kind: "anime", dataUrl: `${DEEYU_RAW_BASE}/anime/data/anime-zh.json`, assetBaseUrl: "https://charadb-2fi.pages.dev", remoteReferencePolicy: "on_demand" },
];
const DEEYU_SOURCE_TEMPLATE: GitHubAssetSource = {
    name: "Deeyu AI 参考图库",
    repoUrl: "https://github.com/Deeyu/ai-costume-gallery-zh",
    feeds: DEEYU_FEEDS,
    licenseNote: "代码采用 MIT 许可；图片、原始数据和中文整理数据不适用 MIT，商用或再分发前请遵守各原站许可。姿势中文数据同时保留 Anhao 署名。详见仓库 THIRD_PARTY_NOTICES.md。",
    usageNote: "远程按需引用，仅供创作参考；请勿批量下载、镜像、打包或转售原始图片。",
    remoteReferencePolicy: "on_demand",
};

const OPEN_POSE_COSTUME_REPO_URL = "https://github.com/hongye007/open-pose-costume";
const OPEN_POSE_COSTUME_CATALOG_URL = "https://raw.githubusercontent.com/hongye007/open-pose-costume/main/public/data/catalog.json";
const OPEN_POSE_COSTUME_LICENSE_NOTE =
    "项目代码采用 MIT；图片、原始数据和自建素材不适用 MIT。仅导入非自建上游元数据与原站图片地址；上游素材可用于作品参考，但禁止图片数据再分发、镜像和转售。详见仓库 SOURCES.md、THIRD_PARTY_NOTICES.md 与 public/custom/LICENSE.txt。";
const OPEN_POSE_COSTUME_USAGE_NOTE = "仅同步非自建上游元数据并按需远程加载原站图片；不下载、不转存、不批量缓存或再分发。自建 custom 素材不接入。";
const OPEN_POSE_COSTUME_FEEDS: GitHubAssetFeed[] = [
    {
        id: "open-pose-pose",
        name: "Open Pose · 姿势",
        kind: "pose",
        format: "open-pose-costume",
        dataUrl: OPEN_POSE_COSTUME_CATALOG_URL,
        assetBaseUrl: "https://omilic.com",
        repoUrl: OPEN_POSE_COSTUME_REPO_URL,
        sourceName: "Open Pose & Costume",
        licenseNote: OPEN_POSE_COSTUME_LICENSE_NOTE,
        usageNote: OPEN_POSE_COSTUME_USAGE_NOTE,
        remoteReferencePolicy: "on_demand",
    },
    {
        id: "open-pose-costume",
        name: "Open Pose · 服装",
        kind: "costume",
        format: "open-pose-costume",
        dataUrl: OPEN_POSE_COSTUME_CATALOG_URL,
        assetBaseUrl: "https://omilic.com",
        repoUrl: OPEN_POSE_COSTUME_REPO_URL,
        sourceName: "Open Pose & Costume",
        licenseNote: OPEN_POSE_COSTUME_LICENSE_NOTE,
        usageNote: OPEN_POSE_COSTUME_USAGE_NOTE,
        remoteReferencePolicy: "on_demand",
    },
    {
        id: "open-pose-character",
        name: "Open Pose · 人物形象",
        kind: "portrait",
        format: "open-pose-costume",
        dataUrl: OPEN_POSE_COSTUME_CATALOG_URL,
        assetBaseUrl: "https://omilic.com",
        repoUrl: OPEN_POSE_COSTUME_REPO_URL,
        sourceName: "Open Pose & Costume",
        licenseNote: OPEN_POSE_COSTUME_LICENSE_NOTE,
        usageNote: OPEN_POSE_COSTUME_USAGE_NOTE,
        remoteReferencePolicy: "on_demand",
    },
];

function mediaTypeIcon(mediaType: OfficialAssetMediaType) {
    if (mediaType === "video") return <Video className="size-5" />;
    if (mediaType === "audio") return <AudioLines className="size-5" />;
    if (mediaType === "entity") return <Box className="size-5" />;
    return <ImageIcon className="size-5" />;
}

function formatDateTime(value: string) {
    const date = new Date(value);
    if (Number.isNaN(date.getTime())) return value;
    return date.toLocaleString("zh-CN", { hour12: false });
}

function formatDurationMs(value: number) {
    if (!value || value <= 0) return "";
    const totalSeconds = Math.round(value / 1000);
    const minutes = Math.floor(totalSeconds / 60);
    const seconds = totalSeconds % 60;
    return `${minutes}:${String(seconds).padStart(2, "0")}`;
}

function parseTagsText(value: string) {
    return Array.from(
        new Set(
            value
                .split(/[,，\n]/)
                .map((tag) => tag.trim())
                .filter(Boolean),
        ),
    );
}

type OfficialAssetFormValues = {
    resourceId: string;
    title: string;
    description?: string;
    mediaType: OfficialAssetMediaType;
    category: string;
    primaryCategory?: string;
    secondaryCategory?: string;
    tagsText?: string;
    sourceName?: string;
    sourceUrl?: string;
    licenseNote?: string;
    usageNote?: string;
    sortOrder?: number;
};

export default function AdminOfficialAssetsPage() {
    const { message, modal } = App.useApp();
    const [form] = Form.useForm<OfficialAssetFormValues>();
    const [items, setItems] = useState<OfficialAsset[]>([]);
    const [total, setTotal] = useState(0);
    const [loading, setLoading] = useState(true);
    const [savingId, setSavingId] = useState("");
    const [search, setSearch] = useState("");
    const [debouncedSearch, setDebouncedSearch] = useState("");
    const [mediaType, setMediaType] = useState<OfficialAssetMediaType | "all">("all");
    const [category, setCategory] = useState("all");
    const [primaryCategory, setPrimaryCategory] = useState("all");
    const [secondaryCategory, setSecondaryCategory] = useState("all");
    const [primaryCategoryOptions, setPrimaryCategoryOptions] = useState<string[]>([]);
    const [secondaryCategoryOptions, setSecondaryCategoryOptions] = useState<string[]>([]);
    const [status, setStatus] = useState<OfficialAssetStatus | "all">("all");
    const [page, setPage] = useState(1);
    const [pageSize, setPageSize] = useState(20);
    const [formOpen, setFormOpen] = useState(false);
    const [editing, setEditing] = useState<OfficialAsset | null>(null);
    const [formSaving, setFormSaving] = useState(false);
    const [preview, setPreview] = useState<OfficialAsset | null>(null);
    const [uploading, setUploading] = useState(false);
    const [uploadProgress, setUploadProgress] = useState(0);
    const [githubOpen, setGithubOpen] = useState(false);
    const [githubLoading, setGithubLoading] = useState(false);
    const [githubSyncing, setGithubSyncing] = useState(false);
    const [githubSource, setGithubSource] = useState<GitHubAssetSource | null>(null);
    const [githubLastSyncAt, setGithubLastSyncAt] = useState<string>("");
    const [githubLastSyncCount, setGithubLastSyncCount] = useState(0);
    const [githubLastSyncError, setGithubLastSyncError] = useState("");
    const fileInputRef = useRef<HTMLInputElement>(null);

    useEffect(() => {
        const timer = window.setTimeout(() => setDebouncedSearch(search.trim()), 250);
        return () => window.clearTimeout(timer);
    }, [search]);

    const reload = async () => {
        setLoading(true);
        try {
            const result = await fetchAdminOfficialAssets({
                page,
                pageSize,
                q: debouncedSearch || undefined,
                mediaType,
                category: category === "all" ? undefined : normalizeAssetCategory(category),
                primaryCategory: primaryCategory === "all" ? undefined : primaryCategory,
                secondaryCategory: secondaryCategory === "all" ? undefined : secondaryCategory,
                status,
            });
            setItems(result.items);
            setTotal(result.total);
            setPrimaryCategoryOptions(
                Object.keys(result.primaryCategoryCounts ?? {})
                    .filter((value) => value !== "all")
                    .sort((left, right) => left.localeCompare(right, "zh-Hans-CN")),
            );
            setSecondaryCategoryOptions(
                Object.keys(result.secondaryCategoryCounts ?? {})
                    .filter((value) => value !== "all")
                    .sort((left, right) => left.localeCompare(right, "zh-Hans-CN")),
            );
        } catch (error) {
            message.error(error instanceof Error ? error.message : "读取官方素材失败");
        } finally {
            setLoading(false);
        }
    };

    useEffect(() => {
        void reload();
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [page, pageSize, debouncedSearch, mediaType, category, primaryCategory, secondaryCategory, status]);

    const hasFilters = Boolean(debouncedSearch || mediaType !== "all" || category !== "all" || primaryCategory !== "all" || secondaryCategory !== "all" || status !== "all");

    const resetFilters = () => {
        setSearch("");
        setDebouncedSearch("");
        setMediaType("all");
        setCategory("all");
        setPrimaryCategory("all");
        setSecondaryCategory("all");
        setStatus("all");
        setPage(1);
    };

    const openGitHubSync = async () => {
        setGithubOpen(true);
        setGithubLoading(true);
        setGithubLastSyncError("");
        try {
            const result = await fetchGitHubAssetSource();
            const legacyFeed =
                !result.source.feeds?.length && result.source.dataUrl ? [{ id: "legacy", name: result.source.name || "GitHub 素材", kind: "generic" as const, dataUrl: result.source.dataUrl, assetBaseUrl: result.source.assetBaseUrl || "" }] : [];
            setGithubSource({ ...result.source, feeds: result.source.feeds?.length ? result.source.feeds : legacyFeed });
            setGithubLastSyncAt(result.lastSyncAt || "");
            setGithubLastSyncCount(result.lastSyncCount || 0);
            setGithubLastSyncError(result.lastSyncError || "");
        } catch (error) {
            message.error(error instanceof Error ? error.message : "读取 GitHub 素材源配置失败");
            setGithubOpen(false);
        } finally {
            setGithubLoading(false);
        }
    };

    const patchGitHubSource = (patch: Partial<GitHubAssetSource>) => {
        setGithubSource((current) => (current ? { ...current, ...patch } : current));
    };

    const patchGitHubFeed = (index: number, patch: Partial<GitHubAssetFeed>) => {
        setGithubSource((current) => {
            if (!current) return current;
            return { ...current, feeds: current.feeds.map((feed, feedIndex) => (feedIndex === index ? { ...feed, ...patch } : feed)) };
        });
    };

    const addGitHubFeed = () => {
        setGithubSource((current) => {
            if (!current || current.feeds.length >= 24) return current;
            return {
                ...current,
                feeds: [...current.feeds, { id: `custom-${Date.now().toString(36)}`, name: "自定义图库", kind: "generic", dataUrl: "", assetBaseUrl: "", remoteReferencePolicy: "url_only" }],
            };
        });
    };

    const removeGitHubFeed = (index: number) => {
        setGithubSource((current) => (current ? { ...current, feeds: current.feeds.filter((_, feedIndex) => feedIndex !== index) } : current));
    };

    const applyDeeyuTemplate = () => {
        setGithubSource({
            ...DEEYU_SOURCE_TEMPLATE,
            feeds: DEEYU_FEEDS.map((feed) => ({ ...feed })),
        });
        setGithubLastSyncError("");
        message.success("已载入 Deeyu 六图库模板，保存并同步后生效");
    };

    const appendOpenPoseCostumeTemplate = () => {
        if (!githubSource || githubSyncing) return;
        const existingIDs = new Set(githubSource.feeds.map((feed) => feed.id));
        const additions = OPEN_POSE_COSTUME_FEEDS.filter((feed) => !existingIDs.has(feed.id)).map((feed) => ({ ...feed }));
        if (!additions.length) {
            message.info("当前配置已包含 Open Pose & Costume 三图库");
            return;
        }
        if (githubSource.feeds.length + additions.length > 24) {
            message.error("最多配置 24 个图库，请先删除不用的图库再追加");
            return;
        }
        setGithubSource({ ...githubSource, feeds: [...githubSource.feeds, ...additions] });
        setGithubLastSyncError("");
        message.success(`已追加 ${additions.length} 个 Open Pose & Costume 图库，保存并同步后生效`);
    };

    const saveAndSyncGitHub = async () => {
        if (!githubSource || githubSyncing) return;
        if (!githubSource.feeds.length || githubSource.feeds.some((feed) => !feed.dataUrl.trim())) {
            message.error("请至少配置一个图库，并填写每个图库的数据 JSON 地址");
            return;
        }
        setGithubSyncing(true);
        setGithubLastSyncError("");
        try {
            await updateGitHubAssetSource(githubSource);
            const result = await syncGitHubAssets();
            setGithubLastSyncAt(result.lastSyncAt);
            setGithubLastSyncCount(result.fetched);
            message.success(`GitHub 素材同步完成：${result.feeds.length} 个图库，读取 ${result.fetched} 条，新增 ${result.created} 条，更新 ${result.updated} 条`);
            setGithubOpen(false);
            await reload();
        } catch (error) {
            const detail = error instanceof Error ? error.message : "GitHub 素材同步失败";
            setGithubLastSyncError(detail);
            message.error(detail);
        } finally {
            setGithubSyncing(false);
        }
    };

    const openCreate = () => {
        setEditing(null);
        form.setFieldsValue({
            resourceId: "",
            title: "",
            description: "",
            mediaType: "image",
            category: "material",
            primaryCategory: "",
            secondaryCategory: "",
            tagsText: "",
            sourceName: "",
            sourceUrl: "",
            licenseNote: "",
            usageNote: "",
            sortOrder: 0,
        });
        setUploadProgress(0);
        setFormOpen(true);
    };

    const openEdit = (record: OfficialAsset) => {
        setEditing(record);
        form.setFieldsValue({
            resourceId: record.resourceId,
            title: record.title,
            description: record.description,
            mediaType: record.mediaType,
            category: record.category,
            primaryCategory: record.primaryCategory,
            secondaryCategory: record.secondaryCategory,
            tagsText: record.tags.join("，"),
            sourceName: record.sourceName,
            sourceUrl: record.sourceUrl,
            licenseNote: record.licenseNote,
            usageNote: record.usageNote,
            sortOrder: record.sortOrder,
        });
        setUploadProgress(0);
        setFormOpen(true);
    };

    const handleUploadFile = async (file: File | null) => {
        if (!file || uploading) return;
        const kind: OfficialAssetMediaType | null = file.type.startsWith("video/") ? "video" : file.type.startsWith("image/") ? "image" : null;
        if (!kind) {
            message.error("只支持图片或视频文件");
            return;
        }
        setUploading(true);
        setUploadProgress(0);
        try {
            const resource = await uploadResourceFile(file, kind, { fileName: file.name }, (uploaded, totalBytes) => {
                setUploadProgress(totalBytes > 0 ? Math.round((uploaded / totalBytes) * 100) : 0);
            });
            form.setFieldsValue({ resourceId: resource.id, mediaType: kind });
            const currentTitle = String(form.getFieldValue("title") || "").trim();
            if (!currentTitle) {
                form.setFieldsValue({ title: file.name.replace(/\.[^.]+$/, "") });
            }
            message.success("文件已上传，可继续填写素材信息后保存");
        } catch (error) {
            // uploadResourceFile 已把分片/直传失败归一成 ResourceUploadError，
            // 这里只展示真实错误，不当成功。
            message.error(error instanceof Error ? error.message : "文件上传失败");
        } finally {
            if (fileInputRef.current) fileInputRef.current.value = "";
            setUploading(false);
        }
    };

    const submitForm = async (values: OfficialAssetFormValues) => {
        const resourceId = values.resourceId.trim();
        if (!resourceId) {
            message.error("请先上传文件或填写资源 ID");
            return;
        }
        const body: CreateOfficialAssetBody = {
            resourceId,
            title: values.title.trim(),
            description: values.description?.trim() || "",
            mediaType: values.mediaType,
            category: normalizeAssetCategory(values.category),
            primaryCategory: values.primaryCategory?.trim() || "",
            secondaryCategory: values.secondaryCategory?.trim() || "",
            tags: parseTagsText(values.tagsText || ""),
            sourceName: values.sourceName?.trim() || "",
            sourceUrl: values.sourceUrl?.trim() || "",
            licenseNote: values.licenseNote?.trim() || "",
            usageNote: values.usageNote?.trim() || "",
            sortOrder: values.sortOrder ?? 0,
        };
        setFormSaving(true);
        try {
            if (editing) {
                await updateOfficialAsset(editing.id, body);
                message.success("官方素材已保存");
            } else {
                await createOfficialAsset(body);
                message.success("官方素材已创建为草稿，请发布后用户才可见");
            }
            setFormOpen(false);
            setPage(1);
            await reload();
        } catch (error) {
            message.error(error instanceof Error ? error.message : "保存失败");
        } finally {
            setFormSaving(false);
        }
    };

    const runPublish = async (record: OfficialAsset) => {
        setSavingId(record.id);
        try {
            await publishOfficialAsset(record.id);
            message.success(`“${record.title}”已发布`);
            await reload();
        } catch (error) {
            message.error(error instanceof Error ? error.message : "发布失败");
        } finally {
            setSavingId("");
        }
    };

    const runUnpublish = (record: OfficialAsset) => {
        modal.confirm({
            title: `下架“${record.title}”？`,
            content: "下架后用户不能再浏览或新引用该素材。已有画布引用的访问仍在完善中，下架前请确认相关用户不再需要该素材。",
            okText: "确认下架",
            cancelText: "取消",
            onOk: async () => {
                setSavingId(record.id);
                try {
                    await unpublishOfficialAsset(record.id);
                    message.success(`“${record.title}”已下架`);
                    await reload();
                } catch (error) {
                    message.error(error instanceof Error ? error.message : "下架失败");
                    throw error;
                } finally {
                    setSavingId("");
                }
            },
        });
    };

    const runDelete = (record: OfficialAsset) => {
        modal.confirm({
            title: `删除草稿“${record.title}”？`,
            content: "仅未发布且未被任何用户导入的草稿可以删除；删除后不可恢复，但已上传的资源文件会保留。",
            okText: "确认删除",
            okButtonProps: { danger: true },
            cancelText: "取消",
            onOk: async () => {
                setSavingId(record.id);
                try {
                    await deleteOfficialAsset(record.id);
                    message.success("草稿已删除");
                    await reload();
                } catch (error) {
                    message.error(error instanceof Error ? error.message : "删除失败");
                    throw error;
                } finally {
                    setSavingId("");
                }
            },
        });
    };

    const columns: ColumnsType<OfficialAsset> = [
        {
            title: "素材",
            key: "cover",
            width: 96,
            render: (_, record) => (
                <div className="relative h-14 w-20 shrink-0 overflow-hidden rounded-md bg-muted">
                    <CachedResourceImage
                        storageKey={record.remote ? undefined : record.coverStorageKey}
                        src={record.externalThumbnailUrl || record.externalUrl}
                        alt={record.title}
                        eager
                        decoding="async"
                        className="h-full w-full object-cover"
                        fallback={<div className="grid h-full w-full place-items-center text-foreground/40">{mediaTypeIcon(record.mediaType)}</div>}
                    />
                    {record.mediaType === "video" && record.durationMs > 0 ? <span className="absolute bottom-1 right-1 rounded bg-black/60 px-1 text-[10px] leading-4 text-white">{formatDurationMs(record.durationMs)}</span> : null}
                </div>
            ),
        },
        {
            title: "标题",
            key: "title",
            render: (_, record) => (
                <div className="grid min-w-0 gap-1">
                    <AdminRecordCell primary={record.title} secondary={record.description} />
                    {record.tags.length ? (
                        <div className="flex min-w-0 items-center gap-1" title={record.tags.join("、")}>
                            {record.tags.slice(0, 3).map((tag) => (
                                <AdminFieldTag key={tag}>{tag}</AdminFieldTag>
                            ))}
                            {record.tags.length > 3 ? (
                                <span className="shrink-0 text-xs text-[var(--admin-text-muted)]" title={record.tags.slice(3).join("、")}>
                                    +{record.tags.length - 3}
                                </span>
                            ) : null}
                        </div>
                    ) : null}
                </div>
            ),
        },
        {
            title: "状态",
            key: "status",
            width: 96,
            align: "center",
            render: (_, record) => <AdminStatusBadge label={STATUS_META[record.status].label} tone={STATUS_META[record.status].tone} />,
        },
        {
            title: "类型",
            key: "mediaType",
            width: 88,
            align: "center",
            render: (_, record) => <AdminFieldTag>{MEDIA_TYPE_LABELS[record.mediaType]}</AdminFieldTag>,
        },
        {
            title: "素材分类",
            key: "category",
            width: 168,
            render: (_, record) => (
                <div className="grid gap-1">
                    <AdminFieldTag>{record.primaryCategory || "其他素材"}</AdminFieldTag>
                    <span className="text-xs text-[var(--admin-text-muted)]" title={record.secondaryCategory}>
                        {record.secondaryCategory || "其他"} · {assetCategoryLabel(record.category)}
                    </span>
                </div>
            ),
        },
        {
            title: "排序",
            key: "sortOrder",
            width: 92,
            align: "center",
            render: (_, record) => (
                <SortOrderCell
                    key={`${record.id}:${record.sortOrder}`}
                    value={record.sortOrder}
                    disabled={savingId === record.id}
                    onSave={async (next) => {
                        if (next === record.sortOrder) return;
                        setSavingId(record.id);
                        try {
                            await updateOfficialAssetSortOrder(record.id, next);
                            message.success("排序已保存");
                            await reload();
                        } catch (error) {
                            message.error(error instanceof Error ? error.message : "保存排序失败");
                        } finally {
                            setSavingId("");
                        }
                    }}
                />
            ),
        },
        {
            title: "更新时间",
            key: "updatedAt",
            width: 116,
            render: (_, record) => <AdminRecordTime value={record.updatedAt} />,
        },
        {
            title: "操作",
            key: "actions",
            width: 208,
            align: "right",
            render: (_, record) => (
                <div className="flex items-center justify-end gap-1">
                    <Button type="text" size="small" icon={<Eye className="size-3.5" />} aria-label={`预览 ${record.title}`} onClick={() => setPreview(record)}>
                        预览
                    </Button>
                    <Button type="text" size="small" icon={<Pencil className="size-3.5" />} aria-label={`编辑 ${record.title}`} onClick={() => openEdit(record)}>
                        编辑
                    </Button>
                    {record.status === "published" ? (
                        <Button type="text" size="small" loading={savingId === record.id} onClick={() => runUnpublish(record)}>
                            下架
                        </Button>
                    ) : (
                        <Button type="text" size="small" loading={savingId === record.id} onClick={() => void runPublish(record)}>
                            发布
                        </Button>
                    )}
                    {record.status === "draft" ? (
                        <Button type="text" size="small" danger icon={<Trash2 className="size-3.5" />} aria-label={`删除草稿 ${record.title}`} onClick={() => runDelete(record)}>
                            删除
                        </Button>
                    ) : null}
                </div>
            ),
        },
    ];

    const paginated = items;

    return (
        <AdminPageFrame
            title="官方素材库"
            description="管理官方图片、视频素材：上传、编辑、发布、下架与排序。已发布素材对所有用户可见。"
            actions={
                <>
                    <Button icon={<RefreshCw className="size-4" />} loading={loading} onClick={() => void reload()}>
                        刷新
                    </Button>
                    <Button icon={<GitBranch className="size-4" />} onClick={() => void openGitHubSync()}>
                        GitHub 素材同步
                    </Button>
                    <Button type="primary" icon={<CloudUpload className="size-4" />} onClick={openCreate}>
                        上传素材
                    </Button>
                </>
            }
        >
            <AdminDataTable
                toolbar={
                    <Input
                        className="app-list-search"
                        allowClear
                        prefix={<Search className="size-4 text-foreground/40" />}
                        value={search}
                        aria-label="搜索官方素材"
                        placeholder="搜索标题、介绍或标签"
                        onChange={(event) => {
                            setSearch(event.target.value);
                            setSecondaryCategory("all");
                            setPage(1);
                        }}
                    />
                }
                toolbarFilters={
                    <>
                        <Select
                            aria-label="筛选媒体类型"
                            className="w-32"
                            value={mediaType}
                            onChange={(value) => {
                                setMediaType(value as OfficialAssetMediaType | "all");
                                setSecondaryCategory("all");
                                setPage(1);
                            }}
                            options={[
                                { value: "all", label: "全部类型" },
                                { value: "image", label: "图片" },
                                { value: "video", label: "视频" },
                            ]}
                        />
                        <Select
                            aria-label="筛选分类"
                            className="w-32"
                            value={category}
                            onChange={(value) => {
                                setCategory(String(value));
                                setSecondaryCategory("all");
                                setPage(1);
                            }}
                            options={[{ value: "all", label: "全部分类" }, ...ASSET_CATEGORY_OPTIONS]}
                        />
                        <Select
                            aria-label="筛选一级分类"
                            className="w-36"
                            value={primaryCategory}
                            onChange={(value) => {
                                setPrimaryCategory(String(value));
                                setSecondaryCategory("all");
                                setPage(1);
                            }}
                            options={[{ value: "all", label: "全部一级分类" }, ...primaryCategoryOptions.map((value) => ({ value, label: value }))]}
                        />
                        <Select
                            aria-label="筛选二级分类"
                            className="w-36"
                            value={secondaryCategory}
                            onChange={(value) => {
                                setSecondaryCategory(String(value));
                                setPage(1);
                            }}
                            options={[{ value: "all", label: "全部二级分类" }, ...secondaryCategoryOptions.map((value) => ({ value, label: value }))]}
                        />
                        <Select
                            aria-label="筛选状态"
                            className="w-32"
                            value={status}
                            onChange={(value) => {
                                setStatus(value as OfficialAssetStatus | "all");
                                setSecondaryCategory("all");
                                setPage(1);
                            }}
                            options={[
                                { value: "all", label: "全部状态" },
                                { value: "draft", label: "草稿" },
                                { value: "published", label: "已发布" },
                                { value: "unpublished", label: "已下架" },
                            ]}
                        />
                    </>
                }
                toolbarActive={hasFilters}
                onReset={resetFilters}
                skeletonColumns={8}
                table={{
                    className: "app-data-table",
                    size: "small",
                    sticky: true,
                    rowKey: (item) => item.id,
                    loading,
                    columns,
                    dataSource: paginated,
                    pagination: false,
                    scroll: { x: 1120 },
                }}
                empty={<AdminTableEmpty filtered={hasFilters} title={hasFilters ? undefined : "还没有官方素材"} description={hasFilters ? undefined : "点右上角“上传素材”，先传文件再填信息，发布后用户才可见。"} />}
                footer={
                    <PaginationBar
                        alwaysShow
                        current={page}
                        pageSize={pageSize}
                        total={total}
                        onChange={(nextPage, nextPageSize) => {
                            setPage(nextPageSize !== pageSize ? 1 : nextPage);
                            setPageSize(nextPageSize);
                        }}
                    />
                }
            />

            <Modal
                title={editing ? `编辑官方素材` : "上传官方素材"}
                open={formOpen}
                destroyOnClose
                footer={null}
                width={640}
                onCancel={() => {
                    if (!formSaving && !uploading) setFormOpen(false);
                }}
            >
                <input ref={fileInputRef} type="file" hidden accept="image/*,video/*" onChange={(event) => void handleUploadFile(event.target.files?.[0] ?? null)} />
                <Form form={form} layout="vertical" onFinish={(values) => void submitForm(values)} initialValues={{ mediaType: "image", category: "material", sortOrder: 0 }}>
                    <Form.Item label="文件">
                        <div className="flex flex-wrap items-center gap-2">
                            <Button icon={<CloudUpload className="size-4" />} loading={uploading} disabled={uploading} onClick={() => fileInputRef.current?.click()}>
                                {uploading ? "正在上传" : "选择图片或视频文件"}
                            </Button>
                            {uploading ? <Progress percent={uploadProgress} size="small" className="w-40" /> : null}
                            <span className="text-xs text-foreground/48">上传后自动填入资源 ID 与标题；也可直接填写已有资源的 ID。</span>
                        </div>
                    </Form.Item>
                    <Form.Item label="资源 ID" name="resourceId" rules={[{ required: true, message: "请先上传文件或填写资源 ID" }]}>
                        <Input placeholder="上传文件后自动填入，或粘贴已有资源的 ID" />
                    </Form.Item>
                    <Form.Item
                        label="标题"
                        name="title"
                        rules={[
                            { required: true, message: "请填写标题" },
                            { max: 120, message: "标题最多 120 字" },
                        ]}
                    >
                        <Input placeholder="给用户看的标题" maxLength={120} showCount />
                    </Form.Item>
                    <Form.Item label="介绍" name="description">
                        <Input.TextArea rows={2} placeholder="一句话介绍这份素材" maxLength={500} showCount />
                    </Form.Item>
                    <div className="grid grid-cols-3 gap-3">
                        <Form.Item label="媒体类型" name="mediaType" rules={[{ required: true }]}>
                            <Select
                                options={[
                                    { value: "image", label: "图片" },
                                    { value: "video", label: "视频" },
                                ]}
                            />
                        </Form.Item>
                        <Form.Item label="分类" name="category">
                            <Select options={ASSET_CATEGORY_OPTIONS} />
                        </Form.Item>
                        <Form.Item label="排序" name="sortOrder" tooltip="数字越小越靠前">
                            <InputNumber min={0} className="w-full" />
                        </Form.Item>
                    </div>
                    <div className="grid grid-cols-2 gap-3">
                        <Form.Item label="一级分类" name="primaryCategory" tooltip="用于用户端图库筛选，例如“写实服装”“人物姿势”；留空显示为“其他素材”">
                            <Input placeholder="例如：写实服装" maxLength={80} showCount />
                        </Form.Item>
                        <Form.Item label="二级分类" name="secondaryCategory" tooltip="一级分类下的细分类型，例如“春装”“站姿”“短发”；留空显示为“其他”">
                            <Input placeholder="例如：春装" maxLength={120} showCount />
                        </Form.Item>
                    </div>
                    <Form.Item label="标签" name="tagsText" tooltip="多个标签用逗号分隔；最多 20 个，单个最多 40 字">
                        <Input placeholder="例如：夜景，城市，空镜" />
                    </Form.Item>
                    <div className="grid grid-cols-2 gap-3">
                        <Form.Item label="来源" name="sourceName">
                            <Input placeholder="来源名称，如出彩官方" />
                        </Form.Item>
                        <Form.Item label="来源链接" name="sourceUrl">
                            <Input placeholder="https://…" />
                        </Form.Item>
                    </div>
                    <Form.Item label="版权说明" name="licenseNote">
                        <Input.TextArea rows={2} placeholder="版权归属与授权范围" maxLength={500} showCount />
                    </Form.Item>
                    <Form.Item label="使用说明" name="usageNote">
                        <Input.TextArea rows={2} placeholder="建议用法、适用场景" maxLength={500} showCount />
                    </Form.Item>
                    <div className="flex justify-end gap-2">
                        <Button disabled={formSaving || uploading} onClick={() => setFormOpen(false)}>
                            取消
                        </Button>
                        <Button type="primary" htmlType="submit" loading={formSaving} disabled={uploading}>
                            {editing ? "保存修改" : "创建草稿"}
                        </Button>
                    </div>
                </Form>
            </Modal>

            <AdminDrawer detail title={preview?.title} open={Boolean(preview)} onClose={() => setPreview(null)}>
                {preview ? (
                    <div className="admin-record-layout">
                        <div className="space-y-5">
                            <div className="flex flex-wrap items-center gap-2">
                                <AdminStatusBadge label={STATUS_META[preview.status].label} tone={STATUS_META[preview.status].tone} />
                                <AdminFieldTag>{MEDIA_TYPE_LABELS[preview.mediaType]}</AdminFieldTag>
                                <AdminFieldTag>{preview.primaryCategory}</AdminFieldTag>
                                <AdminFieldTag>{preview.secondaryCategory}</AdminFieldTag>
                                <AdminFieldTag>{assetCategoryLabel(preview.category)}</AdminFieldTag>
                            </div>
                            <AdminRecordFacts
                                title="素材信息"
                                entries={[
                                    ["更新时间", formatDateTime(preview.updatedAt)],
                                    [
                                        "来源",
                                        preview.sourceUrl ? (
                                            <a href={preview.sourceUrl} target="_blank" rel="noreferrer" className="underline">
                                                {preview.sourceName || preview.sourceUrl}
                                            </a>
                                        ) : (
                                            preview.sourceName || "—"
                                        ),
                                    ],
                                    ["版权说明", preview.licenseNote || "—"],
                                    ["使用说明", preview.usageNote || "—"],
                                    [
                                        "标签",
                                        preview.tags.length ? (
                                            <div className="flex flex-wrap gap-1">
                                                {preview.tags.map((tag) => (
                                                    <AdminFieldTag key={tag}>{tag}</AdminFieldTag>
                                                ))}
                                            </div>
                                        ) : (
                                            "—"
                                        ),
                                    ],
                                ]}
                            />
                            {preview.description ? <p className="whitespace-pre-wrap text-sm text-[var(--admin-text-secondary)] [overflow-wrap:anywhere]">{preview.description}</p> : null}
                        </div>
                        <div className="overflow-hidden rounded-lg bg-muted max-[959px]:order-first">
                            {preview.mediaType === "video" ? (
                                <video className="max-h-[70dvh] w-full" controls preload="metadata" src={resourceFileUrl(preview.resourceId)} />
                            ) : preview.mediaType === "audio" ? (
                                <div className="grid min-h-32 place-items-center p-6">
                                    <audio className="w-full" controls preload="metadata" src={resourceFileUrl(preview.resourceId)} />
                                </div>
                            ) : (
                                <CachedResourceImage
                                    storageKey={preview.remote ? undefined : preview.coverStorageKey}
                                    src={preview.externalThumbnailUrl || preview.externalUrl}
                                    alt={preview.title}
                                    eager
                                    className="max-h-[70dvh] w-full object-contain"
                                    fallback={
                                        <div className="grid h-48 place-items-center text-foreground/40">
                                            <ImageIcon className="size-8" />
                                        </div>
                                    }
                                />
                            )}
                        </div>
                    </div>
                ) : null}
            </AdminDrawer>

            <Modal
                title="GitHub 素材同步"
                open={githubOpen}
                width={900}
                styles={{ body: { maxHeight: "68vh", overflowY: "auto" } }}
                onCancel={() => {
                    if (!githubSyncing) setGithubOpen(false);
                }}
                footer={
                    <div className="flex items-center justify-between gap-3">
                        <div className="flex flex-wrap items-center gap-2">
                            <Button disabled={githubSyncing || githubLoading} onClick={applyDeeyuTemplate}>
                                载入 Deeyu 六图库
                            </Button>
                            <Button disabled={githubSyncing || githubLoading} onClick={appendOpenPoseCostumeTemplate}>
                                追加 Open Pose 三图库
                            </Button>
                        </div>
                        <div className="flex gap-2">
                            <Button disabled={githubSyncing} onClick={() => setGithubOpen(false)}>
                                取消
                            </Button>
                            <Button type="primary" icon={<CloudDownload className="size-4" />} loading={githubSyncing} disabled={githubLoading || !githubSource} onClick={() => void saveAndSyncGitHub()}>
                                保存并同步
                            </Button>
                        </div>
                    </div>
                }
            >
                {githubLoading ? (
                    <p className="py-8 text-center text-sm text-foreground/55">正在读取 GitHub 素材源配置…</p>
                ) : githubSource ? (
                    <Form layout="vertical">
                        <div className="rounded-md border border-border/60 bg-muted/25 px-3 py-2 text-xs leading-5 text-foreground/60">
                            同步会分别读取每个图库的 JSON 元数据，并把图片地址保存为远程素材；不会把图片复制进对象存储。相同记录 ID 会按图库分开保存，不会被其他图库覆盖。
                        </div>
                        <div className="grid grid-cols-2 gap-3">
                            <Form.Item label="素材源名称">
                                <Input value={githubSource.name} maxLength={240} onChange={(event) => patchGitHubSource({ name: event.target.value })} />
                            </Form.Item>
                            <Form.Item label="GitHub 仓库地址">
                                <Input value={githubSource.repoUrl} placeholder="https://github.com/owner/repo" onChange={(event) => patchGitHubSource({ repoUrl: event.target.value })} />
                            </Form.Item>
                        </div>
                        <div className="mb-2 flex items-center justify-between">
                            <div>
                                <strong className="text-sm">图库数据源</strong>
                                <span className="ml-2 text-xs text-foreground/50">{githubSource.feeds.length} 个</span>
                            </div>
                            <Button size="small" disabled={githubSource.feeds.length >= 24} onClick={addGitHubFeed}>
                                添加图库
                            </Button>
                        </div>
                        <div className="grid gap-3">
                            {githubSource.feeds.map((feed, index) => (
                                <div key={`${feed.id}-${index}`} className="border-t border-border/70 pt-3 first:border-t-0 first:pt-0">
                                    <div className="grid grid-cols-[160px_minmax(0,1fr)_40px] items-center gap-2">
                                        <Select aria-label={`${feed.name || "图库"}类型`} value={feed.kind} options={GITHUB_FEED_KIND_OPTIONS} onChange={(value) => patchGitHubFeed(index, { kind: value as GitHubAssetFeedKind })} />
                                        <Input value={feed.name} maxLength={80} placeholder="图库名称" onChange={(event) => patchGitHubFeed(index, { name: event.target.value })} />
                                        <Button type="text" danger aria-label={`删除${feed.name || "图库"}`} disabled={githubSource.feeds.length <= 1 || githubSyncing} onClick={() => removeGitHubFeed(index)}>
                                            <Trash2 className="size-4" />
                                        </Button>
                                    </div>
                                    <div className="mt-2 grid grid-cols-2 gap-2">
                                        <Input value={feed.dataUrl} placeholder="数据 JSON 地址" onChange={(event) => patchGitHubFeed(index, { dataUrl: event.target.value })} />
                                        <Input value={feed.assetBaseUrl} placeholder="图片 Base URL，可留空使用绝对地址" onChange={(event) => patchGitHubFeed(index, { assetBaseUrl: event.target.value })} />
                                    </div>
                                    <div className="mt-2 grid grid-cols-[minmax(0,1fr)_minmax(0,1fr)] gap-2">
                                        <Select
                                            aria-label={`${feed.name || "图库"}远程引用策略`}
                                            value={feed.remoteReferencePolicy || "url_only"}
                                            options={REMOTE_REFERENCE_POLICY_OPTIONS}
                                            onChange={(value) => patchGitHubFeed(index, { remoteReferencePolicy: value as OfficialAssetRemoteReferencePolicy })}
                                        />
                                        <span className="self-center text-xs leading-5 text-foreground/50">新图库默认仅远程 URL。只有确认授权允许的来源才可选择按需临时读取。</span>
                                    </div>
                                    {feed.sourceName || feed.repoUrl ? (
                                        <div className="mt-1 text-xs leading-5 text-foreground/50">
                                            来源：{feed.sourceName || "第三方图库"}
                                            {feed.repoUrl ? <span className="ml-2 break-all">{feed.repoUrl}</span> : null}
                                        </div>
                                    ) : null}
                                </div>
                            ))}
                        </div>
                        <div className="grid grid-cols-2 gap-3">
                            <Form.Item label="版权说明">
                                <Input.TextArea rows={3} value={githubSource.licenseNote} maxLength={4000} onChange={(event) => patchGitHubSource({ licenseNote: event.target.value })} />
                            </Form.Item>
                            <Form.Item label="使用说明">
                                <Input.TextArea rows={3} value={githubSource.usageNote} maxLength={4000} onChange={(event) => patchGitHubSource({ usageNote: event.target.value })} />
                            </Form.Item>
                        </div>
                        <div className="text-xs text-foreground/52">
                            {githubLastSyncAt ? `上次同步：${formatDateTime(githubLastSyncAt)}，${githubLastSyncCount} 条` : "尚未同步"}
                            {githubLastSyncError ? <span className="ml-2 text-red-600">{githubLastSyncError}</span> : null}
                        </div>
                    </Form>
                ) : null}
            </Modal>
        </AdminPageFrame>
    );
}

function SortOrderCell({ value, disabled, onSave }: { value: number; disabled: boolean; onSave: (next: number) => Promise<void> }) {
    const [current, setCurrent] = useState(value);
    useEffect(() => setCurrent(value), [value]);
    return (
        <InputNumber min={0} value={current} disabled={disabled} aria-label="排序" className="w-20" onChange={(next) => setCurrent(typeof next === "number" ? next : value)} onBlur={() => void onSave(current)} onPressEnter={() => void onSave(current)} />
    );
}
