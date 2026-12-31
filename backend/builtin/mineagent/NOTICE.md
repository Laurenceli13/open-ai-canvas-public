# MineAgent 主题媒体模板说明

`discover_catalog.json` 中的 35 个可执行图片、视频和音频模板仅参考公开仓库
`https://github.com/YT-Proteus-bot/MineAgent-Templates` 的模板主题与框架名称，固定来源提交为
`7a5d8e9ac511167ddb23855a4658227ba2df2946`。

媒体提示词、示例输入、节点布局和画布快照均为影策重新设计，未复制上游模板中的
Python `code`、`preview_code`、节点结构或 `project/` 工程文件，也不在影策中运行
MineAgent 的 Agent 循环、代码解释器、RAG 或工具链。

`blueprint_catalog.json` 仅作为迁移 141 的历史输入保留，用于保证全新数据库可按顺序执行
141 和 142 两次迁移。迁移 142 会把发现广场中的 35 条记录替换为上述可执行媒体模板，
最终数据不会保留蓝图类型或蓝图标记。

上游仓库当前未附顶层开源许可证。这里仅使用主题名称制作独立的媒体模板，不宣称获得
MIT 或其他开源许可，也不分发上游源码。
