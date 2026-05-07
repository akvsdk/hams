# Meta-Judge Protocol

Meta-Judge 负责评估 judge 与 rubric 的可靠性。

约束：

- 默认只读。
- 对比多个 JudgmentRecord、trusted judge 或人工校准集。
- 产出校准建议，不直接改 stable rubric。
- 发现 reward hacking 风险时应标记为阻断项。

