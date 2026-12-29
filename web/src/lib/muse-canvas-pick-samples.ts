export const MUSE_CANVAS_PICK_SAMPLE_COUNT = 31;
export const MUSE_CANVAS_PICK_SAMPLE_ROOT = "muse-voice-samples/v4";

export type MuseCanvasPickSample = {
    menuId: string;
    officialVoiceId: string;
    nameZh: string;
    officialName: string;
    language: string;
    sampleFile: string;
};

export const MUSE_CANVAS_PICK_SAMPLES: readonly MuseCanvasPickSample[] = [
    { menuId: "zh-snug-balcony", officialVoiceId: "avocado_v2:MAI_01_zh_cn_2dcea7d1", nameZh: "暖阳阳台", officialName: "Snug Balcony", language: "中文", sampleFile: "canvas-snug-balcony.mp3" },
    { menuId: "zh-reassuring-glider", officialVoiceId: "avocado_v2:MAI_03_zh_cn_033d776d", nameZh: "安心领航", officialName: "Reassuring Glider", language: "中文", sampleFile: "canvas-reassuring-glider.mp3" },
    { menuId: "zh-delightful-riverboat", officialVoiceId: "avocado_v2:vd_c8_zh_cn_e22f676de729", nameZh: "欢悦河船", officialName: "Delightful Riverboat", language: "中文", sampleFile: "canvas-delightful-riverboat.mp3" },
    { menuId: "zh-even-snowfall", officialVoiceId: "avocado_v2:vd_c8_zh_cn_0ab7a131d001", nameZh: "静夜初雪", officialName: "Even Snowfall", language: "中文", sampleFile: "canvas-even-snowfall.mp3" },
    { menuId: "zh-learned-lamplight", officialVoiceId: "avocado_v2:vd_c8_zh_cn_a19351c1ad4b", nameZh: "博学灯火", officialName: "Learned Lamplight", language: "中文", sampleFile: "canvas-learned-lamplight.mp3" },
    { menuId: "zh-jocular-seesaw", officialVoiceId: "avocado_v2:vd_c8_zh_cn_41f6a4480d3f", nameZh: "诙谐跷跷板", officialName: "Jocular Seesaw", language: "中文", sampleFile: "canvas-jocular-seesaw.mp3" },
    { menuId: "zh-drifting-riverside", officialVoiceId: "avocado_v2:vd_c8_zh_cn_f1ae03489192", nameZh: "悠然河畔", officialName: "Drifting Riverside", language: "中文", sampleFile: "canvas-drifting-riverside.mp3" },
    { menuId: "zh-imposing-redwood", officialVoiceId: "avocado_v2:vd_c8_zh_cn_615dc010f130", nameZh: "威严红杉", officialName: "Imposing Redwood", language: "中文", sampleFile: "canvas-imposing-redwood.mp3" },
    { menuId: "zh-rustling-orchard", officialVoiceId: "avocado_v2:vd_c8_zh_cn_0d9451fc7d6f", nameZh: "沙沙果园", officialName: "Rustling Orchard", language: "中文", sampleFile: "canvas-rustling-orchard.mp3" },
    { menuId: "ja-articulate-podium", officialVoiceId: "avocado_v2:vd5755_ja_jp_9691eb03", nameZh: "端庄播报台", officialName: "Articulate Podium", language: "日语", sampleFile: "canvas-articulate-podium.mp3" },
    { menuId: "ja-tender-chime", officialVoiceId: "avocado_v2:vd4206_ja_jp_097915d9", nameZh: "温柔风铃", officialName: "Tender Chime", language: "日语", sampleFile: "canvas-tender-chime.mp3" },
    { menuId: "ja-affirming-bookmark", officialVoiceId: "avocado_v2:MAI_01_ja_jp_0d7c0b58", nameZh: "暖心书签", officialName: "Affirming Bookmark", language: "日语", sampleFile: "canvas-affirming-bookmark.mp3" },
    { menuId: "ja-chipper-confetti", officialVoiceId: "avocado_v2:vd3850_ja_jp_8ecf5fe9", nameZh: "元气彩纸", officialName: "Chipper Confetti", language: "日语", sampleFile: "canvas-chipper-confetti.mp3" },
    { menuId: "ja-impish-jellybean", officialVoiceId: "avocado_v2:vd5007_ja_jp_34cb081f", nameZh: "俏皮糖豆", officialName: "Impish Jellybean", language: "日语", sampleFile: "canvas-impish-jellybean.mp3" },
    { menuId: "ja-eloquent-lamp", officialVoiceId: "avocado_v2:vd5597_ja_jp_feafc247", nameZh: "明亮口才灯", officialName: "Eloquent Lamp", language: "日语", sampleFile: "canvas-eloquent-lamp.mp3" },
    { menuId: "ko-measured-overpass", officialVoiceId: "avocado_v2:vdc_3756_ko_kr", nameZh: "沉稳高架", officialName: "Measured Overpass", language: "韩语", sampleFile: "canvas-measured-overpass.mp3" },
    { menuId: "ko-affable-sailboat", officialVoiceId: "avocado_v2:vdc_2561_ko_kr", nameZh: "亲和帆船", officialName: "Affable Sailboat", language: "韩语", sampleFile: "canvas-affable-sailboat.mp3" },
    { menuId: "ko-vibrant-xylophone", officialVoiceId: "avocado_v2:vd_c8_ko_kr_70bc27d3a9a6", nameZh: "活力木琴", officialName: "Vibrant Xylophone", language: "韩语", sampleFile: "canvas-vibrant-xylophone.mp3" },
    { menuId: "ko-clipped-bookmark", officialVoiceId: "avocado_v2:vd_c8_ko_kr_4b4c3cc8e5ff", nameZh: "干练书签", officialName: "Clipped Bookmark", language: "韩语", sampleFile: "canvas-clipped-bookmark.mp3" },
    { menuId: "ko-buoyant-ribbon", officialVoiceId: "avocado_v2:vdc_11859_ko_kr", nameZh: "明快丝带", officialName: "Buoyant Ribbon", language: "韩语", sampleFile: "canvas-buoyant-ribbon.mp3" },
    { menuId: "ko-wry-tugboat", officialVoiceId: "avocado_v2:vdc_13210_ko_kr", nameZh: "沙哑拖船", officialName: "Wry Tugboat", language: "韩语", sampleFile: "canvas-wry-tugboat.mp3" },
    { menuId: "en-confident-trumpet", officialVoiceId: "avocado_v2:casper", nameZh: "自信号角", officialName: "Confident Trumpet", language: "英语", sampleFile: "canvas-confident-trumpet.mp3" },
    { menuId: "en-intense-cymbal", officialVoiceId: "avocado_v2:Argue", nameZh: "强烈铙钹", officialName: "Intense Cymbal", language: "英语", sampleFile: "canvas-intense-cymbal.mp3" },
    { menuId: "en-ethereal-star", officialVoiceId: "avocado_v2:ElvenWizard", nameZh: "空灵之星", officialName: "Ethereal Star", language: "英语", sampleFile: "canvas-ethereal-star.mp3" },
    { menuId: "en-coppery-crown", officialVoiceId: "avocado_v2:lady_macbeth", nameZh: "女王王冠", officialName: "Coppery Crown", language: "英语", sampleFile: "canvas-coppery-crown.mp3" },
    { menuId: "en-satiny-moon", officialVoiceId: "avocado_v2:miles", nameZh: "柔缎月光", officialName: "Satiny Moon", language: "英语", sampleFile: "canvas-satiny-moon.mp3" },
    { menuId: "en-warm-pebble", officialVoiceId: "avocado_v2:chip", nameZh: "温润卵石", officialName: "Warm Pebble", language: "英语", sampleFile: "canvas-warm-pebble.mp3" },
    { menuId: "en-spirited-firecracker", officialVoiceId: "avocado_v2:vdc_2783", nameZh: "热烈爆竹", officialName: "Spirited Firecracker", language: "英语", sampleFile: "canvas-spirited-firecracker.mp3" },
    { menuId: "en-lively-cave", officialVoiceId: "avocado_v2:qvd_00540", nameZh: "深邃洞穴", officialName: "Lively Cave", language: "英语", sampleFile: "canvas-lively-cave.mp3" },
    { menuId: "en-soothing-ribbon", officialVoiceId: "avocado_v2:isabella", nameZh: "柔滑丝带", officialName: "Soothing Ribbon", language: "英语", sampleFile: "canvas-soothing-ribbon.mp3" },
    { menuId: "en-mellow-saxophone", officialVoiceId: "avocado_v2:Lily", nameZh: "醇厚萨克斯", officialName: "Mellow Saxophone", language: "英语", sampleFile: "canvas-mellow-saxophone.mp3" },
];

const sampleByIdentifier = new Map<string, MuseCanvasPickSample>();
for (const sample of MUSE_CANVAS_PICK_SAMPLES) {
    for (const identifier of [sample.menuId, sample.officialVoiceId, sample.nameZh, sample.officialName]) {
        sampleByIdentifier.set(identifier.trim().toLowerCase(), sample);
    }
}

export function findMuseCanvasPickSample(identifier: string) {
    const normalized = String(identifier || "")
        .trim()
        .toLowerCase();
    return normalized ? sampleByIdentifier.get(normalized) : undefined;
}

export function museCanvasPickSampleUrl(identifier: string, baseUrl?: string) {
    const sample = findMuseCanvasPickSample(identifier);
    if (!sample) return "";
    const configured = baseUrl ?? import.meta.env?.BASE_URL ?? "/";
    const base = String(configured || "/").trim() || "/";
    return `${base.endsWith("/") ? base : `${base}/`}${MUSE_CANVAS_PICK_SAMPLE_ROOT}/${sample.sampleFile}`;
}
