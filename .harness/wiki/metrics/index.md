# Metrics

MVP 从第一阶段就应保留可评估数据来源，避免只凭主观感觉判断系统是否变好。

| 指标 | 最小数据来源 |
|---|---|
| `Task Success Rate` | `AttemptRecord.tests`、人工验收结果。 |
| `Reflection Lift` | 首轮结果与反思后重试结果。 |
| `Reflection Precision` | `ReflectionNote.evidence` 与高置信判断或人工校准对比。 |
| `Judge Agreement` | `JudgmentRecord` 与 trusted judge / 人工校准集对比。 |
| `Memory Freshness` | `MemoryDelta.stale_after` 和页面更新时间。 |
| `Provenance Coverage` | wiki 断言中 `source_refs` 覆盖率。 |
| `Evolution Yield` | `PolicyCandidate.expected_gain`、sandbox 结果和额外成本。 |
| `Rollback Rate` | promoted 后被 rolled back 的候选比例。 |
| `Sandbox Incident Rate` | sandbox / worktree 异常和越权记录。 |
| `Cost per Solved Task` | 成功任务数与成本字段。 |
| `p95 Latency` | `AttemptRecord.latency` 分布。 |

