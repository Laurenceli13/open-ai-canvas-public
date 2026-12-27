"""脚本共用的小工具：读取配置。只用 Python 标准库。

配置的读取顺序：先看环境变量，没有再看 ~/.muse-ugc/.env。
密钥只在内存里使用，不打印、不写进任何文件。
"""
import os
import pathlib

ENV_FILE = pathlib.Path.home() / ".muse-ugc" / ".env"


def _load_env_file():
    values = {}
    if ENV_FILE.exists():
        for line in ENV_FILE.read_text(encoding="utf-8").splitlines():
            line = line.strip()
            if not line or line.startswith("#") or "=" not in line:
                continue
            key, value = line.split("=", 1)
            values[key.strip()] = value.strip().strip('"').strip("'")
    return values


_FILE_VALUES = _load_env_file()


def setting(name, default=""):
    """取一个配置项：环境变量优先，其次 ~/.muse-ugc/.env，空值视为没填。"""
    value = os.environ.get(name) or _FILE_VALUES.get(name) or ""
    return value or default


def require(name, hint):
    value = setting(name)
    if not value:
        raise SystemExit(f"缺少 {name}：{hint}（写进 {ENV_FILE} 或设成环境变量）")
    return value
