# 第 0 步：选做法，建项目文件夹

**跟用户说**：开工前先定一下怎么做。手动做什么都不用装，我给你提示词，你去网页上生成，再把结果放进文件夹，我来审。自动做要先配好 API 和几个工具，配好以后生图、生视频、剪辑都由我来跑。可以先手动做一条，熟了再换自动。

## 1. 建项目文件夹

问用户视频主题和项目放在哪。没说位置就放在当前工作目录下。按 `SKILL.md` 里的结构建好文件夹，写一份 `progress.md`。

## 2. 问做法

生图、生视频、剪辑三件事分开问，可以混着来，比如生图自动、生视频手动。记进 `progress.md`。

### 手动需要什么

- **生图**：能打开 Gemini 网页版或 App，在里面选 Nano Banana Pro（有时显示为「Pro」图像模型）。网页版有使用次数限制，额度以 Google 当时的规定为准。用别的生图工具也行，要支持上传参考图。
- **生视频**：一个能正常生成视频的 Muse 账号。
- **剪辑**：CapCut 或任何你用顺手的剪辑软件。

### 自动需要什么

按用户选了自动的那几项逐个配置，已经配好的跳过。

**密钥放哪**：所有密钥写在用户电脑上的 `~/.muse-ugc/.env`，文件权限设成 600。脚本会从这里读，也会读同名环境变量。

```
GEMINI_API_KEY=
# 可选：用兼容 Gemini 接口格式的其他地址时填，留空就是 Google 官方
GEMINI_BASE_URL=
# 可选：换生图模型时填，留空就是 Nano Banana Pro
GEMINI_IMAGE_MODEL=
MUSE2API_KEY=
# 可选：muse2api 不在本机 18610 端口时填
MUSE2API_BASE=
```

**让用户自己打开文件填密钥，不要让他把密钥发到对话里。** 检查时只确认这一行有没有填，不要打印内容。

**生图：Gemini API**

1. 用户去 Google AI Studio 创建 API Key。Nano Banana Pro 一般要开通付费才能通过 API 调用，按张计费。
2. 填进 `GEMINI_API_KEY`。
3. 先告诉用户会花一张图的钱，再跑一张小图测试：

   ```bash
   python3 <skill>/scripts/gen_image.py --prompt "a red apple on a white table, phone photo" --size 1K -o ref/_test.png
   ```

   出图了就删掉测试图。报 403 或者提示没有权限，多半是还没开通付费。

**生视频：muse2api**

Muse 官方没有开放视频接口。muse2api 是一个开源项目，把 Muse 网页端变成本地接口。

1. 用户先在浏览器里登录 Muse，确认能正常生成视频。
2. 确认装了 Docker Desktop 并且正在运行（`docker info` 不报错）。
3. 按本仓库 `muse2api-patch/README.md` 部署。建议打上并发补丁，不打也能用，只是一次只能生成一段。
4. 打开 `http://127.0.0.1:18610/admin`，用 `.env` 里的 `MUSE2API_KEY` 登录管理页，添加账号，粘贴 Muse 网站 Cookie 里的 `hatch_sess`。找法：浏览器开发者工具 → Application（应用）→ Cookies → Muse 的网址 → `hatch_sess`。添加后点「测试」。
5. 测试连通，不生成视频，不占额度：

   ```bash
   curl -s -H "Authorization: Bearer <MUSE2API_KEY>" http://127.0.0.1:18610/v1/models
   ```

   返回模型列表就通了。刚启动的一两分钟可能报 502，是浏览器还在预热，等一会儿再试。

   提醒用户：端口只绑本机，不要暴露到公网；Cookie 在管理页手动粘贴就行，不需要装第三方浏览器扩展。

**剪辑：Hypit**

需要 Node.js 22.15 或更新版本：

```bash
npm install -g @hypit/hypit
npx skills add hypit-ai/hypit -g
hypit version
```

单词对齐用的 WhisperX 等工具，Hypit 第一次用到时会自己引导准备。

## 3. 审片工具（两种做法都建议装）

审片对比图要用 `ffmpeg`，`ffmpeg -version` 能跑就行，macOS 用 `brew install ffmpeg`。没有也能做，你直接看用户放进来的图和视频截图，只是慢一些。

## 完成标准

`progress.md` 里写清三件事各用什么做法，选了自动的那几项都测通了。告诉用户准备好了，进入第 1 步。

某一项暂时搞不定，可以先往下走：第 1 到第 4 步只需要说话和写字，到第 3 步才开始生图。
