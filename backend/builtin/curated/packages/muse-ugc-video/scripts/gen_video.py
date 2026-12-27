"""把一批视频任务一起提交给本机 muse2api，生成完自动下载。只用 Python 标准库。

用法（在项目文件夹里运行）：
  python3 gen_video.py jobs/batch1.json clips/

jobs 文件格式（路径都相对项目文件夹）：
  [
    {"id": "A01", "image": "frames/A01.png", "prompt_file": "prompts/A01_video.txt", "duration": 7},
    {"id": "B01", "image": "frames/B01.png", "prompt": "直接写提示词也可以", "duration": 5}
  ]

输出目录里已经有 <id>.mp4 的任务会跳过。重跑某一段，先把旧文件改名。
同时跑几段由 muse2api 的并发设置决定，这里只管提交和等结果。

配置（环境变量或 ~/.muse-ugc/.env）：
  MUSE2API_KEY    必填，muse2api 的管理密钥
  MUSE2API_BASE   可选，默认 http://127.0.0.1:18610
"""
import base64
import json
import mimetypes
import pathlib
import sys
import time
import urllib.error
import urllib.parse
import urllib.request

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parent))
from common import require, setting  # noqa: E402

POLL_SECONDS = 15
MAX_WAIT_SECONDS = 30 * 60


def base_url():
    return setting("MUSE2API_BASE", "http://127.0.0.1:18610").rstrip("/")


def headers():
    key = require("MUSE2API_KEY", "muse2api 部署时自己设置的管理密钥")
    return {"Authorization": f"Bearer {key}", "Content-Type": "application/json"}


def call(method, path, body=None, timeout=60):
    req = urllib.request.Request(
        base_url() + path, method=method, headers=headers(),
        data=json.dumps(body).encode() if body is not None else None,
    )
    with urllib.request.urlopen(req, timeout=timeout) as resp:
        return json.load(resp)


def data_url(path):
    mime = mimetypes.guess_type(path)[0] or "image/png"
    return f"data:{mime};base64," + base64.b64encode(pathlib.Path(path).read_bytes()).decode()


def load_prompt(job):
    if job.get("prompt_file"):
        return pathlib.Path(job["prompt_file"]).read_text(encoding="utf-8").strip()
    if job.get("prompt"):
        return job["prompt"].strip()
    raise SystemExit(f"{job.get('id')} 没有 prompt 或 prompt_file")


def download(url, out):
    # muse2api 返回的地址可能带着它自己配置的主机名，统一换成当前使用的地址
    parsed = urllib.parse.urlparse(url)
    if parsed.path.startswith("/v1/media/"):
        url = base_url() + parsed.path
    req = urllib.request.Request(url, headers={"Authorization": headers()["Authorization"]})
    tmp = out.with_suffix(out.suffix + ".part")
    with urllib.request.urlopen(req, timeout=300) as resp, open(tmp, "wb") as f:
        f.write(resp.read())
    if tmp.stat().st_size < 10_000:
        tmp.unlink()
        raise RuntimeError("下载到的文件太小，可能不是视频")
    tmp.replace(out)


def main():
    if len(sys.argv) != 3:
        raise SystemExit("用法：python3 gen_video.py <jobs.json> <输出目录>")
    jobs = json.loads(pathlib.Path(sys.argv[1]).read_text(encoding="utf-8"))
    out_dir = pathlib.Path(sys.argv[2])
    out_dir.mkdir(parents=True, exist_ok=True)

    pending = {}
    for job in jobs:
        out = out_dir / f"{job['id']}.mp4"
        if out.exists():
            print(job["id"], "已存在，跳过", flush=True)
            continue
        body = {"prompt": load_prompt(job), "duration": int(job.get("duration", 8)), "aspect_ratio": "9:16"}
        if job.get("image"):
            if not pathlib.Path(job["image"]).exists():
                raise SystemExit(f"{job['id']} 的首帧不存在：{job['image']}")
            body["image"] = data_url(job["image"])
        try:
            task = call("POST", "/v1/videos", body)
        except urllib.error.HTTPError as e:
            print(job["id"], f"提交失败 HTTP {e.code}：{e.read().decode(errors='replace')[:300]}", flush=True)
            continue
        except urllib.error.URLError as e:
            raise SystemExit(f"连不上 muse2api（{base_url()}）：{e.reason}。确认 Docker 和 muse2api 在运行。")
        pending[task["id"]] = (job["id"], out, time.time())
        print(job["id"], "已提交", task["id"], flush=True)

    failed = []
    while pending:
        time.sleep(POLL_SECONDS)
        for tid, (jid, out, started) in list(pending.items()):
            try:
                task = call("GET", f"/v1/videos/{tid}")
            except Exception as e:  # noqa: BLE001
                print(jid, "查询出错，稍后重试：", e, flush=True)
                continue
            status = task.get("status")
            if status in ("completed", "succeeded", "success", "done"):
                try:
                    download(task["result"]["url"], out)
                    print(jid, "完成", out, flush=True)
                except Exception as e:  # noqa: BLE001
                    print(jid, "下载失败：", e, flush=True)
                    failed.append(jid)
                del pending[tid]
            elif status in ("failed", "error", "cancelled"):
                print(jid, "生成失败：", str(task.get("error") or "")[:300], flush=True)
                failed.append(jid)
                del pending[tid]
            elif time.time() - started > MAX_WAIT_SECONDS:
                print(jid, "等了 30 分钟还没好，先不等了，任务号", tid, flush=True)
                failed.append(jid)
                del pending[tid]
    if failed:
        raise SystemExit("没完成的段：" + "、".join(failed))


if __name__ == "__main__":
    main()
