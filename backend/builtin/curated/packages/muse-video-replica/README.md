# Muse Video Replica Skill

把一条参考短视频拆成可直接进 **Meta Muse Video** 复刻的提示词包：先用 ffprobe/ffmpeg 把画幅、时长、帧率、切点、音轨量死，再用 10% 网格读构图坐标与真实瑕疵，按景别选微生理档或强动词档模板，最后绕开 Muse 的 5 个工程硬坑。成片跑偏时，还有一套只改 1–2 段的定向返工指令。

## 它解决什么问题

直接把视频丢给大模型说「帮我反推提示词」，模型会做语义摘要，吐给你「绝美东亚女孩、高级电影质感、氛围感十足」。这类词视频模型读不懂，只能随机补全：脸型漂移、镜头乱推、手脚穿模。

这个 skill 把「盲猜」换成「工程拆解」：所有抽象夸奖词翻译成相机和物理引擎能执行的指令，所有秒数、坐标、BPM 都有测量来源。

## 什么时候用

- 单人或少人、10 秒上下的短视频：近景自拍、全身舞、变装卡点、产品展示
- 手上有原片，能本地跑 ffmpeg
- 目标是把原片还原到「能看出是同一条」

## 什么时候别用

- 大段中文普通话口播、剧情对白
- 超过 20 秒的复杂多人群舞长镜
- 大镜面反射 + 复杂手部近景魔术
- 要求原生 4K 60fps 的商用交付

## 目录结构

```text
muse-video-replica/
├── SKILL.md                          # 入口：判断、铁律、四步摘要、交付物
├── references/
│   ├── 01-workflow.md                # 四步完整操作 + 5 组抽象词翻译 + 分段规则
│   ├── 02-prompt-templates.md        # 微生理档 / 强动词档 / 干净首帧三套模板
│   ├── 03-agent-instructions.md      # 两条 Agent 指令 + ffmpeg 命令
│   └── 04-pitfalls.md                # 5 个硬坑 + 4 类别硬复刻 + 复核清单
├── README.md
└── LICENSE
```

## 安装

### Claude Code / Codex / 支持 SKILL.md 的 Agent

把整个目录放进你的 skills 目录，例如：

```bash
git clone https://github.com/Jasper1277/muse-video-replica.git ~/.claude/skills/muse-video-replica
```

或作为项目级 skill 放进仓库的 `.claude/skills/`。

### DS Bot

在 Bot 对话里让主 Bot 把 `SKILL.md` 注册为团队 skill：

```text
把这个仓库的 SKILL.md 存成 kind=skill 的能力，名字 muse-video-replica
```

也可以把目录放到 `<workspace>/plugins/muse-video-replica/` 手动引用。

## 用法

给它一条原片：

```text
用 muse-video-replica 拆这条：/path/to/source.mp4
```

会拿到：

1. 原片拆解速览（实测规格、还原抓手、已剥离的水印/贴纸、Muse 提醒）
2. 方案 A：I2V 首帧驱动提示词
3. 方案 B：纯文直出 / 换脸版 T2V 提示词
4. 需要时的干净首帧生图提示词
5. 终检清单

成片跑偏时：

```text
用定向返工指令：原片 /path/a.mp4，成片 /path/b.mp4，问题是第 4 秒镜头自己前推
```

## 依赖

- `ffmpeg` / `ffprobe`（Mac：`brew install ffmpeg`）
- 可选：`yt-dlp`，从 X / YouTube 拉原片
- 抖音站内链接需要手动存 MP4，命令行直拉会被 Cookie 校验拦

## 产品事实会变

Muse 的时长上限、分辨率、上传限制都可能随版本变化。`SKILL.md` 和 `04-pitfalls.md` 里写的是整理时实测的边界，用前先复核；复核不到就按保守值写，并在交付时说明。

## 来源与致谢

方法与实测数据整理自 Eric（[@LiEvancool](https://x.com/LiEvancool)）的公开文章：

《用 Muse 1:1 复刻爆款视频｜实拆 10 条案例，4 步法与 5 个硬坑》
<https://x.com/LiEvancool/status/2129942885785325971>

本仓库是可执行化整理，不是原文转载。原文章中的案例数据、模板字段与工程边界归原作者；本仓库重新组织了流程、补了复核清单与合规说明。

## 许可

MIT。见 [LICENSE](LICENSE)。

## 免责声明

只用于学习、自测和自有素材。复刻他人视频、去平台水印、拿别人的人像做商用，都可能侵权。对外发布前确认素材授权。
