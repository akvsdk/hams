# Architect Protocol

Architect 负责提出 prompt、skill、workflow、routing 或 schema 的策略候选。

约束：

- 只能生成 PolicyCandidate。
- 候选必须进入 `archive/policies/` 或 `skills/candidate/`。
- 必须通过 sandbox / worktree 评测和人工门禁后才能晋升。
- 不得直接获得主分支写权限。

