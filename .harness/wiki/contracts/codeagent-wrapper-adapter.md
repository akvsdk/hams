# Adapter Contract: codeagent-wrapper

MVP 将 `codeagent-wrapper` 视为未来外部执行器底座，但当前仓库不要求本机存在 wrapper，也不实现真实调用。

## 架构定位

- wrapper 负责多后端、动态 agents、skills 注入、会话恢复、并行执行和 worktree 隔离。
- Harness 负责长期记忆、任务编排、评估、反思、meta-judge、策略候选和门禁。
- 元认知逻辑不写死进 wrapper 内部。

## 最小输入

| 输入 | 用途 |
|---|---|
| `TaskSpec` | 描述目标、约束、工作目录和执行角色。 |
| `ContextPack` | Harness 生成的可审计 prompt/context 输入包。 |
| schema role | 由 ContextPack 中的 schema source 选择 actor、judge、meta-judge 或 architect 协议。 |
| memory context | 从 wiki/schema/manifest 选出的相关页面引用和内容。 |
| stable skills | 仅当 ContextPack 显式列出 `.harness/skills/stable` 文件时才装载。 |
| allowed paths | 限定可读写边界。 |

## 最小输出

| 输出 | 用途 |
|---|---|
| summary | 进入 `AttemptRecord.outputs`。 |
| files changed | 进入 `AttemptRecord.files_changed`。 |
| tests/checks | 进入 evaluator。 |
| cost/latency | 进入指标和门禁。 |
| session id | 支持长任务续跑。 |

## 安全边界

- judge 和 meta-judge 默认只读。
- actor 写权限受路径白名单限制。
- architect 和策略候选只能在 worktree / sandbox 中写入。
- 网络配置、系统依赖、大规模删除、发布、密钥访问和策略晋升必须人工审批。
- wrapper 不应自行扫描 `.harness/skills/stable` 并自动启用 skill；skill loading 必须来自 Harness 生成的 ContextPack。
