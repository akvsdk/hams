# Harness Wiki

这里是 Agent Harness 的结构化知识入口。旧根 `README.md` 中仍有价值的信息已迁移为下列页面；根 README 删除后，不再作为架构权威来源维护。

## 基础页面

| 页面 | 内容 |
|---|---|
| `concepts/agent-harness.md` | Harness 概念、边界和当前仓库事实。 |
| `decisions/local-first-memory.md` | 本地优先、文件优先和 `.harness/` / `.trellis/` 运行边界隔离决策。 |
| `runbooks/trellis-development-flow.md` | 仅用于开发本仓库的 Trellis 流程摘要，不属于 Harness runtime。 |
| `contracts/core-records.md` | 核心记录对象契约。 |
| `contracts/codeagent-wrapper-adapter.md` | 未来 wrapper adapter 边界。 |
| `roadmap/mvp-roadmap.md` | MVP 到迭代三路线图。 |

## 知识分区

- `incidents/`：事故和失败案例。
- `lessons/`：从失败中抽象出的可迁移经验。
- `rubrics/`：judge 评分标准和校准材料。
- `metrics/`：任务成功率、反思收益、judge 一致性、成本和延迟等指标说明。
