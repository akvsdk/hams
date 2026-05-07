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

## Validate

```bash
go run ./cmd/harness validate
```

校验范围：

- 必需 `.harness/` 目录是否存在。
- `TaskSpec` manifest 是否可解析且字段完整。
- `AttemptRecord` JSON 是否可解析且字段完整。
- attempt 是否引用已有 task。

## Boundary

- CLI 只管理 `.harness/` runtime workspace。
- CLI 不依赖 `.trellis/scripts`，不读写 `.trellis/tasks` 或 `.trellis/workspace`。
- `codeagent-wrapper`、judge、Reflexion、SQLite FTS/BM25 都是后续阶段，不属于第一版 CLI。
