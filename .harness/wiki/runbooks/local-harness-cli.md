# Runbook: Local Harness CLI

本页说明第一版 Go `harness` 二进制如何执行 `.harness/` 的最小本地流程。它不替代 `.harness` 规则本身，只负责按规则创建、追加和校验运行时记录。

## Build

```bash
go build -o bin/harness ./cmd/harness
```

开发时也可以直接运行：

```bash
go run ./cmd/harness --help
```

## Initialize Workspace

```bash
go run ./cmd/harness init
```

该命令会确保 `.harness/raw`、`.harness/wiki`、`.harness/schema`、`.harness/state` 等运行时目录存在，并创建空的 `.harness/state/manifests/tasks.jsonl`。

## Create TaskSpec

```bash
go run ./cmd/harness task create \
  --goal "验证本地 Harness runtime 记录流程" \
  --workdir "$(pwd)" \
  --backend-role actor
```

输出是新建的 `task_id`。记录会追加到：

```text
.harness/state/manifests/tasks.jsonl
```

## Build ContextPack

```bash
go run ./cmd/harness context build \
  --task "<task-id>"
```

输出是生成的 context pack 路径：

```text
.harness/state/context-packs/<task-id>.json
```

该命令从 `TaskSpec` 出发，选择相关 `.harness/wiki`、`.harness/schema`、`.harness/skills/stable` 和 `.harness/state/manifests` 来源，写出给 Codex、Claude 或 `codeagent-wrapper` 消费的 prompt/context 输入包。

重要边界：

- 该命令不调用 Codex、Claude 或 `codeagent-wrapper`。
- `.harness/skills/stable` 中的 skill 不会自动生效；只有被 context builder 写进 `sources` 且 `kind=skill` 的文件才被视为本次显式装载。
- ContextPack 是可重建输入包；真实执行结果仍应通过 `attempt append` 记录。

## Append AttemptRecord

```bash
go run ./cmd/harness attempt append \
  --task "<task-id>" \
  --summary "创建 TaskSpec 并完成 validate" \
  --status succeeded
```

记录会写入：

```text
.harness/raw/runs/<task-id>/<attempt-id>.json
```

Attempt 文件视为不可变记录；同一个 task 可以追加多次 attempt。

## Append JudgmentRecord

```bash
go run ./cmd/harness judge append \
  --task "<task-id>" \
  --attempt "<attempt-id>" \
  --rubric "rubric-v1" \
  --score "pass" \
  --rationale "tests and review passed" \
  --confidence "high" \
  --judge-role "judge"
```

记录会写入：

```text
.harness/raw/runs/<task-id>/judgments/<judgment-id>.json
```

当前 MVP 只支持对 attempt 产物打分，因此 `object_id` 会固定对齐 `attempt_id`，便于 `harness validate` 做稳定引用校验。

## Append ReflectionNote

```bash
go run ./cmd/harness reflection append \
  --task "<task-id>" \
  --failure-mode "missing-validation" \
  --evidence "judge found a dangling reference" \
  --lesson "keep reference checks near append paths" \
  --recommended-fix "validate linked records before writing derived artifacts" \
  --scope "runtime validation changes"
```

该命令会双写两个工件：

```text
.harness/state/manifests/reflections.jsonl
.harness/wiki/lessons/<reflection-id>.md
```

JSON 记录给后续自动化消费，Markdown lesson 页给人类直接阅读、引用和维护。

## Append PolicyCandidate

```bash
go run ./cmd/harness policy append \
  --artifact "skill" \
  --path ".harness/skills/candidate/retry-loop.md" \
  --expected-gain "减少重复 retry 提示和人工判断" \
  --sandbox-result "本地评审表明 slow-loop 候选已可审计" \
  --evidence-ref "attempt:.harness/raw/runs/<task-id>/<attempt-id>.json" \
  --evidence-ref "judgment:.harness/raw/runs/<task-id>/judgments/<judgment-id>.json" \
  --evidence-ref "lesson:.harness/wiki/lessons/<reflection-id>.md" \
  --status candidate
```

该命令会双写两个工件：

```text
.harness/state/manifests/policies.jsonl
.harness/archive/policies/<candidate-id>.md
```

其中 `changed_artifact` 使用 `<kind>:<repo-relative-path>` 形式保存，当前允许的 kind 为：

- `prompt`
- `skill`
- `workflow`
- `routing`
- `schema`

这个 slice 只负责记录候选策略，不负责 promotion、rollback、leaderboard 或真实 sandbox gate 自动化。
同时要求每个 candidate 至少带一个 `--evidence-ref`，让后续 gate 能直接消费 provenance，而不是再回头补链路。

## Append PolicyReviewSnapshot

```bash
go run ./cmd/harness policy review \
  --candidate "<candidate-id>" \
  --reviewer "manual-review" \
  --notes "冻结 candidate 当前评审输入，后续 gate 基于该快照消费"
```

该命令会读取已有 `PolicyCandidate`，复制 candidate 的关键评审字段和 `evidence_refs`，并双写两个工件：

```text
.harness/state/manifests/policy_reviews.jsonl
.harness/archive/policies/reviews/<snapshot-id>.md
```

快照只表示“评审输入已冻结”，不表示 candidate 已被 promoted 或 rejected。

## Append PolicyGateDecision

```bash
go run ./cmd/harness policy decide \
  --snapshot "<snapshot-id>" \
  --decision "no_op" \
  --rationale "当前证据不足以自动 promotion，保持候选不变" \
  --decider "manual-gate"
```

`--decision` 当前允许：

- `promote`
- `reject`
- `no_op`

该命令会读取已有 `PolicyReviewSnapshot`，记录针对该快照的 gate 结论，并双写两个工件：

```text
.harness/state/manifests/policy_decisions.jsonl
.harness/archive/policies/decisions/<decision-id>.md
```

这个 slice 只记录决策，不修改 `PolicyCandidate.gate_status`，不复制 candidate 到 stable，也不执行 rollback。

## Validate

```bash
go run ./cmd/harness validate
```

校验范围：

- 必需 `.harness/` 目录是否存在。
- `TaskSpec` manifest 是否可解析且字段完整。
- `AttemptRecord` JSON 是否可解析且字段完整。
- attempt 是否引用已有 task。
- `JudgmentRecord` JSON 是否完整，且是否引用已有 task/attempt。
- `ReflectionNote` manifest 是否完整，且是否存在配套 Markdown lesson 页。
- `PolicyCandidate` manifest 是否完整，`gate_status` / `changed_artifact` 是否合法，且是否存在配套 Markdown detail 页。
- `PolicyCandidate.evidence_refs` 是否存在，kind/path 是否合法，目标文件是否真实存在且落在预期区域。
- `PolicyReviewSnapshot` manifest 是否完整，是否引用已有 candidate，快照字段是否仍匹配 candidate，且是否存在配套 Markdown snapshot 页。
- `PolicyGateDecision` manifest 是否完整，decision 是否合法，是否引用已有 review snapshot，candidate 是否匹配 snapshot，且是否存在配套 Markdown decision 页。
- `ContextPack` JSON 是否完整，是否引用已有 task，且 `sources` 中每个 repo-relative 来源文件是否真实存在并留在对应 `.harness/` 边界内。

## Boundary

- CLI 只管理 `.harness/` runtime workspace。
- CLI 不依赖 `.trellis/scripts`，不读写 `.trellis/tasks` 或 `.trellis/workspace`。
- CLI 当前只负责记录 judgment/reflection 工件，不负责真正执行 judge 或 Reflexion 推理。
- CLI 当前只负责记录 policy candidate/review/decision 工件，不负责真正执行 promotion gate、rollback 或 leaderboard 计算。
- CLI 当前只负责生成 ContextPack，不负责真实调用 Codex、Claude 或 `codeagent-wrapper`。
- 自动 judge 执行、SQLite FTS/BM25、vector index 都是后续阶段，不属于第一版 CLI。
