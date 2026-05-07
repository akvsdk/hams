# Agent Harness

Agent Harness 是 `codeagent-wrapper` 外侧的监督与演化层。它的目标不是替代执行器，也不是在 MVP 阶段训练模型权重，而是把长期记忆、任务编排、执行记录、评估、反思、meta-judge 和策略候选治理变成可审计、可回滚、可评估的文件工件。

## 当前仓库事实

- 已具备 Trellis 任务系统、工作流文档、任务 PRD、research、`implement.jsonl` / `check.jsonl`，但它们只用于开发本项目。
- 已具备多平台 AI 助手配置脚手架，包括 `.agents/`、`.claude/`、`.codex/`、`.cursor/`。
- 已具备 backend / frontend spec 占位目录，尚无项目专属运行时约定。
- 尚无应用源码、包管理清单、Go module、CI、数据库 schema、Cloudflare 集成或可执行 Harness 服务。

Trellis 不属于未来 Harness runtime 的工作流；Harness runtime 应使用 `.harness/raw`、`.harness/wiki`、`.harness/schema`、`.harness/state` 等自己的协议。

## 核心闭环

传统流程是“定义目标 -> 执行任务 -> 人工审查”。Harness 增加外部元认知闭环：

1. 记录任务输入和执行轨迹。
2. 用 evaluator 生成可复查判断。
3. 用 reflector 把失败压缩成结构化 lesson。
4. 用 meta-judge 校准 judge 和 rubric。
5. 用策略候选区提出 prompt、skill、workflow 或 routing 变化。
6. 通过 sandbox、门禁和回滚机制决定是否晋升。

## 非目标

当前 scaffold 不包含可安装 CLI、运行时服务、自动 ADAS 搜索、DPO / LoRA、向量数据库、图数据库、PVE 自动化或远程协作存储。
