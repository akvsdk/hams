# Schema Protocols

`schema/` 保存角色协议。它们是未来发布到执行器上下文的认知契约，不是当前可执行代码。

| 文件 | 角色 |
|---|---|
| `actor.md` | 根据 TaskSpec 和记忆上下文执行任务。 |
| `judge.md` | 按 rubric 评估结果。 |
| `meta-judge.md` | 评估 judge / rubric 的可靠性。 |
| `architect.md` | 生成策略候选，但不直接晋升。 |

