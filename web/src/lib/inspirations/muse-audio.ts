import type { CreationInspiration } from "./catalog";

// Original Muse2API parameter templates informed by the sound-direction structures in
// MiniMax-AI/skills, scenario-labs/skills, and LuoJiangYong/muse-video-skill.
export const museAudioCategoryLabels: Record<string, string> = {
    "voice-narration": "语音旁白",
    "voice-dialogue": "角色对白",
    "voice-commercial": "广告口播",
    "music-score": "纯音乐配乐",
    "music-ambience": "环境音乐",
    "mix-narration": "旁白混音",
    "mix-commercial": "口播混音",
    auto: "自动判断",
};

const voiceCover = "/skill-covers/dialogue-tracks.webp";
const musicCover = "/skill-covers/prompt-timeline.webp";
const mixCover = "/skill-covers/multimodal-cues.webp";
const autoCover = "/skill-covers/workbench-flow.webp";

export const museAudioInspirations: CreationInspiration[] = [
    {
        id: "muse-audio:warm-narration",
        title: "温暖治愈旁白",
        description: "voice · 中文普通话 · 温暖亲和 · 30秒",
        image: voiceCover,
        mode: "text",
        sourceId: "muse-audio",
        credit: "影策原创",
        category: "voice-narration",
        tags: ["Muse Audio", "voice", "旁白", "中文", "温暖"],
        prompt: `【Muse Audio 参数建议】
mode=voice；voice=暖阳阳台（zh-snug-balcony）；language=zh-CN；tone=Warm；speed=1.0；duration=30；background=无音乐；instructions=温暖自然、近距离、句间保留呼吸；timeout=300

用温暖、自然、像对朋友说话的中文普通话女声，录制一段【填写用途】旁白。声音不要播音腔，句尾放松，重要词稍微放慢，句与句之间保留自然呼吸。

朗读正文：
「在这里填写最终旁白文案。」

声音指令：近距离、干净、轻微室内空间感；不要背景音乐、不要夸张表演、不要新闻播报腔。`,
    },
    {
        id: "muse-audio:documentary-narration",
        title: "纪录片沉稳旁白",
        description: "voice · 中文普通话 · 沉稳克制 · 60秒",
        image: voiceCover,
        mode: "text",
        sourceId: "muse-audio",
        credit: "影策原创",
        category: "voice-narration",
        tags: ["Muse Audio", "voice", "纪录片", "中文", "沉稳"],
        prompt: `【Muse Audio 参数建议】
mode=voice；voice=沉稳可信赖的中文普通话男声；language=zh-CN；tone=Composed；speed=0.95；duration=60；background=无音乐；instructions=语速略慢、句尾下沉、保持克制；timeout=300

用沉稳、克制、可信赖的中文普通话男声录制纪录片旁白。语速略慢，句尾下沉，叙述事实时保持平静，不要煽情。

朗读正文：
「在这里填写纪录片解说词。」

声音指令：中距离、清晰咬字、低噪声、轻微空间感；不要背景音乐，不要过度强调情绪。`,
    },
    {
        id: "muse-audio:suspense-whisper",
        title: "悬疑低语旁白",
        description: "voice · 中文普通话 · 低声紧张 · 30秒",
        image: voiceCover,
        mode: "text",
        sourceId: "muse-audio",
        credit: "影策原创",
        category: "voice-narration",
        tags: ["Muse Audio", "voice", "悬疑", "低语", "中文"],
        prompt: `【Muse Audio 参数建议】
mode=voice；voice=压低音量的中文普通话旁白；language=zh-CN；tone=Dark；speed=0.9；duration=30；background=轻微低频环境声；instructions=近距离低语、清晰但不过分气声；timeout=300

用压低音量、靠近麦克风的中文普通话旁白，营造悬疑、紧张、克制的氛围。不要在句尾刻意上扬，停顿要像在观察周围。

朗读正文：
「在这里填写悬疑旁白。」

声音指令：近距离低语，清晰但不过分气声；背景只保留很轻的房间底噪或低频氛围，不要明显旋律，不要突然加大音量。`,
    },
    {
        id: "muse-audio:single-line-dialogue",
        title: "角色单句对白",
        description: "voice · 角色表演 · 中文台词 · 15秒",
        image: voiceCover,
        mode: "text",
        sourceId: "muse-audio",
        credit: "影策原创",
        category: "voice-dialogue",
        tags: ["Muse Audio", "voice", "对白", "角色", "表演"],
        prompt: `【Muse Audio 参数建议】
mode=voice；voice=按角色年龄、性别和性格选择或描述音色；language=zh-CN；tone=按角色设定；speed=1.0；duration=15；background=无音乐；instructions=保留角色语气、呼吸和句尾处理；timeout=300

用【角色年龄、性别、性格、声音质感】的中文普通话声音，表演下面这一句台词。台词只说一次，保留自然呼吸和停顿，不要朗读角色说明。

台词：
「在这里填写角色台词。」

表演要求：语气【温柔/冷淡/愤怒/疲惫/调侃】；重音放在【关键词】；句尾【收住/轻颤/上扬】；不要播音腔，不要背景音乐。`,
    },
    {
        id: "muse-audio:brand-commercial",
        title: "品牌广告口播",
        description: "voice · 品牌广告 · 亲和有力 · 30秒",
        image: voiceCover,
        mode: "text",
        sourceId: "muse-audio",
        credit: "影策原创",
        category: "voice-commercial",
        tags: ["Muse Audio", "voice", "广告", "口播", "品牌"],
        prompt: `【Muse Audio 参数建议】
mode=voice；voice=亲和有精神的中文普通话女声；language=zh-CN；tone=Friendly；speed=1.05；duration=30；background=无音乐；instructions=产品名称和核心卖点各强调一次，不要夸张促销腔；timeout=300

用亲和、有精神、不过度叫卖的中文普通话声音录制品牌广告口播。开头一句要清楚，产品名称和核心卖点各强调一次，句间留出很短的气口。

口播文案：
「在这里填写品牌广告文案。」

声音指令：近距离、干净、像在镜头前自然介绍；不要夸张促销腔，不要添加文案中没有的承诺，不要背景音乐。`,
    },
    {
        id: "muse-audio:bedtime-story",
        title: "睡前故事讲述",
        description: "voice · 中文普通话 · 轻柔缓慢 · 60秒",
        image: voiceCover,
        mode: "text",
        sourceId: "muse-audio",
        credit: "影策原创",
        category: "voice-narration",
        tags: ["Muse Audio", "voice", "睡前故事", "轻柔", "中文"],
        prompt: `【Muse Audio 参数建议】
mode=voice；voice=轻柔低缓的中文普通话声音；language=zh-CN；tone=Gentle；speed=0.85；duration=60；background=极轻环境底噪；instructions=句尾自然落下，不要突然提高音量；timeout=300

用轻柔、低缓、让人放松的中文普通话声音讲一个睡前故事。语速比日常说话慢，句尾自然落下，角色对白稍微改变语气，但不要突然提高音量。

故事正文：
「在这里填写睡前故事。」

声音指令：近距离、柔和、无锐利齿音；背景只保留极轻的房间底噪，不要旋律和明显音效。`,
    },
    {
        id: "muse-audio:english-narration",
        title: "英语自然旁白",
        description: "voice · English (US) · 自然讲述 · 30秒",
        image: voiceCover,
        mode: "text",
        sourceId: "muse-audio",
        credit: "影策原创",
        category: "voice-narration",
        tags: ["Muse Audio", "voice", "English", "旁白", "自然"],
        prompt: `【Muse Audio 参数建议】
mode=voice；voice=Warm natural American English voice；language=en-US；tone=Warm；speed=1.0；duration=30；background=无音乐；instructions=自然呼吸、放松辅音、不要播音腔；timeout=300

Read the following English narration in a warm, natural American English voice. Keep the phrasing conversational, with relaxed consonants, natural breath pauses, and no announcer-style emphasis.

Script:
"Insert the final English narration here."

Voice direction: close and clean, light room tone, no music, no exaggerated drama, no added words.`,
    },
    {
        id: "muse-audio:upbeat-ad-score",
        title: "轻快品牌广告配乐",
        description: "music · 明亮流行 · 120 BPM · 30秒",
        image: musicCover,
        mode: "text",
        sourceId: "muse-audio",
        credit: "影策原创",
        category: "music-score",
        tags: ["Muse Audio", "music", "广告", "轻快", "120 BPM"],
        prompt: `【Muse Audio 参数建议】
mode=music；duration=30；tone=Cheerful；background=纯器乐；instructions=前四秒建立明亮能量，中段保持通透，结尾干净收束；timeout=300

A bright, uplifting 120 BPM pop instrumental for a short brand commercial. Crisp claps, warm bass, clean electric guitar, light synth plucks, and a simple memorable hook. The energy rises in the first four seconds, stays open and uncluttered in the middle, and ends with a clean confident button. No vocals, no spoken words, no dark or tense textures.`,
    },
    {
        id: "muse-audio:suspense-drama-score",
        title: "悬疑短剧氛围配乐",
        description: "music · 暗色悬疑 · 75 BPM · 45秒",
        image: musicCover,
        mode: "text",
        sourceId: "muse-audio",
        credit: "影策原创",
        category: "music-score",
        tags: ["Muse Audio", "music", "悬疑", "短剧", "75 BPM"],
        prompt: `【Muse Audio 参数建议】
mode=music；duration=45；tone=Dark；background=纯器乐；instructions=由稀疏逐步增加张力，结尾回到未解决的低音；timeout=300

A restrained 75 BPM suspense score for a short drama. Low pulsing synth, sparse bowed strings, distant metallic resonance, soft heartbeat-like percussion, and long dark pauses. Start almost bare, add tension around the middle, then pull back before the final unresolved note. No vocals, no jump-scare hits, no cheerful melody, no busy drums.`,
    },
    {
        id: "muse-audio:warm-piano",
        title: "温暖钢琴治愈配乐",
        description: "music · 钢琴 · 温暖治愈 · 60秒",
        image: musicCover,
        mode: "text",
        sourceId: "muse-audio",
        credit: "影策原创",
        category: "music-score",
        tags: ["Muse Audio", "music", "钢琴", "治愈", "温暖"],
        prompt: `【Muse Audio 参数建议】
mode=music；duration=60；tone=Gentle；background=纯器乐；instructions=慢速乐句之间保留呼吸，中段略微明亮后回到安静收尾；timeout=300

A gentle solo piano piece in a warm, intimate room. Slow 68 BPM phrasing, soft felt-piano tone, simple melody, spacious left-hand chords, and natural pedal resonance. Leave room to breathe between phrases; the middle section becomes slightly hopeful, then returns to a quiet settled ending. No vocals, no drums, no electronic pads, no dramatic climax.`,
    },
    {
        id: "muse-audio:rain-night-ambience",
        title: "雨夜环境音乐",
        description: "music · 雨声与低频氛围 · 60秒",
        image: musicCover,
        mode: "text",
        sourceId: "muse-audio",
        credit: "影策原创",
        category: "music-ambience",
        tags: ["Muse Audio", "music", "环境", "雨夜", "氛围"],
        prompt: `【Muse Audio 参数建议】
mode=music；duration=60；tone=Calm；background=环境音乐；instructions=持续稳定、不抢对白、无突然雷声或鼓点；timeout=300

A quiet rainy-night atmosphere for a cinematic scene: steady soft rain on a window, distant low city hum, occasional water drips, and a very sparse warm synth pad underneath. No melody-forward hook, no drums, no voices, no sudden thunder. Keep the texture continuous and unobtrusive so dialogue could sit on top.`,
    },
    {
        id: "muse-audio:narration-with-score",
        title: "旁白 + 背景音乐同轨混音",
        description: "mix · 中文旁白 + 轻配乐 · 45秒",
        image: mixCover,
        mode: "text",
        sourceId: "muse-audio",
        credit: "影策原创",
        category: "mix-narration",
        tags: ["Muse Audio", "mix", "旁白", "配乐", "中文"],
        prompt: `【Muse Audio 参数建议】
mode=mix；language=zh-CN；voice=暖阳阳台（zh-snug-balcony）或填写自定义音色；tone=Warm；speed=1.0；duration=45；background=轻钢琴与空气感弦乐；instructions=旁白清晰，音乐始终压低；timeout=300

在同一条音轨中生成一段中文旁白与轻背景音乐的混合成品。旁白用温暖自然的中文普通话声音，音乐是克制的钢琴与空气感弦乐，音量始终低于人声，句间不要盖住呼吸和停顿。

旁白正文：
「在这里填写旁白文案。」

混音要求：人声在前景、清晰可懂；音乐在背景连续铺底；不要出现第二个人声、不要突然变响、不要音乐盖住最后一句。`,
    },
    {
        id: "muse-audio:product-voice-mix",
        title: "产品口播 + 轻配乐",
        description: "mix · 中文口播 + 明亮轻配乐 · 30秒",
        image: mixCover,
        mode: "text",
        sourceId: "muse-audio",
        credit: "影策原创",
        category: "mix-commercial",
        tags: ["Muse Audio", "mix", "口播", "产品", "配乐"],
        prompt: `【Muse Audio 参数建议】
mode=mix；language=zh-CN；voice=亲和清晰的中文普通话口播声；tone=Friendly；speed=1.05；duration=30；background=轻快原声吉他与柔和打击乐；instructions=口播优先，音乐不抢字；timeout=300

在同一条音轨中生成一段产品介绍口播和轻快背景音乐。口播用亲和、清晰的中文普通话声音，像在镜头前自然介绍；音乐使用轻快原声吉他、柔和打击乐和干净的低频，不要出现人声伴唱。

口播正文：
「在这里填写产品介绍文案。」

混音要求：产品名称和关键卖点清楚，音乐在句间稍微抬起但不盖住口播，整体明亮、简洁、不叫卖。`,
    },
    {
        id: "muse-audio:story-ambience-mix",
        title: "故事旁白 + 环境音乐",
        description: "mix · 故事旁白 + 雨夜氛围 · 60秒",
        image: mixCover,
        mode: "text",
        sourceId: "muse-audio",
        credit: "影策原创",
        category: "mix-narration",
        tags: ["Muse Audio", "mix", "故事", "环境", "雨夜"],
        prompt: `【Muse Audio 参数建议】
mode=mix；language=zh-CN；voice=轻柔克制的故事旁白声；tone=Gentle；speed=0.9；duration=60；background=雨声、远处城市底噪、极轻氛围音乐；instructions=保留停顿和环境呼吸；timeout=300

在同一条音轨中生成一段中文故事旁白和雨夜环境音乐。旁白轻柔、克制、像在讲一个真实回忆；背景有稳定雨声、远处城市低频和极轻的氛围铺底，音乐不要形成明显旋律或抢走注意力。

旁白正文：
「在这里填写故事旁白。」

混音要求：人声清楚，雨声和环境音乐始终在后景；保留句间停顿；不要额外人声、不要突然音效、不要音乐在结尾突然停止。`,
    },
    {
        id: "muse-audio:auto-natural-language",
        title: "自然语言自动判断",
        description: "auto · 让 Muse 判断语音/音乐/混合模式 · 30秒",
        image: autoCover,
        mode: "text",
        sourceId: "muse-audio",
        credit: "影策原创",
        category: "auto",
        tags: ["Muse Audio", "auto", "自然语言", "自动判断"],
        prompt: `【Muse Audio 参数建议】
mode=auto；voice=从音色库选择或留空让 Muse 自动决定；instructions=只生成需求中明确要求的人声、歌词或音效；duration=30；timeout=300

根据下面这段自然语言需求，自动判断应该生成纯语音、纯音乐，还是旁白与背景音乐混合的成品。优先保持需求中明确说出的内容，不要添加未被要求的人声、歌词或音效。

需求：
「在这里填写完整需求，例如：用温柔女声读一段 20 秒的展览欢迎词，背景只放很轻的钢琴。」`,
    },
    {
        id: "muse-audio:multilingual-announcement",
        title: "多语言场馆播报",
        description: "voice · 中英双语分段 · 清晰播报 · 30秒",
        image: voiceCover,
        mode: "text",
        sourceId: "muse-audio",
        credit: "影策原创",
        category: "voice-commercial",
        tags: ["Muse Audio", "voice", "播报", "多语言", "场馆"],
        prompt: `【Muse Audio 参数建议】
mode=voice；voice=清晰亲和的中英双语播报声；language=zh-CN + en-US；tone=Friendly；speed=1.0；duration=30；background=无音乐；instructions=中英之间留出约0.8秒停顿，不要新闻腔；timeout=300

录制一段清晰、亲和的中英双语场馆播报。先用中文普通话播报一遍，再用自然美式英语播报同一内容；两种语言之间留出 0.8 秒停顿，整体像公共空间里的礼貌提示，不要新闻腔。

中文：
「在这里填写中文播报。」

English:
"Insert the matching English announcement here."

声音指令：中距离、清晰咬字、适度空间感；不要背景音乐、不要夸张情绪、不要额外开场白。`,
    },
];

export type MuseAudioPresetConfig = {
    audioFormat: "mp3";
    audioVoice: string;
    audioLanguage: string;
    audioSpeed: string;
    audioInstructions: string;
    audioMuseMode: "voice" | "music" | "mix" | "auto";
    audioMuseDuration: string;
    audioMuseTone: string;
    audioMuseStyle: string;
    audioMuseEmotion: string;
    audioMuseBackground: string;
    audioMuseMusic: string;
    audioMuseSound: string;
    audioMuseTimeout: string;
};

const defaultMuseAudioPreset: MuseAudioPresetConfig = {
    audioFormat: "mp3",
    audioVoice: "",
    audioLanguage: "",
    audioSpeed: "1",
    audioInstructions: "",
    audioMuseMode: "voice",
    audioMuseDuration: "30",
    audioMuseTone: "",
    audioMuseStyle: "",
    audioMuseEmotion: "",
    audioMuseBackground: "",
    audioMuseMusic: "",
    audioMuseSound: "",
    audioMuseTimeout: "300",
};

function museAudioPreset(overrides: Partial<MuseAudioPresetConfig>): MuseAudioPresetConfig {
    return { ...defaultMuseAudioPreset, ...overrides };
}

/** 模板选择的是一组可执行参数，而不是只把参数说明写进提示词正文。 */
export const museAudioPresetConfigs: Record<string, MuseAudioPresetConfig> = {
    "muse-audio:warm-narration": museAudioPreset({
        audioMuseMode: "voice",
        audioMuseDuration: "30",
        audioMuseTone: "Warm",
        audioLanguage: "zh-CN",
        audioVoice: "zh-snug-balcony",
        audioSpeed: "1.0",
        audioMuseBackground: "无音乐",
        audioInstructions: "温暖自然、近距离、句间保留呼吸",
    }),
    "muse-audio:documentary-narration": museAudioPreset({
        audioMuseMode: "voice",
        audioMuseDuration: "60",
        audioMuseTone: "Composed",
        audioLanguage: "zh-CN",
        audioSpeed: "0.95",
        audioMuseBackground: "无音乐",
        audioInstructions: "语速略慢、句尾下沉、保持克制",
    }),
    "muse-audio:suspense-whisper": museAudioPreset({
        audioMuseMode: "voice",
        audioMuseDuration: "30",
        audioMuseTone: "Dark",
        audioLanguage: "zh-CN",
        audioSpeed: "0.9",
        audioMuseBackground: "轻微低频环境声",
        audioInstructions: "近距离低语、清晰但不过分气声",
    }),
    "muse-audio:single-line-dialogue": museAudioPreset({
        audioMuseMode: "voice",
        audioMuseDuration: "15",
        audioMuseTone: "按角色设定",
        audioLanguage: "zh-CN",
        audioSpeed: "1.0",
        audioMuseBackground: "无音乐",
        audioInstructions: "保留角色语气、呼吸和句尾处理",
    }),
    "muse-audio:brand-commercial": museAudioPreset({
        audioMuseMode: "voice",
        audioMuseDuration: "30",
        audioMuseTone: "Friendly",
        audioLanguage: "zh-CN",
        audioSpeed: "1.05",
        audioMuseBackground: "无音乐",
        audioInstructions: "产品名称和核心卖点各强调一次，不要夸张促销腔",
    }),
    "muse-audio:bedtime-story": museAudioPreset({
        audioMuseMode: "voice",
        audioMuseDuration: "60",
        audioMuseTone: "Gentle",
        audioLanguage: "zh-CN",
        audioSpeed: "0.85",
        audioMuseBackground: "极轻环境底噪",
        audioInstructions: "句尾自然落下，不要突然提高音量",
    }),
    "muse-audio:english-narration": museAudioPreset({
        audioMuseMode: "voice",
        audioMuseDuration: "30",
        audioMuseTone: "Warm",
        audioLanguage: "en-US",
        audioSpeed: "1.0",
        audioMuseBackground: "无音乐",
        audioInstructions: "自然呼吸、放松辅音、不要播音腔",
    }),
    "muse-audio:upbeat-ad-score": museAudioPreset({
        audioMuseMode: "music",
        audioMuseDuration: "30",
        audioMuseTone: "Cheerful",
        audioMuseBackground: "纯器乐",
        audioInstructions: "前四秒建立明亮能量，中段保持通透，结尾干净收束",
    }),
    "muse-audio:suspense-drama-score": museAudioPreset({
        audioMuseMode: "music",
        audioMuseDuration: "45",
        audioMuseTone: "Dark",
        audioMuseBackground: "纯器乐",
        audioInstructions: "由稀疏逐步增加张力，结尾回到未解决的低音",
    }),
    "muse-audio:warm-piano": museAudioPreset({
        audioMuseMode: "music",
        audioMuseDuration: "60",
        audioMuseTone: "Gentle",
        audioMuseBackground: "纯器乐",
        audioInstructions: "慢速乐句之间保留呼吸，中段略微明亮后回到安静收尾",
    }),
    "muse-audio:rain-night-ambience": museAudioPreset({
        audioMuseMode: "music",
        audioMuseDuration: "60",
        audioMuseTone: "Calm",
        audioMuseBackground: "环境音乐",
        audioInstructions: "持续稳定、不抢对白、无突然雷声或鼓点",
    }),
    "muse-audio:narration-with-score": museAudioPreset({
        audioMuseMode: "mix",
        audioMuseDuration: "45",
        audioMuseTone: "Warm",
        audioLanguage: "zh-CN",
        audioVoice: "zh-snug-balcony",
        audioSpeed: "1.0",
        audioMuseBackground: "轻钢琴与空气感弦乐",
        audioInstructions: "旁白清晰，音乐始终压低",
    }),
    "muse-audio:product-voice-mix": museAudioPreset({
        audioMuseMode: "mix",
        audioMuseDuration: "30",
        audioMuseTone: "Friendly",
        audioLanguage: "zh-CN",
        audioSpeed: "1.05",
        audioMuseBackground: "轻快原声吉他与柔和打击乐",
        audioInstructions: "口播优先，音乐不抢字",
    }),
    "muse-audio:story-ambience-mix": museAudioPreset({
        audioMuseMode: "mix",
        audioMuseDuration: "60",
        audioMuseTone: "Gentle",
        audioLanguage: "zh-CN",
        audioSpeed: "0.9",
        audioMuseBackground: "雨声、远处城市底噪、极轻氛围音乐",
        audioInstructions: "保留停顿和环境呼吸",
    }),
    "muse-audio:auto-natural-language": museAudioPreset({
        audioMuseMode: "auto",
        audioMuseDuration: "30",
        audioInstructions: "只生成需求中明确要求的人声、歌词或音效",
    }),
    "muse-audio:multilingual-announcement": museAudioPreset({
        audioMuseMode: "voice",
        audioMuseDuration: "30",
        audioMuseTone: "Friendly",
        audioLanguage: "zh-CN + en-US",
        audioSpeed: "1.0",
        audioMuseBackground: "无音乐",
        audioInstructions: "中英之间留出约0.8秒停顿，不要新闻腔",
    }),
};
