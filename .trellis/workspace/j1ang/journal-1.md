# Journal - j1ang (Part 1)

> AI development session journal
> Started: 2026-05-06

---



## Session 1: Scaffold local Agent Harness workspace

**Date**: 2026-05-07
**Task**: Scaffold local Agent Harness workspace
**Branch**: `main`

### Summary

Reframed README completion into a deep-research-driven Agent Harness PRD, created the local .harness workspace scaffold, deleted README as an authority source, added Trellis bootstrap files, and ignored local runtime/cache state.

### Main Changes

(Add details)

### Git Commits

| Hash | Message |
|------|---------|
| `6df6ca4` | (see git log) |
| `4de7f0e` | (see git log) |

### Testing

- [OK] (Add test results)

### Status

[OK] **Completed**

### Next Steps

- None - task complete


## Session 2: Build first Go Harness runtime slice

**Date**: 2026-05-07
**Task**: Build first Go Harness runtime slice
**Branch**: `main`

### Summary

Implemented the first repo-local Go Harness runtime CLI, including task and attempt records, workspace validation, runtime tests, local CLI runbook, project instructions, and backend spec updates for the .harness file protocol.

### Main Changes

(Add details)

### Git Commits

| Hash | Message |
|------|---------|
| `f6ffa78` | (see git log) |
| `0562e78` | (see git log) |
| `eb4b736` | (see git log) |
| `db706b8` | (see git log) |

### Testing

- [OK] (Add test results)

### Status

[OK] **Completed**

### Next Steps

- None - task complete


## Session 3: 05-07-harness-judgment-reflection

**Date**: 2026-05-07
**Task**: 05-07-harness-judgment-reflection
**Branch**: `main`

### Summary

Added the judgment/reflection runtime slice, validation coverage, and task/spec documentation.

### Main Changes

- 实现 `harness judge append`，支持将 JudgmentRecord 写入 `.harness/raw/runs/<task-id>/judgments/`。
- 实现 `harness reflection append`，同时双写结构化 reflection manifest 与 `.harness/wiki/lessons/<reflection-id>.md` lesson 页面。
- 扩展 `validate`，覆盖 judgment 文件、reflection manifest 与 lesson 页面的一致性校验。
- 补充 CLI 集成测试、runtime 单测，以及核心协议和本地运行文档。


### Git Commits

| Hash | Message |
|------|---------|
| `cd1e624` | (see git log) |
| `c081661` | (see git log) |
| `843c26c` | (see git log) |

### Testing

- [OK] (Add test results)

### Status

[OK] **Completed**

### Next Steps

- None - task complete


## Session 4: 05-07-05-07-harness-policy-candidate

**Date**: 2026-05-07
**Task**: 05-07-05-07-harness-policy-candidate
**Branch**: `main`

### Summary

Added the local PolicyCandidate runtime slice with append, dual-write, validation, tests, and docs.

### Main Changes

- 实现 `harness policy append`，支持将 PolicyCandidate 以 JSONL 追加到 `.harness/state/manifests/policies.jsonl`。
- 为每个 candidate 双写 Markdown 详情页到 `.harness/archive/policies/<candidate-id>.md`，便于 Git 审阅和人工维护。
- 扩展 `validate`，校验 policy manifest、`changed_artifact` 格式、`gate_status` 合法性以及详情页存在性。
- 补充 CLI smoke test、runtime 单测，并更新核心契约、runbook 与 backend spec。


### Git Commits

| Hash | Message |
|------|---------|
| `713b00a` | (see git log) |
| `03b6613` | (see git log) |
| `c0ac4a8` | (see git log) |

### Testing

- [OK] (Add test results)

### Status

[OK] **Completed**

### Next Steps

- None - task complete


## Session 5: 05-07-05-07-harness-policy-evidence-links

**Date**: 2026-05-07
**Task**: 05-07-05-07-harness-policy-evidence-links
**Branch**: `main`

### Summary

Added structured evidence refs for PolicyCandidate, with CLI support, validation, tests, and contract/spec updates.

### Main Changes

- 为 `PolicyCandidate` 增加 `evidence_refs` 结构化协议，引入 `EvidenceRef{kind,path}` 作为慢回路评审输入边界。
- 扩展 `harness policy append`，支持重复 `--evidence-ref` 参数，并要求每个 candidate 至少带一个证据引用。
- 扩展 `validate`，校验证据 kind/path、repo 边界、目标文件存在性，以及不同 evidence kind 的路径区域约束。
- 更新 CLI smoke test、runtime 单测、核心契约和 backend quality spec，使后续 policy gate 可以直接消费 provenance。


### Git Commits

| Hash | Message |
|------|---------|
| `16ac635` | (see git log) |
| `be353e0` | (see git log) |
| `81dbecd` | (see git log) |
| `d6261d8` | (see git log) |

### Testing

- [OK] (Add test results)

### Status

[OK] **Completed**

### Next Steps

- None - task complete
