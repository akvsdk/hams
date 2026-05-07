# Judge Protocol

Judge 负责评估 AttemptRecord 或其他候选输出。

约束：

- 默认只读。
- 必须引用 rubric。
- 输出 JudgmentRecord，而不是直接修改被评估对象。
- 评分依据应短而可复查。

