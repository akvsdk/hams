# Deep Research Driven Agent Harness 重构 PRD

## Goal

基于根目录的 `deep-research-report.md`，重新定义当前任务范围：不再只是把 `README.md` 补成项目首页，而是把仓库重构为一个可逐步落地的 **外部元认知 Agent Harness** 项目。新的 PRD 需要把深度研究报告中的架构判断、模块边界、数据对象、记忆系统、评估闭环、演进路线和风险控制转化为可执行的本仓库开发任务要求。

核心方向是：**先构建可审计、可回滚、可评估的外部认知闭环，再谈模型权重层面的自我训练**。Harness 应作为 `codeagent-wrapper` 外侧的监督与演化层，而不是把元认知逻辑写死进执行器内部。

## Context

### Current State

* 当前仓库已由 Trellis 初始化，包含 `.trellis/`、`.agents/`、`.claude/`、`.codex/`、`.cursor/` 等 workflow、skills、agents 和 hooks 脚手架。
* 当前 `README.md` 已被补成“项目首页 + 建设手册”方向，但这只是浅层文档完善，不足以承载 `deep-research-report.md` 里的实现架构；用户确认它后续应作为历史草稿被抽取并删除，避免继续干扰主线设计。
* 仓库目前仍没有真实 Harness 运行时源码、数据库 schema、CLI、CI 或测试框架。
* `deep-research-report.md` 是新的上游设计依据，内容覆盖外部 Harness 架构、`raw/wiki/schema` 记忆模型、Reflexion / Meta-Rewarding / ADAS 三类演化回路、与 `codeagent-wrapper` 的集成方式、评估指标和风险控制。
* 用户认为这可能需要巨大重构，因此当前 PRD 必须从“README 文档补全”回滚到“架构与落地计划重定义”。
* 用户确认 Harness workspace 必须与 Trellis workspace 隔离，并且先保留在本地。
* 本地检查未发现 `codeagent-wrapper` / `codeagent` 可执行文件或仓库依赖；MVP 先定义 adapter 契约，不要求实际调用 wrapper。
* 用户要求继续推进，因此 MVP 采用真实 `.harness/` scaffold，而不是仅生成 docs 计划。
* 用户确认 Trellis 只作为本次开发 Agent Harness 的开发流程工具，不参与未来 Harness runtime 的实际工作流。

### Source References

* [`deep-research-report.md`](../../../deep-research-report.md) — 新的主设计报告。
* [`research/readme-structure.md`](research/readme-structure.md) — 旧 README 结构调研，保留为文档入口参考，但不再主导任务范围。
* `README.md` — 历史项目首页草案；已作为待抽取材料处理，落地时应删除根目录 README，避免成为权威入口。
* [`.trellis/workflow.md`](../../../.trellis/workflow.md) — 仅用于本仓库开发过程的 Trellis 任务、研究、实现、检查和收尾流程；不属于 Harness runtime。

## Problem Definition

### Core Problem

当前项目已经不只是缺一份成熟 README，而是缺一个能把“元认知自演化 Agent Harness”落成工程系统的架构骨架。旧 PRD 过度聚焦 README 信息架构，没有承接深度报告里的关键实现判断：

* 记忆应是 `raw/wiki/schema` 工件系统，而不是聊天历史或单一数据库。
* Harness 应作为外部监督与演化层，调用 `codeagent-wrapper` 作为黑盒执行底座。
* 自演化应分成请求级 Reflexion、日级/周级 Meta-Rewarding、周级/更慢 ADAS 策略搜索，而不是一个混杂循环。
* 评估器、meta-judge、策略生成器和记忆系统必须作为独立模块设计。
* 所有候选 prompt / skill / workflow / routing 变化必须通过候选区、沙盒评测和晋升门禁。

### Success Criteria

本 PRD 完成后，后续实现者应能明确回答：

* MVP 第一阶段要构建哪些目录、数据对象、接口和最小闭环。
* 哪些内容必须留在路线图中，不能塞进 MVP。
* `README.md` 中哪些信息要被抽取到新权威文档或 `.harness/wiki/`，以及何时删除它。
* 如何保持开发用 Trellis scaffold 与未来 Harness runtime 完全解耦。
* 如何防止记忆污染、奖励黑客、技能爆炸、不可信代码执行和成本失控。

## Requirements

### R1. Extract and Retire README

* 根目录 `README.md` 不再作为后续架构入口或项目首页维护。
* 后续实现必须先从 README 抽取有用信息，再删除 `README.md`，避免它与 `deep-research-report.md` 和新 PRD 形成竞争性权威来源。
* 可抽取的信息包括：
  * 当前仓库事实：Trellis scaffold 是开发工具，platform agents/skills/hooks 服务本次开发，尚无 Harness 运行时源码。
  * Trellis 开发流程摘要：task、prd、research、implement/check JSONL、finish flow；这些只用于开发 Harness，不进入 Harness runtime。
  * 有价值的表达：元认知闭环、安全与治理原则、本地优先和远程协作后置。
  * 明确非目标：没有可安装 CLI、Go module、SQLite schema、Cloudflare 集成、CI、PVE 自动化。
* 抽取目标应是新权威位置，而不是另一个临时 README：
  * `.harness/wiki/concepts/agent-harness.md` 或等价概念页。
  * `.harness/wiki/decisions/local-first-memory.md` 或等价 ADR。
  * `.harness/wiki/runbooks/trellis-development-flow.md` 或等价开发流程页。
  * 如先做文档骨架，可落到 `docs/architecture.md` / `docs/mvp-plan.md`，再由 `.harness/wiki/index.md` 引用。
* 删除 README 后，仓库入口以 `deep-research-report.md`、本任务 PRD、以及未来 `.harness/wiki/index.md` 为准。

### R2. Establish Architecture Position

* 明确采用 **方案 A：外部 Harness + 黑盒底座调用**。
* `codeagent-wrapper` 应被定位为执行器底座，负责多后端、动态 agents、skills 注入、会话恢复、并行执行和 worktree 隔离。
* Harness 应专注于长期记忆、任务编排、执行记录、评估、反思、meta-judge、策略候选生成、门禁和可视化。
* 不允许把元认知逻辑直接写死在 wrapper 内部。
* MVP 只定义 `codeagent-wrapper` adapter 契约和 record 输入/输出边界；如果本机没有 wrapper，不阻塞 `.harness/` scaffold 和文档落地。

### R3. Define Storage and Workspace Model

* Harness workspace 采用本地 repo-scoped 目录 `.harness/`，不得复用 `.trellis/workspace/`。
* `.harness/` 是未来 Harness 外部认知系统的工作区；`.trellis/` 只负责开发这个项目时的任务 PRD、spec、session journal 和 sub-agent context，不属于 Harness runtime。
* MVP 需采用文件优先的 `raw/wiki/schema` 结构：
  * `.harness/raw/` 保存不可变来源、失败事件和执行轨迹。
  * `.harness/wiki/` 保存被维护的结构化知识，包括 concepts、entities、incidents、lessons、decisions、rubrics、metrics。
  * `.harness/schema/` 保存 actor、judge、meta-judge、architect 等角色协议。
* 初始检索采用 Markdown + Git + `index.md` + grep。
* SQLite 只作为迭代一的 FTS/BM25 索引层，不作为 MVP 的唯一记忆源。
* 向量/图索引、Cloudflare D1/KV 和远程同步均为后续选项，不进入 MVP。

### R4. Define Core Modules

MVP 架构至少要能放下以下模块边界，即使部分模块先以文档或 stub 形式存在：

* Memory System: 管理 raw/wiki/schema、source refs、staleness 和 page lint。
* Scheduler / Queue: 接收任务、事件和失败输入，生成 `TaskSpec`。
* Context Builder / Actor: 根据 schema、wiki index 和相关记忆构造执行上下文。
* Executor Adapter: 通过 `codeagent-wrapper` 执行任务，并收集 summary。
* Evaluator: 读取测试、规则、diff、judge 判断和环境反馈，产出 `JudgmentRecord`。
* Reflector: 将失败反馈压缩成结构化 `ReflectionNote`。
* Meta-Judge: 评估 judge / rubric 的可靠性，产生校准建议。
* Strategy Search: 生成 `PolicyCandidate`，但 MVP 只定义 archive 和门禁，不自动晋升。
* Observability: 汇总 attempt、judgment、reflection、cost、latency、rollout 状态。

### R5. Define Core Data Objects

PRD 后续实现必须围绕这些稳定对象建模：

| Object | Required Fields | Purpose |
|---|---|---|
| `TaskSpec` | `task_id`, `goal`, `constraints`, `workdir`, `backend_role` | 任务输入契约 |
| `AttemptRecord` | `attempt_id`, `task_id`, `inputs`, `outputs`, `files_changed`, `tests`, `cost`, `latency` | 执行轨迹和评估输入 |
| `JudgmentRecord` | `object_id`, `rubric_id`, `score`, `rationale`, `confidence`, `judge_role` | judge 输出和 meta-judge 输入 |
| `ReflectionNote` | `task_id`, `failure_mode`, `evidence`, `lesson`, `recommended_fix`, `scope` | 可迁移失败经验 |
| `MemoryDelta` | `affected_pages`, `source_refs`, `old_hash`, `new_hash`, `stale_after` | 记忆变更和溯源 |
| `PolicyCandidate` | `candidate_id`, `changed_artifact`, `expected_gain`, `sandbox_result`, `gate_status` | 策略候选与晋升门禁 |

### R6. Implement Evolution Loops as Separate Time Scales

* Request-level loop: Reflexion，用于单任务失败后的结构化反思和有限重试。
* Daily / weekly loop: Meta-Rewarding，用于 judge / rubric 校准，不要求 MVP 做 DPO 或模型训练。
* Weekly / slower loop: ADAS / Meta Agent Search，用于 prompt、skill、workflow、routing 的候选生成、评估、归档和 leaderboard。
* MVP 只实现请求级闭环和基本 evaluator / logs；慢回路先定义数据结构、触发条件和门禁。

### R7. Evaluation and Metrics

系统必须从第一阶段就记录可评估数据，避免“看起来变聪明”的主观判断。PRD 后续实现应至少覆盖：

* `Task Success Rate`
* `Reflection Lift`
* `Reflection Precision`
* `Judge Agreement`
* `Memory Freshness`
* `Provenance Coverage`
* `Evolution Yield`
* `Rollback Rate`
* `Sandbox Incident Rate`
* `Cost per Solved Task`
* `p95 Latency`

MVP 不需要完整 dashboard，但需要定义这些指标的数据来源和最小记录格式。

### R8. Safety and Governance

* raw 层必须只追加，不允许执行器直接覆写来源事实。
* candidate skills / prompts / workflows 必须与 stable 区分。
* ADAS 式候选只允许在 worktree / sandbox 中评估，不能直接获得主分支写权限。
* judge / meta-judge 默认只读，actor 的写权限必须受路径限制。
* 高风险操作必须有人工审批：网络配置、系统依赖、大规模删除、发布、密钥访问、策略晋升。
* 每个慢回路都必须有成本、次数和超时熔断。

### R9. Development Process Boundary

* Trellis 只作为本仓库开发 Agent Harness 的开发流程工具。
* Harness runtime 的实际工作流不得依赖 `.trellis/tasks/`、`.trellis/workspace/`、Trellis sub-agents 或 Trellis hooks。
* `.harness/` 与 `.trellis/workspace/` 的职责必须隔离：前者保存 Harness 认知工件和未来运行记录，后者只保存开发者会话日志与任务工作记忆。
* 开发阶段可以用 `.trellis/tasks/` 管理 PRD/research/context，但未来 Harness runtime 的 `raw/runs`、`wiki/incidents`、`schema/*.md` 必须有自己的协议，不能复用 Trellis 任务结构作为运行时契约。
* 后续如果为了开发便利修改 `.trellis/`、platform agents、skills 或 hooks，必须另开 Trellis meta 任务；这些修改不能被描述为 Harness runtime 功能。

## Acceptance Criteria

* [x] PRD 明确废弃“只补 README”的旧范围，并将 `deep-research-report.md` 设为新主依据。
* [x] PRD 明确选择外部 Harness + `codeagent-wrapper` 黑盒底座调用。
* [x] PRD 包含 `raw/wiki/schema` 存储模型和 MVP/迭代一/迭代二存储演进。
* [x] PRD 明确 Harness workspace 使用本地 `.harness/`，并与 `.trellis/workspace/` 隔离。
* [x] PRD 明确 Trellis 只用于开发本项目，不参与未来 Harness runtime 工作流。
* [x] PRD 包含核心模块、核心数据对象和三条演化回路。
* [x] PRD 明确 MVP 只做 artifact 演化闭环，不做模型训练、DPO/LoRA、向量/图索引、自动策略全量上线。
* [x] PRD 定义 README 的抽取和删除目标，而不是继续维护 README 作为入口。
* [x] PRD 记录 SQLite 的位置：MVP 文件优先，迭代一 SQLite FTS/BM25；Cloudflare 为远程协作后续选项。
* [x] PRD 提供安全与治理约束，尤其覆盖 ADAS 候选策略执行风险。
* [x] 后续 implement/check 上下文能读到 `deep-research-report.md`。
* [x] PRD 明确 `codeagent-wrapper` 在 MVP 阶段是 adapter contract，不是必需本机依赖。
* [x] PRD 明确下一步生成真实 `.harness/` scaffold。

## Definition of Done

* [x] `prd.md` 已按深度研究报告重写。
* [x] `implement.jsonl` / `check.jsonl` 已包含 `deep-research-report.md`，让后续实现/检查能读取主设计依据。
* [x] 不在本步骤实现运行时代码、不改数据库、不重写 `.trellis/` 机制。
* [x] 用户确认后，首批落地变更应完成 README 信息抽取与删除，并生成真实 `.harness/` scaffold。

## MVP Scope

MVP 目标是建成“外部认知闭环最小骨架”，不是完整自演化系统。

MVP include:

* 从 README 抽取仍有价值的信息，并删除 README，避免它成为干扰项。
* 本地 `.harness/` workspace 目录结构设计或最小 scaffold。
* `raw/wiki/schema` 文件协议和 page 类型说明。
* 核心数据对象 schema 文档或轻量定义。
* 事件驱动 ingest 的接口设计。
* Request-level Reflexion 记录格式。
* 基本 evaluator / logs 的记录契约。
* 与 `codeagent-wrapper` 的 adapter 边界说明。
* 真实 `.harness/` scaffold，包括 index、raw/wiki/schema/skills/archive/state 的占位文档和协议说明。

MVP exclude:

* 真实模型训练、DPO、LoRA、judge 蒸馏。
* 自动 ADAS 策略搜索执行。
* 向量数据库、图数据库、Cloudflare D1/KV。
* 完整 Web dashboard。
* 自动发布 generated skills 到用户全局目录。
* PVE/LXC 沙盒自动化。

## Roadmap

| Phase | Target | Deliverables | Success Signal |
|---|---|---|---|
| MVP | 外部认知闭环骨架 | README 信息抽取与删除、architecture docs、本地 `.harness/` scaffold、raw/wiki/schema 协议、Attempt/Judgment/Reflection records、basic evaluator | 能记录任务、反思失败、把 lesson 写成可复用工件 |
| Iteration 1 | 本地记忆和 judge 校准 | SQLite FTS/BM25 index、rubric versioning、judge/meta-judge records、calibration set | `Judge Agreement` 和检索质量可度量提升 |
| Iteration 2 | 策略候选和门禁 | PolicyCandidate archive、skill candidate/stable 分区、worktree regression gate、leaderboard | 新策略能在 sandbox 中与 baseline 比较 |
| Iteration 3 | 模型层优化 | preference dataset、offline DPO/LoRA、model replay、canary rollout | 线下收益能稳定转化为线上收益 |

## Risks

| Risk | Manifestation | Mitigation |
|---|---|---|
| Reward hacking | actor 学会迎合 judge，但任务结果变差 | 规则测试优先、judge/meta-judge 分层、人工校准集 |
| Memory pollution | wiki 页面矛盾、过时、无法检索 | source refs、hash、stale TTL、page lint、差分更新 |
| Skill explosion | 自动生成大量低价值 skills | candidate/stable 分区、晋升门禁、低频降级 |
| Unsafe execution | 模型生成代码或 workflow 后直接执行 | worktree/sandbox、最小权限、无网络默认、超时 |
| Cost/latency blowup | 每个任务都跑全套慢回路 | 按失败、高不确定性、高价值任务触发 |
| Privacy / privilege leak | 原始资料、密钥或敏感代码被错误暴露 | role 权限白名单、路径白名单、redaction、审计日志 |

## Open Questions

* None.

## Recommended Next Step

剩余开放问题已收敛。下一步执行首批落地变更：

1. README extraction and docs IA refactor: 抽取 README 有用信息后删除 README，并将 deep report、MVP roadmap、新 `.harness/wiki/index.md` 组织成权威入口。
2. Harness workspace scaffold: 在本地 `.harness/` 下生成 `raw/wiki/schema/skills/archive/state` 目录和 schema 文档。
3. Record and evaluator contracts: 定义核心数据对象、attempt/judgment/reflection 文件格式和最小校验脚本。

## Technical Notes

* `deep-research-report.md` 共 258 行，包含 Mermaid 架构图、核心数据对象表、存储演进表、wrapper 对接表、评估指标和路线图。
* 当前 README 是上一轮轻量实现结果，后续应被抽取后删除，而不是继续局部润色或重构为入口。
* 当前仓库所有项目文件仍处于 untracked 初始状态；提交前必须严格区分本任务文件和 Trellis 初始化基线。
* Workspace decision: Harness workspace is local `.harness/`; it is intentionally separate from `.trellis/workspace/`.
* Adapter decision: `codeagent-wrapper` is not currently available as a local repo dependency or shell command, so MVP defines its contract first.
* Scaffold decision: generate real `.harness/` scaffold in the repo as the new local Harness workspace.
* Trellis boundary decision: Trellis is only the development workflow for building this Harness, not part of the Harness runtime workflow.
