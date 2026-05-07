# ADR: 本地优先的 Harness 记忆工作区

## 决策

Harness workspace 使用仓库内 `.harness/`，采用 Markdown + Git + `index.md` + grep 的文件优先模型。`.trellis/workspace/` 只保存开发本项目时的 Trellis 开发者会话日志和任务工作记忆，不进入 Harness runtime。

## 原因

- 本地文件最容易审计、diff、回滚和人工修正。
- MVP 的核心风险是记忆污染和权威来源混乱，不是检索性能不足。
- `.trellis/` 负责开发流程控制面；`.harness/` 负责未来 Harness 的认知工件和运行记录，职责必须隔离。
- Harness runtime 不应依赖 Trellis task、Trellis hooks 或 Trellis sub-agent 上下文注入。
- SQLite FTS/BM25 可以在迭代一作为索引层加入，但不应成为唯一记忆源。

## 后续选项

- 迭代一：为 Markdown 页面建立 SQLite FTS/BM25 索引。
- 迭代二以后：按需要加入向量索引或图索引。
- 远程协作阶段：再评估 Cloudflare D1 / KV 等同步方案。

## 约束

- `raw/` append-only。
- wiki 页面必须保留 source refs 或可追溯来源。
- 慢回路产生的策略、skill、workflow 先进入 candidate / archive，不自动覆盖 stable。
