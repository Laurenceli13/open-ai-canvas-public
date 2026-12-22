#!/usr/bin/env python3
"""Create logical model pools for same-model multi-key channels.

The default run is a dry-run. Use --apply only after reviewing the planned
logical models. The script never edits or deletes the source channels.
"""

from __future__ import annotations

import argparse
import http.cookiejar
import json
import os
import sys
import urllib.error
import urllib.parse
import urllib.request
from collections import defaultdict


class ApiError(RuntimeError):
    pass


class ApiClient:
    def __init__(self, base_url: str, cookie: str = "") -> None:
        self.base_url = base_url.rstrip("/")
        if self.base_url.endswith("/api"):
            self.base_url = self.base_url[:-4]
        self.jar = http.cookiejar.CookieJar()
        self.opener = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(self.jar))
        self.cookie = cookie.strip()

    def request(self, method: str, path: str, payload: dict | None = None) -> object:
        url = self.base_url + "/api" + path
        body = None if payload is None else json.dumps(payload, ensure_ascii=False).encode("utf-8")
        headers = {"Accept": "application/json"}
        if body is not None:
            headers["Content-Type"] = "application/json"
        if self.cookie:
            headers["Cookie"] = self.cookie
        request = urllib.request.Request(url, data=body, headers=headers, method=method)
        try:
            with self.opener.open(request, timeout=30) as response:
                raw = response.read()
        except urllib.error.HTTPError as error:
            detail = error.read().decode("utf-8", "replace")
            raise ApiError(f"{method} {path} -> HTTP {error.code}: {detail[:1000]}") from error
        except urllib.error.URLError as error:
            raise ApiError(f"{method} {path} failed: {error.reason}") from error
        if not raw:
            return None
        parsed = json.loads(raw)
        if isinstance(parsed, dict) and "data" in parsed and "code" in parsed:
            if parsed["code"] not in (0, 200):
                raise ApiError(f"{method} {path} -> {parsed.get('msg') or parsed['code']}")
            return parsed["data"]
        return parsed

    def login(self, username: str, password: str, captcha_json: str = "") -> None:
        payload: dict[str, object] = {"username": username, "password": password}
        if captcha_json.strip():
            payload.update(json.loads(captcha_json))
        self.request("POST", "/auth/login", payload)


def canonical(value: object) -> str:
    return json.dumps(value, ensure_ascii=False, sort_keys=True, separators=(",", ":"))


def normalized_base_url(value: str) -> str:
    parsed = urllib.parse.urlsplit(value.strip())
    path = parsed.path.rstrip("/")
    return urllib.parse.urlunsplit((parsed.scheme.lower(), parsed.netloc.lower(), path, "", ""))


def active_price_signature(model: dict) -> str:
    tiers = []
    for tier in model.get("priceTiers") or []:
        if not tier.get("enabled") or not tier.get("priceConfigured"):
            continue
        tiers.append(
            {
                "selector": tier.get("selector") or {},
                "resolution": tier.get("resolution") or "*",
                "videoSeconds": int(tier.get("videoSeconds") or 0),
                "providerModelKey": tier.get("providerModelKey") or "",
                "billingMode": tier.get("billingMode") or "fixed_request",
                "unitPriceMicrocredits": int(tier.get("unitPriceMicrocredits") or 0),
                "inputTokenPriceMicrocredits": int(tier.get("inputTokenPriceMicrocredits") or 0),
                "outputTokenPriceMicrocredits": int(tier.get("outputTokenPriceMicrocredits") or 0),
                "cachedTokenPriceMicrocredits": int(tier.get("cachedTokenPriceMicrocredits") or 0),
                "cacheWriteTokenPriceMicrocredits": int(tier.get("cacheWriteTokenPriceMicrocredits") or 0),
                "tokenPriceRulesEnabled": bool(tier.get("tokenPriceRulesEnabled")),
                "tokenPriceRules": tier.get("tokenPriceRules") or [],
                "referenceVideoUnitPriceMicrocredits": int(tier.get("referenceVideoUnitPriceMicrocredits") or 0),
                "referenceVideoOutputTokenPriceMicrocredits": int(tier.get("referenceVideoOutputTokenPriceMicrocredits") or 0),
                "imagePricing": tier.get("imagePricing") or None,
            }
        )
    return canonical({"currency": model.get("priceCurrency") or "credits", "tiers": tiers})


def list_channels(client: ApiClient) -> list[dict]:
    channels: list[dict] = []
    page = 1
    while True:
        result = client.request("GET", f"/admin/channels?page={page}&pageSize=100")
        items = result.get("channels") if isinstance(result, dict) else None
        if not isinstance(items, list):
            raise ApiError("渠道列表响应缺少 channels 数组")
        channels.extend(item for item in items if isinstance(item, dict))
        if len(channels) >= int(result.get("total") or 0) or not items:
            return channels
        page += 1


def build_groups(channels: list[dict], prefix: str, client: ApiClient) -> tuple[list[dict], list[str]]:
    grouped: dict[tuple[str, str, str, str], list[dict]] = defaultdict(list)
    warnings: list[str] = []
    misclassified: set[tuple[str, str]] = set()
    wanted = prefix.lower()
    for channel in channels:
        if channel.get("enabled") is False or not str(channel.get("name") or "").lower().startswith(wanted):
            continue
        result = client.request("GET", f"/admin/channels/{urllib.parse.quote(str(channel['id']), safe='')}/models")
        models = result.get("models") if isinstance(result, dict) else None
        if not isinstance(models, list):
            raise ApiError(f"渠道 {channel.get('name')} 的模型响应缺少 models 数组")
        base_url = normalized_base_url(str(channel.get("baseUrl") or ""))
        for model in models:
            if not isinstance(model, dict) or model.get("enabled") is False:
                continue
            capability = str(model.get("capability") or "").strip().lower()
            protocol = str(model.get("protocol") or "").strip().lower()
            model_key = str(model.get("modelKey") or "").strip()
            if not model_key or not capability or not protocol:
                continue
            if "image" in model_key.lower() and capability != "image":
                misclassified.add((model_key, capability))
                continue
            grouped[(base_url, model_key, capability, protocol)].append(
                {"channel": channel, "model": model}
            )
    plans: list[dict] = []
    for (base_url, model_key, capability, protocol), entries in sorted(grouped.items()):
        if len(entries) < 2:
            continue
        signatures = {active_price_signature(entry["model"]) for entry in entries}
        if len(signatures) != 1:
            warnings.append(f"跳过 {model_key}: {len(entries)} 条线路的价格档不一致")
            continue
        first = entries[0]["model"]
        plans.append(
            {
                "code": model_key,
                "name": str(first.get("displayName") or model_key).strip() or model_key,
                "icon": str(first.get("icon") or "AgnesAI").strip(),
                "description": str(first.get("description") or "").strip(),
                "capability": capability,
                "enabled": True,
                "sortOrder": min(int(entry["model"].get("sortOrder") or 0) for entry in entries),
                "pricePolicy": "channel",
                "billingMode": "fixed_request",
                "unitPriceMicrocredits": 0,
                "inputPriceMicrocredits": 0,
                "outputPriceMicrocredits": 0,
                "cachedPriceMicrocredits": 0,
                "cacheWritePriceMicrocredits": 0,
                "legacyModelIds": [model_key],
                "routes": [
                    {
                        "channelModelId": entry["model"]["id"],
                        "enabled": True,
                        "priority": 100,
                        "weight": 1,
                    }
                    for entry in sorted(entries, key=lambda item: str(item["channel"].get("name") or ""))
                ],
                "_channelNames": [str(entry["channel"].get("name") or "") for entry in entries],
            }
        )
    for model_key, capability in sorted(misclassified):
        warnings.append(
            f"跳过 {model_key}: 当前被配置为 {capability}，与图片模型名称不符；请先修正能力/协议和价格"
        )
    return plans, warnings


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--base-url", default=os.environ.get("CANVAS_BASE_URL", "https://aigc.massmore.org"))
    parser.add_argument("--channel-prefix", default=os.environ.get("CANVAS_CHANNEL_PREFIX", "Agnes"))
    parser.add_argument("--apply", action="store_true", help="实际创建缺失的逻辑模型；默认只预览")
    args = parser.parse_args()

    client = ApiClient(args.base_url, os.environ.get("CANVAS_ADMIN_COOKIE", ""))
    if not os.environ.get("CANVAS_ADMIN_COOKIE"):
        username = os.environ.get("CANVAS_ADMIN_USERNAME", "").strip()
        password = os.environ.get("CANVAS_ADMIN_PASSWORD", "")
        if not username or not password:
            print("缺少 CANVAS_ADMIN_COOKIE，或 CANVAS_ADMIN_USERNAME / CANVAS_ADMIN_PASSWORD", file=sys.stderr)
            return 2
        client.login(username, password, os.environ.get("CANVAS_CAPTCHA_JSON", ""))

    channels = list_channels(client)
    plans, warnings = build_groups(channels, args.channel_prefix, client)
    existing_result = client.request("GET", "/admin/logical-models")
    existing_models = existing_result.get("models") if isinstance(existing_result, dict) else []
    existing_by_code = {
        str(item.get("code") or ""): item
        for item in (existing_models or [])
        if isinstance(item, dict) and item.get("code")
    }

    creates: list[dict] = []
    for plan in plans:
        route_ids = {route["channelModelId"] for route in plan["routes"]}
        existing = existing_by_code.get(plan["code"])
        if existing:
            existing_routes = {
                route.get("channelModelId")
                for route in (existing.get("routes") or [])
                if isinstance(route, dict) and route.get("enabled") is not False
            }
            if existing_routes == route_ids:
                if str(existing.get("capability") or "") != plan["capability"]:
                    warnings.append(
                        f"跳过 {plan['code']}: 已存在同名逻辑模型但能力类型为 "
                        f"{existing.get('capability')}，当前源模型为 {plan['capability']}"
                    )
                else:
                    print(f"已存在: {plan['code']} ({len(route_ids)} 条线路)")
            else:
                warnings.append(f"跳过 {plan['code']}: 已存在同名逻辑模型但线路集合不同")
            continue
        creates.append(plan)

    for warning in warnings:
        print(f"警告: {warning}", file=sys.stderr)
    for plan in creates:
        print(
            f"{'创建' if args.apply else '将创建'}: {plan['code']} · {plan['name']} · "
            f"{len(plan['routes'])} 条线路 ({', '.join(plan['_channelNames'])})"
        )
    if not args.apply:
        print(json.dumps([{k: v for k, v in plan.items() if not k.startswith("_")} for plan in creates], ensure_ascii=False, indent=2))
        print("这是预览；确认后添加 --apply 执行。")
        return 0

    for plan in creates:
        payload = {key: value for key, value in plan.items() if not key.startswith("_")}
        result = client.request("POST", "/admin/logical-models", payload)
        model = result.get("model") if isinstance(result, dict) else None
        print(f"已创建: {plan['code']} -> {model.get('id') if isinstance(model, dict) else ''}")
    return 0


if __name__ == "__main__":
    try:
        raise SystemExit(main())
    except ApiError as error:
        print(f"错误: {error}", file=sys.stderr)
        raise SystemExit(1)
