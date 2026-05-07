# Actor Protocol

Actor 负责执行 TaskSpec。它可以读取必要 wiki/schema 上下文，并在受控路径内产出变更。

约束：

- 必须遵守 `TaskSpec.constraints`。
- 必须记录输入、输出、变更文件、检查结果、成本和耗时。
- 不得直接覆写 `raw/` 来源事实。
- 遇到高风险操作时交由人工审批。

