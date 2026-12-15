# Canvas External Agent MCP Bridge

在画布 Agent 设置的「MCP 与工具」中生成连接密钥，然后启动：

```bash
node tools/canvas-mcp-bridge.mjs \
  --url https://canvas.example.com \
  --token <连接密钥>
```

桥接进程通过 stdio MCP 向 Codex、Claude Code、OpenCode、WorkBuddy、
DeepSeek Harness 以及其他兼容 MCP stdio 的客户端暴露画布工具。工具只操作
当前密钥所属账号的画布，不会读取服务器文件或使用服务器上的其他账号。

`canvas_generate_image` 会在指定画布创建一个加载中的图片节点，再通过现有
模型路由、任务队列、积分预授权和失败退款发起生成。画布打开后按节点里的
任务 ID 自动取回结果；也可以先用返回的 `taskId` 调用 `canvas_task` 查询。
只读工具不扣积分。

连接密钥只保存 SHA-256 摘要，服务端不回显原文。每个账号最多保留 10 个有效
密钥，旧密钥可以在「MCP 与工具」中单独删除；生成密钥后请放到本机 MCP
配置中，不要提交到 Git 仓库。

常用 MCP 配置：

```json
{
  "mcpServers": {
    "canvas": {
      "command": "node",
      "args": [
        "I:/NEW API/open-ai-canvas-private/tools/canvas-mcp-bridge.mjs",
        "--url",
        "https://canvas.example.com",
        "--token",
        "<连接密钥>"
      ]
    }
  }
}
```

Claude Code、OpenCode 和 WorkBuddy 的配置界面通常也接受同一组
`command`、`args`。如果客户端使用 JSON 配置，直接复制上面的 `canvas`
服务项；如果客户端要求手动填写，命令为 `node`，参数为：

```text
tools/canvas-mcp-bridge.mjs --url https://canvas.example.com --token <连接密钥>
```

Windows 的绝对路径使用 `/` 或双反斜杠。相对路径必须从本仓库根目录启动。
