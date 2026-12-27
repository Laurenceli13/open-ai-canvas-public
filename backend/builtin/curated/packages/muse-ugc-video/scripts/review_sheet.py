"""审片对比图：用 ffmpeg 抽帧拼图，人脸和产品有没有走样一眼看出来。只用 Python 标准库 + ffmpeg。

用法（在项目文件夹里运行）：
  python3 review_sheet.py frames frames/ [--master ref/master.png] [--product ref/product.png]
      把 frames/ 里所有首帧拼成一张总览图，最前面放母图和产品图 → review/frames_sheet.jpg

  python3 review_sheet.py clips clips/ [--master ref/master.png] [--product ref/product.png] [--points 5]
      每段视频按 --points 个时间点抽帧，和母图、产品图拼成一行 → review/<段号>_sheet.jpg
      原尺寸的抽帧另存在 review/<段号>/，需要放大看细节时直接打开
"""
import argparse
import json
import pathlib
import shutil
import subprocess

CELL_W, CELL_H = 360, 640
COLS = 6
IMAGE_EXT = {".png", ".jpg", ".jpeg", ".webp"}


def need_ffmpeg():
    if not shutil.which("ffmpeg") or not shutil.which("ffprobe"):
        raise SystemExit("没找到 ffmpeg / ffprobe。macOS 用 brew install ffmpeg 安装。")


def run(args):
    subprocess.run(["ffmpeg", "-v", "error", "-y", *args], check=True)


def duration(video):
    out = subprocess.run(
        ["ffprobe", "-v", "error", "-show_entries", "format=duration", "-of", "json", str(video)],
        capture_output=True, text=True, check=True,
    ).stdout
    return float(json.loads(out)["format"]["duration"])


def grid(images, out, cols=COLS):
    """把若干张图缩放到同样大小的格子里，按 cols 列排成网格。"""
    images = [str(i) for i in images]
    out.parent.mkdir(parents=True, exist_ok=True)
    cell = (f"scale={CELL_W}:{CELL_H}:force_original_aspect_ratio=decrease,"
            f"pad={CELL_W}:{CELL_H}:(ow-iw)/2:(oh-ih)/2:color=black,format=rgb24")
    if len(images) == 1:
        run(["-i", images[0], "-vf", cell, "-frames:v", "1", "-q:v", "3", str(out)])
        return
    inputs, chains, labels, layout = [], [], [], []
    for i, img in enumerate(images):
        inputs += ["-i", img]
        chains.append(f"[{i}:v]{cell}[c{i}]")
        labels.append(f"[c{i}]")
        layout.append(f"{(i % cols) * CELL_W}_{(i // cols) * CELL_H}")
    graph = ";".join(chains) + ";" + "".join(labels) + \
        f"xstack=inputs={len(images)}:layout={'|'.join(layout)}:fill=black"
    run([*inputs, "-filter_complex", graph, "-frames:v", "1", "-q:v", "3", str(out)])


def anchors(args):
    return [pathlib.Path(p) for p in (args.master, args.product) if p and pathlib.Path(p).exists()]


def sheet_frames(args):
    files = sorted(p for p in pathlib.Path(args.dir).iterdir() if p.suffix.lower() in IMAGE_EXT)
    if not files:
        raise SystemExit(f"{args.dir} 里没有图片")
    out = pathlib.Path("review/frames_sheet.jpg")
    grid(anchors(args) + files, out)
    print("总览图：", out)
    print("顺序：", "、".join(["母图", "产品图"][: len(anchors(args))] + [f.stem for f in files]))


def sheet_clips(args):
    clips = sorted(pathlib.Path(args.dir).glob("*.mp4"))
    if not clips:
        raise SystemExit(f"{args.dir} 里没有 mp4")
    for clip in clips:
        total = duration(clip)
        points = [round(total * (i + 0.5) / args.points, 2) for i in range(args.points)]
        frame_dir = pathlib.Path("review") / clip.stem
        frame_dir.mkdir(parents=True, exist_ok=True)
        frames = []
        for t in points:
            f = frame_dir / f"{clip.stem}_{t:05.2f}s.png"
            run(["-ss", str(t), "-i", str(clip), "-frames:v", "1", str(f)])
            frames.append(f)
        out = pathlib.Path("review") / f"{clip.stem}_sheet.jpg"
        row = anchors(args) + frames
        grid(row, out, cols=len(row))
        print(f"{clip.stem}：{out}（时长 {total:.1f} 秒，抽帧时间点 {points}）")


def main():
    need_ffmpeg()
    p = argparse.ArgumentParser(description="审片对比图")
    p.add_argument("mode", choices=["frames", "clips"])
    p.add_argument("dir")
    p.add_argument("--master")
    p.add_argument("--product")
    p.add_argument("--points", type=int, default=5)
    args = p.parse_args()
    if args.mode == "frames":
        sheet_frames(args)
    else:
        sheet_clips(args)


if __name__ == "__main__":
    main()
