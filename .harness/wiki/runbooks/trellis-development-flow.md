# Runbook: Development-Only Trellis Flow

Trellis 只是本仓库开发 Agent Harness 时使用的开发流程工具。它负责本次构建过程中的 task、PRD、research、implement/check context 和质量检查，不参与未来 Harness runtime 的实际工作流。

Harness runtime 不能依赖 `.trellis/tasks/`、`.trellis/workspace/`、Trellis hooks 或 Trellis sub-agent 机制；runtime 契约应定义在 `.harness/` 下。

## 常用命令

查看当前任务：

```bash
python3 ./.trellis/scripts/task.py current --source
```

列出可用 spec 层：

```bash
python3 ./.trellis/scripts/get_context.py --mode packages
```

查看工作流步骤细节：

```bash
python3 ./.trellis/scripts/get_context.py --mode phase --step 1.1
```

验证任务上下文：

```bash
python3 ./.trellis/scripts/task.py validate .trellis/tasks/<MM-DD-task-name>
```

## 阶段

| 阶段 | 目的 | 主要产物 |
|---|---|---|
| Plan | 定义目标、边界和验收标准。 | `prd.md`、`research/`、`implement.jsonl`、`check.jsonl` |
| Execute | 按 PRD 和上下文实现。 | 代码或文档变更、检查记录 |
| Finish | 验证、判断是否更新 spec、提交、归档。 | spec 判断、git commit、任务归档 |

## 原则

- 重要上下文落文件，不只留在对话里。
- 运行时能力未实现前，不写安装、运行、部署说明。
- 修改 `.trellis/`、平台 hooks、agents 或 skills 时，应另开 Trellis meta 任务。
- 不把 Trellis task / workflow 设计成 Harness runtime 协议。
