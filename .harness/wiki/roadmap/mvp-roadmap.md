# MVP Roadmap

路线原则：先 artifact 演化，后 weight 演化。当前任务只落地 scaffold 和契约，不实现 runtime。

| 阶段 | 目标 | 交付物 | 成功信号 |
|---|---|---|---|
| MVP | 外部认知闭环骨架 | README 抽取与删除、`.harness/` scaffold、raw/wiki/schema 协议、核心记录契约、adapter 边界 | 能把任务、失败、lesson 和判断写成可复用工件 |
| Iteration 1 | 本地记忆和 judge 校准 | SQLite FTS/BM25 索引、rubric versioning、judge/meta-judge records、calibration set | `Judge Agreement` 和检索质量可度量提升 |
| Iteration 2 | 策略候选和门禁 | `PolicyCandidate` archive、candidate/stable skill 分区、worktree regression gate、leaderboard | 新策略能在 sandbox 中与 baseline 比较 |
| Iteration 3 | 模型层优化 | preference dataset、offline DPO/LoRA、model replay、canary rollout | 线下收益稳定转化为线上收益 |

## MVP 不包含

- 真实模型训练、DPO、LoRA、judge 蒸馏。
- 自动 ADAS 策略搜索执行。
- 向量数据库、图数据库、Cloudflare D1 / KV。
- 完整 Web dashboard。
- 自动发布 generated skills 到用户全局目录。
- PVE / LXC 沙盒自动化。

