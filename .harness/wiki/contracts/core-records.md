# Core Record Contracts

这些对象是未来 Harness runtime 的稳定记录边界。MVP 只定义契约，不生成数据库 schema。

## TaskSpec

任务输入契约。

| 字段 | 含义 |
|---|---|
| `task_id` | 稳定任务标识。 |
| `goal` | 目标描述。 |
| `constraints` | 硬约束、非目标、审批要求。 |
| `workdir` | 执行工作目录。 |
| `backend_role` | 期望执行角色或后端路由。 |
| `created_at` | UTC 创建时间，使用 RFC3339 JSON 时间格式。 |

MVP 持久化位置：`.harness/state/manifests/tasks.jsonl`，一行一个 JSON 对象。该 manifest 采用 append-only 方式，便于 Git 审计。

## AttemptRecord

执行轨迹和评估输入。

| 字段 | 含义 |
|---|---|
| `attempt_id` | 单次尝试标识。 |
| `task_id` | 对应任务。 |
| `status` | 尝试状态：`succeeded`、`failed`、`blocked`、`running`。 |
| `inputs` | 输入材料摘要和引用。 |
| `outputs` | 输出摘要和产物路径。 |
| `files_changed` | 变更文件列表。 |
| `tests` | 检查、测试或人工验收结果。 |
| `cost` | token、费用或资源消耗。 |
| `latency` | 端到端耗时。 |
| `created_at` | UTC 创建时间，使用 RFC3339 JSON 时间格式。 |

MVP 持久化位置：`.harness/raw/runs/<task-id>/<attempt-id>.json`。Attempt 文件创建后视为不可变记录；同一任务可以追加多个 attempt 文件。

## ContextPack

后端执行前的 prompt/context 输入包。

| 字段 | 含义 |
|---|---|
| `context_pack_id` | context pack 标识，当前由 task_id 派生。 |
| `context_pack_path` | pack 自身的 repo-relative JSON 路径。 |
| `consumer_hint` | 目标消费方提示，当前为 `codex|claude|codeagent-wrapper`。 |
| `task` | 完整 `TaskSpec` 快照。 |
| `sources` | 显式装载的 `.harness/` 来源列表。 |
| `prompt` | 由 task 和 sources 渲染出的 backend-neutral prompt。 |
| `created_at` | UTC 创建时间，使用 RFC3339 JSON 时间格式。 |

`sources[]` 字段：

| 字段 | 含义 |
|---|---|
| `kind` | 来源类型：`wiki`、`schema`、`skill`、`manifest`。 |
| `path` | repo-relative 来源路径。 |
| `summary` | 人类可读摘要，通常来自 Markdown 标题或首行。 |
| `content` | 被显式装载进 pack 的文件内容。 |

MVP 持久化位置：`.harness/state/context-packs/<task-id>.json`。ContextPack 是可重建输入包，不是真实 backend 执行记录；真实执行结果仍应进入 `AttemptRecord`。

Skill loading 边界：

- `.harness/skills/stable` 中的 skill 不会自动生效。
- 只有当 context builder 明确选择某个 stable skill，并把它写入 `sources` 且 `kind=skill` 时，该 skill 才能影响后续 backend prompt。
- `ContextPack` 不执行 Codex、Claude 或 `codeagent-wrapper`，只生成可审计输入。

## JudgmentRecord

judge 输出和 meta-judge 输入。

| 字段 | 含义 |
|---|---|
| `judgment_id` | judgment 记录自身标识。 |
| `task_id` | judgment 所属任务。 |
| `attempt_id` | 被评估 attempt。 |
| `object_id` | 被评估对象。 |
| `rubric_id` | 使用的评分标准版本。 |
| `score` | 分数或等级。 |
| `rationale` | 简明依据。 |
| `confidence` | judge 自评置信度。 |
| `judge_role` | 使用的 judge 角色或后端。 |
| `created_at` | UTC 创建时间，使用 RFC3339 JSON 时间格式。 |

MVP 持久化位置：`.harness/raw/runs/<task-id>/judgments/<judgment-id>.json`。当前切片把 `object_id` 约束为 `attempt_id`，这样 validate 可以稳定检查 task/attempt/judgment 三者引用关系。

## ReflectionNote

可迁移失败经验。

| 字段 | 含义 |
|---|---|
| `reflection_id` | reflection 记录自身标识。 |
| `task_id` | 来源任务。 |
| `failure_mode` | 失败类型。 |
| `evidence` | 支撑证据。 |
| `lesson` | 可复用经验。 |
| `recommended_fix` | 建议修复动作。 |
| `scope` | 适用范围和边界。 |
| `lesson_path` | 配套 Markdown lesson 页路径。 |
| `created_at` | UTC 创建时间，使用 RFC3339 JSON 时间格式。 |

MVP 采用双写：

- 结构化记录追加到 `.harness/state/manifests/reflections.jsonl`
- 可读 lesson 页写入 `.harness/wiki/lessons/<reflection-id>.md`

## MemoryDelta

记忆变更和溯源记录。

| 字段 | 含义 |
|---|---|
| `affected_pages` | 受影响 wiki/schema 页面。 |
| `source_refs` | 来源引用。 |
| `old_hash` | 变更前 hash。 |
| `new_hash` | 变更后 hash。 |
| `stale_after` | 需要复查的时间或条件。 |

## EvidenceRef

策略评审输入引用。

| 字段 | 含义 |
|---|---|
| `kind` | 证据类型：`attempt`、`judgment`、`reflection`、`lesson`、`doc`。 |
| `path` | repo-relative 文件路径。必须留在当前仓库内。 |

## PolicyCandidate

策略候选与晋升门禁。

| 字段 | 含义 |
|---|---|
| `candidate_id` | 候选标识。 |
| `changed_artifact` | 变更对象，使用 `<kind>:<repo-relative-path>` 形式，例如 `skill:.harness/skills/candidate/retry-loop.md`。 |
| `expected_gain` | 预期收益。 |
| `sandbox_result` | 沙盒评测结果。 |
| `gate_status` | candidate、rejected、promoted、rolled_back 等状态。 |
| `evidence_refs` | 支撑该 candidate 的结构化证据引用列表。 |
| `detail_path` | 对应 Markdown 详情页路径。 |
| `created_at` | UTC 创建时间，使用 RFC3339 JSON 时间格式。 |

MVP 采用双写：

- 结构化记录追加到 `.harness/state/manifests/policies.jsonl`
- 可读详情页写入 `.harness/archive/policies/<candidate-id>.md`

当前切片要求：

- 每个 `PolicyCandidate` 至少包含一个 `evidence_ref`
- `changed_artifact` 继续使用 `<kind>:<repo-relative-path>`
- `evidence_refs[].path` 必须是 repo-relative 且不能逃逸出仓库根目录

## PolicyReviewSnapshot

策略候选评审输入快照。

| 字段 | 含义 |
|---|---|
| `snapshot_id` | 快照标识。 |
| `candidate_id` | 被评审的策略候选。 |
| `changed_artifact` | 快照时复制的 candidate 变更对象。 |
| `expected_gain` | 快照时复制的预期收益。 |
| `sandbox_result` | 快照时复制的沙盒结果摘要。 |
| `gate_status` | 快照时复制的候选状态。 |
| `evidence_refs` | 快照时复制的证据引用列表。 |
| `reviewer` | 评审者、角色或来源。 |
| `notes` | 评审输入备注，不代表 promote/reject 决策。 |
| `snapshot_path` | 对应 Markdown 快照页路径。 |
| `created_at` | UTC 创建时间，使用 RFC3339 JSON 时间格式。 |

MVP 采用双写：

- 结构化记录追加到 `.harness/state/manifests/policy_reviews.jsonl`
- 可读快照页写入 `.harness/archive/policies/reviews/<snapshot-id>.md`

当前切片只冻结评审输入，不执行 promote/reject gate。

## PolicyGateDecision

策略候选 gate 决策记录。

| 字段 | 含义 |
|---|---|
| `decision_id` | 决策记录标识。 |
| `snapshot_id` | 被决策的 `PolicyReviewSnapshot`。 |
| `candidate_id` | 快照对应的候选策略。 |
| `decision` | 决策结果：`promote`、`reject`、`no_op`。 |
| `rationale` | 决策依据。 |
| `decider` | 决策者、角色或来源。 |
| `decision_path` | 对应 Markdown 决策页路径。 |
| `created_at` | UTC 创建时间，使用 RFC3339 JSON 时间格式。 |

MVP 采用双写：

- 结构化记录追加到 `.harness/state/manifests/policy_decisions.jsonl`
- 可读决策页写入 `.harness/archive/policies/decisions/<decision-id>.md`

当前切片只记录 gate 结论，不修改 candidate 状态，不执行 artifact promotion、rollback 或 stable 目录写入。
