# Harness Workspace

`.harness/` 是本仓库未来 Agent Harness 的本地认知工作区。它保存 Harness 运行和演化需要的知识工件、契约、候选策略和状态清单。

`.trellis/` 只用于开发这个 Harness 项目：管理本次构建任务、PRD、研究记录、检查流程和开发者会话。它不参与未来 Harness runtime 的实际工作流，也不会被 `.harness/` 复用。

当前状态：仅有文件协议和文档骨架，没有运行时代码、数据库 schema、CLI、Cloudflare 集成、向量索引或真实 `codeagent-wrapper` 调用。

## 分区

| 路径 | 职责 |
|---|---|
| `raw/` | 不可变来源、失败输入和执行轨迹。 |
| `wiki/` | 被维护的结构化知识、决策、runbook、指标和路线图。 |
| `schema/` | actor、judge、meta-judge、architect 等角色协议。 |
| `skills/` | 未来由 Harness 治理的 stable / candidate skill 工件。 |
| `archive/` | 策略候选、rollout 和评测归档。 |
| `state/` | 队列、会话、manifest 等本地状态清单。 |

## 权威入口

- `deep-research-report.md`：上游架构依据。
- `.trellis/tasks/05-06-readme-completion/prd.md`：本轮开发任务需求和边界，不是 Harness runtime 契约。
- `.harness/wiki/index.md`：Harness 知识入口。
