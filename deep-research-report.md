# 面向元认知自演化的 Agent Harness 设计报告

## 执行摘要

我对你的问题的核心判断是：**“元认知自演化能力”不应先被实现为模型权重的自我训练，而应先被实现为一个可审计、可回滚、可评估的外部闭环**。这个闭环至少要分成三层：一层是 Karpathy 式的 `raw/wiki/schema` 记忆架构，用来把知识沉淀成持续累积的工件；一层是与底层模型解耦的 Harness，用来调度任务、执行工具、记录轨迹和触发评估；再上一层是三种不同时间尺度的“自演化回路”——请求级的 Reflexion 反思回路、日级或周级的 Meta-Rewarding 评判能力校准回路、以及更慢时间尺度的 ADAS 式策略/工作流搜索回路。这样，你的 Agent 不是“会想”的黑箱，而是“会把自己的经验、评判标准、技能和工作流写成文件并持续优化”的系统。citeturn2view1turn13view1turn3view0turn13view0turn2view0turn14view0turn6view1turn6view3

从工程实现上看，我建议你**明确选择方案 A：外部 Harness + 黑盒底座调用**，不要在第一阶段把元认知循环直接长进 `codeagent-wrapper` 内部。因为 `codeagent-wrapper` 已经提供了多后端统一调用、动态 agents、skills 注入、会话恢复、并行执行和 worktree 隔离这些“底座问题”的现成答案；而你的 Harness 真正应该专注的是：如何构建长期记忆、如何让 agent 反思失败、如何让 judge 被校准、如何筛选可上线的新策略。你现有材料里也已经明显偏向这种“解耦式守护进程 + `raw/wiki/skills` 工作区 + 定时 Lint/事件触发 Ingest”的方向。fileciteturn0file0 citeturn10view0turn10view1

因此，最优设计不是做一个“万能单体 agent”，而是做一个**可进化的外部认知系统**：记忆系统负责累积与检索，元认知模块负责“我为什么错”和“我的评判是否可靠”，策略生成器负责提出新 prompt/新技能/新工作流候选，评估器负责决定哪些变化能晋升为正式策略，而 `codeagent-wrapper` 则作为统一执行器连接不同后端。只有当这些 artifact 级别的自演化闭环稳定后，才值得进入离线偏好优化、DPO/LoRA 微调或 judge 模型蒸馏。citeturn15view2turn15view1turn13view0turn10view0

## 设计目标与原则

我建议把“元认知自演化能力”定义成四个连续能力，而不是一个模糊标签。第一，它能**回顾行动过程并抽取可复用经验**；第二，它能**评估自己的评判质量**，而不是只评估自己的回答质量；第三，它能**修改外部工件**，包括记忆页、rubric、agent prompt、skill 说明和工具路由；第四，它能**通过实验和门禁把好变化留下、坏变化回滚**。这四个层次分别对应 Reflexion 的 verbal reinforcement、Meta-Rewarding 的 judge/meta-judge、自演化的 artifact 更新，以及 ADAS 的搜索—评估—归档范式。citeturn13view1turn13view0turn14view0turn14view1

Karpathy 的思路给出的最重要启发，不是“做一个 wiki”，而是**把 chat 的瞬时上下文变成持续累积的知识工件**。在那个框架里，`raw` 是不可变的事实与来源，`wiki` 是被持续维护的结构化知识层，`schema` 是约束 agent 如何 ingest、query、maintain 的操作契约。更关键的是，这个 schema 不是静态提示词，而是与你的 agent 共同演化的“认知协议文件”。你的 Harness 应该把这个协议当成一等公民，而不是把它散落在 prompt 片段里。citeturn6view1turn6view3turn15view2

`codeagent-wrapper` 则决定了底座层的设计原则：**多后端、强解耦、以 CLI 为统一插槽、以文件为配置介质**。这意味着你的 Harness 不应该绑定某一个模型厂商 API，而应该围绕“角色—后端—权限—工作目录—输出摘要”来设计一个稳定的执行抽象。如此一来，你既可以让较便宜的后端承担 ingest，也可以让更强的后端负责 judge、lint 或 architecture review，而不需要重写整个元认知循环。citeturn10view0turn10view1

围绕这些来源，我建议你的 Harness 在工程上坚守五条原则：

| 设计目标 | 工程含义 |
|---|---|
| 记忆可累积 | 聊天不是记忆；记忆必须落盘为 `raw/wiki/schema` 工件 |
| 反思可结构化 | 只保存结构化 lesson，不保存无限膨胀的原始思维文本 |
| 评判可校准 | 必须把 judge 当成独立对象持续评估和修正 |
| 进化可回滚 | 新 skill、新 prompt、新策略只能以候选形式晋升，不能直接覆盖生产策略 |
| 执行可隔离 | 一切会执行代码或改文件的实验都必须在 worktree / sandbox 中完成 |

这些原则并不是额外复杂性，而是让“自演化”从演示级玩具变成工程级系统的边界条件。citeturn13view1turn13view0turn14view2turn10view0

## 系统架构与数据流

从总体架构上，我建议你把系统拆成**三层存储、七个模块、三条演化回路**。三层存储继承 Karpathy 的 `raw/wiki/schema`；七个模块分别是记忆系统、任务编排器、执行器、评估器、元认知模块、策略生成器、日志与可视化；三条演化回路则分别对应请求级、日级和周级。这样，系统在任何时刻都能回答三个问题：当前做了什么、为什么这么做、下次是否要换一种做法。citeturn6view1turn6view3turn10view0turn10view1turn14view1

```mermaid
flowchart LR
    subgraph A[Raw 层]
        A1[raw/refs 来源]
        A2[raw/errors 失败事件]
        A3[raw/runs 轨迹与输出]
    end

    subgraph B[Wiki 层]
        B1[index.md]
        B2[concepts entities incidents lessons]
        B3[skills 候选与正式技能]
        B4[metrics archive leaderboard]
    end

    subgraph C[Schema 层]
        C1[AGENTS.md / CLAUDE.md]
        C2[judge rubrics]
        C3[search policies]
    end

    subgraph D[Harness Core]
        D1[Scheduler & Queue]
        D2[Context Builder / Actor]
        D3[Executor via codeagent-wrapper]
        D4[Evaluator]
        D5[Reflector]
        D6[Meta-Judge]
        D7[Strategy Search]
        D8[Observability]
    end

    A1 --> D1
    A2 --> D1
    C1 --> D2
    B1 --> D2
    B2 --> D2
    B3 --> D3
    D1 --> D2 --> D3 --> A3
    A3 --> D4
    C2 --> D4
    D4 --> D5 --> B2
    D4 --> D6 --> C2
    C3 --> D7
    B4 --> D7
    D7 --> B3
    D7 --> C3
    D8 --- D1
    D8 --- D4
    D8 --- D6
    D8 --- D7
```

在线数据流应该这样工作：新任务或新事件进入 Scheduler；Context Builder 先读 `index.md` 和相关 wiki 页，再选取合适 skills 与 agent schema；Executor 通过 `codeagent-wrapper` 调用具体后端执行；Evaluator 汇总测试、规则、judge 打分和环境反馈；Reflector 把失败模式固化为 lesson/incident；Meta-Judge 在更慢节奏上去检查“这个 judge 的评判是否值得信任”；Strategy Search 再根据历史 archive 生成新的 skill、prompt、路由或 workflow 候选。整个过程中，**只有 raw 是不可写的，其他层都允许在门禁下被迭代更新**。citeturn6view1turn15view2turn13view1turn13view0turn14view0

为了让模块真正可组合，我建议你在 Harness 内部统一六类核心数据对象：

| 数据对象 | 最小字段 | 主要生产者 | 主要消费者 |
|---|---|---|---|
| `TaskSpec` | `task_id, goal, constraints, workdir, backend_role` | Scheduler | Actor, Executor |
| `AttemptRecord` | `attempt_id, task_id, inputs, outputs, files_changed, tests, cost, latency` | Executor | Evaluator, Logs |
| `JudgmentRecord` | `object_id, rubric_id, score, rationale, confidence, judge_role` | Evaluator / Judge | Meta-Judge, Analytics |
| `ReflectionNote` | `task_id, failure_mode, evidence, lesson, recommended_fix, scope` | Reflector | Memory system, Actor |
| `MemoryDelta` | `affected_pages, source_refs, old_hash, new_hash, stale_after` | Memory compiler | Query path, Lint |
| `PolicyCandidate` | `candidate_id, changed_artifact, expected_gain, sandbox_result, gate_status` | Strategy Search | Rollout manager |

这张表本身是我的工程建议，但它直接服务于三篇论文和 Karpathy 方案中的一个共同要求：**把 agent 的学习从隐性上下文迁移到显性可比较的工件与记录上**。citeturn13view1turn13view0turn14view0turn15view2

## 功能模块与接口

记忆系统不应只是一堆 markdown 文件，而应是一个**分层记忆栈**。我建议你至少拆成五种记忆：`raw` 保存不可变来源；`episodic` 保存 incident、attempt、reflection；`semantic` 保存概念、实体、结论页；`procedural` 保存 skills、runbooks、repair playbooks；`evaluative` 保存 judge rubric、评分历史、分歧案例。Reflexion 的启发是：短期轨迹与长期反思应分开保存，长期记忆里保存的是“可迁移 lesson”，不是整段失败过程的原样拷贝；Karpathy 的启发是：这些记忆必须成为持续维护的 artifact，而不是下一次问答时临时再检索的碎片。citeturn13view1turn7view1turn6view1turn15view2

在存储实现上，你不必一开始就上向量数据库。Karpathy 原始思路明确说了，小规模时 `index.md` 甚至已经足够；但随着 wiki 变大，需要更正式的搜索工具。我的建议是分阶段演进，而不是一步到位。citeturn15view1turn15view2

| 存储方案 | 检索能力 | 优点 | 代价/风险 | 建议阶段 |
|---|---|---|---|---|
| Markdown + Git | `index.md` + grep + 链接 | 最透明、最可审计、最贴合 LLM Wiki | 规模上来后检索和依赖分析差 | MVP |
| Markdown + SQLite FTS/BM25 | 关键词、标题、frontmatter、链接图 | 保留文件透明性，同时提高检索效率 | 需要额外同步索引 | 迭代一 |
| Markdown + FTS + 向量/图索引 | 混合检索、相似页建议、依赖回溯 | 更适合中型知识库和复杂 query | 成本、陈旧向量、同步复杂度更高 | 迭代二以后 |

元认知模块与评估器必须分开设计。Reflexion 论文里的 Actor、Evaluator、Self-Reflection 三分法在 Harness 中仍然适用：Actor 负责产生行动；Evaluator 负责从测试、规则、环境反馈中得到可判定信号；Reflector 把稀疏反馈放大成结构化自然语言 lesson。Meta-Rewarding 再往上加一层：**judge 也需要被评估**。因此你的评估器应该至少分成四级：规则测试器、任务 judge、meta-judge、人工抽检校准集。否则系统很容易出现“actor 越来越会迎合 judge，但并没有越来越会完成任务”的奖励黑客问题。citeturn13view1turn13view0turn8view3turn8view4

策略生成器的职责不是直接“写更多代码”，而是**生成可实验的策略差分**。这些差分可以是新的 agent prompt、不同的 backend routing、新增 skill、不同的工具调用顺序、不同的并行拆分方式，甚至是不同的 wiki page 类型。ADAS 真正有价值的地方在于，它鼓励你把“agent 设计空间”显式化：搜索空间是什么、搜索算法是什么、评估函数是什么。你的 Harness 应该把这三件事做成配置和代码，而不是只在脑中想。citeturn14view1turn14view0turn12view0

工具接口、日志与可视化模块要尽量“薄而强”。所谓“薄”，是不要自己重新实现模型适配器、会话协议和并发执行；所谓“强”，是要把 `codeagent-wrapper` 的输出转成稳定的结构化记录。它已经提供了统一 CLI、会话恢复、并行任务依赖管理、worktree 隔离、动态 agents、skills 注入和结构化 summary 输出，这些恰好可以成为你的 AttemptRecord 与 EvaluationRecord 的输入。特别是并行模式默认输出 `Did/Files/Tests/Coverage` 摘要，这会显著降低你自己再写一层解析器的成本。citeturn10view0turn10view1

## 核心算法整合

三篇论文最适合你的地方，不是“各拿来一点概念”，而是它们天然对应三个不同时间尺度的闭环。Reflexion 适合请求级在线学习，Meta-Rewarding 适合 judge 的慢变量校准，ADAS 适合更慢节奏的 workflow / skill / prompt 结构搜索。把它们堆在同一层，只会让系统混乱；把它们放到不同时间尺度，反而会非常清晰。citeturn13view1turn13view0turn14view0turn14view1

| 时间尺度 | 方法候选 | 主要优化对象 | 在 Harness 中的落点 | 上线门槛 |
|---|---|---|---|---|
| 请求级 | Reflexion | 单任务行动策略 | `ReflectionNote`、incident 页、重试提示、短期工作记忆 | 测试/规则通过，且反思后有实际增益 |
| 日级 | Meta-Rewarding | judge 与 rubric 质量 | `JudgmentRecord`、judge preference pairs、rubric vN | 与 trusted judge / 人类校准集的一致性上升 |
| 周级 | ADAS / Meta Agent Search | prompt、skill、workflow、路由结构 | `PolicyCandidate`、strategy archive、leaderboard | sandbox 评测优于基线且无安全事故 |

具体整合时，我建议你采用下面这套工作方式。**请求级 Reflexion 回路**：每个 task 最多允许有限次尝试；每次失败后生成结构化反思，只写失败模式、证据、修复动作和适用边界，不把整段原始思维无限存盘；后续尝试读取这些反思作为长期经验上下文。这样做既符合 Reflexion 的“语义梯度”思想，也能控制成本和噪声。citeturn7view1turn13view1

**日级 Meta-Rewarding 回路**：从 AttemptRecord 中抽样一批代表性案例，先让 judge 按 rubric 打分，再让 meta-judge 比较不同 judgment 版本，形成“judgment preference pairs”；随后不一定马上训模型，也可以先用于更新 rubric、筛掉低质量 judge 提示词、或重新分配 judge 使用的后端。论文里这一层最终用 DPO 做偏好优化，但在你的系统中，第一阶段完全可以只做“rubric 自校准 + judge 提示模板演化 + 后端切换”，等稳定后再进入真正的离线训练。citeturn13view0turn8view3turn8view4

**周级 ADAS 回路**：不要直接搜索“回答内容”，而是搜索**agent 结构**。例如：是否把 coding 任务拆成“候选生成→单元测试→专家 critique→整合决策”的多模块流；是否针对某类错误自动插入一个 schema verifier；是否为某类项目生成专属 skill。Meta Agent Search 的要点是：新 agent 由 meta-agent 以代码或结构化工作流的形式生成、在任务上评测、存档进 archive、再反馈给后续搜索。你的 Harness 不需要照搬论文代码，但应照搬这条“候选—评测—归档—再搜索”的元循环。citeturn14view0turn14view1turn12view0

模型编排上，我建议你分阶段选择：

| 编排方案 | 特点 | 优点 | 风险 | 适用阶段 |
|---|---|---|---|---|
| 单模型同体 | actor/judge/meta-judge 用同一路由 | 最简单，便于闭环启动 | judge 容易与 actor 同偏差 | MVP |
| 双模型异构 | actor 与 judge 分离 | 更抗 reward hacking | 成本上升，路由复杂 | 迭代一 |
| 三角色分层 | actor / judge / architect 或 meta-judge 分层 | 最适合长期演化与A/B | 需要更成熟的日志、门禁与回滚 | 迭代二以后 |

这个建议与 Meta-Rewarding 论文中“同一个模型扮演 actor、judge、meta-judge”的自改进思想并不冲突；它只是把研究设定翻译成工程现实。研究上，同体更纯洁；工程上，异构更稳健。好消息是，你的底座已经支持多后端切换，因此这不是架构重写问题，而只是路由配置问题。citeturn13view0turn10view0turn10view1

## 与 Karpathy 记忆思路及 codeagent-wrapper 的对接

如果把 Karpathy 的思路直接落到你的场景，我建议把目录结构扩成下面这样。这个结构保留了 `raw/wiki/schema` 的核心，同时把“元认知自演化”真正需要的 incident、rubric、archive 和 rollout 都补齐。Karpathy 的 gist 本身明确强调：目录结构和 schema 可以按域定制；你需要做的不是照抄，而是把模式实例化。citeturn6view3turn15view2

```text
workspace/
├─ raw/
│  ├─ refs/            # 原始资料、论文、需求、外部文档
│  ├─ errors/          # 失败日志、异常、工单、事故输入
│  └─ runs/            # 每次执行的原始轨迹与工具输出
├─ wiki/
│  ├─ index.md         # 全局索引
│  ├─ log.md           # 时间线
│  ├─ concepts/        # 概念页
│  ├─ entities/        # 项目/模块/依赖/术语页
│  ├─ incidents/       # 事故与失败案例
│  ├─ lessons/         # 抽象后的可迁移经验
│  ├─ decisions/       # ADR / 设计决策
│  ├─ rubrics/         # 任务 judge 的评分标准
│  └─ metrics/         # 评估报表与 leaderboard 快照
├─ schema/
│  ├─ AGENTS.md        # 全局元协议
│  ├─ actor.md         # actor 角色协议
│  ├─ judge.md         # judge 角色协议
│  ├─ meta_judge.md    # meta-judge 角色协议
│  └─ architect.md     # ADAS 式搜索角色协议
├─ skills/
│  ├─ candidate/       # 新生成但未晋升的 skills
│  └─ stable/          # 已验收的 skills
├─ archive/
│  ├─ policies/        # 策略候选及其评测结果
│  └─ rollouts/        # canary / A/B 记录
└─ state/
   ├─ queue/
   ├─ sessions/
   └─ manifests/
```

在这个结构里，我建议把 Karpathy 的三层与 wrapper 的能力做明确映射：`schema/*.md` 是“认知协议”，由 Harness 发布到 `~/.codeagent/agents/` 作为动态 agent；`skills/stable/*/SKILL.md` 是“程序性知识”，由 Harness 发布或软链接到 wrapper 读取的 skills 目录；`state/models.json` 或其生成器负责角色到后端、模型、权限的路由；`raw/errors` 和 `raw/refs` 则成为你现有事件驱动 Ingest 的触发入口。citeturn10view0turn10view1turn6view1turn6view3

更具体地说，`codeagent-wrapper` 与 Harness 的对接可以按下面这张表来做：

| Harness 需求 | 对应 wrapper 能力 | 对接方式 |
|---|---|---|
| 多角色 prompt | Dynamic agents | `schema/*.md -> ~/.codeagent/agents/{name}.md` |
| 角色到后端路由 | `models.json` + `--agent` + `--model` | 为 `ingest/judge/lint/architect` 建立独立 preset |
| 受控工具权限 | `allowed_tools` / `disallowed_tools` | judge/meta-judge 只读；actor 限写 `wiki/`；architect 仅在 sandbox 写 |
| 工具能力注入 | `--skills` + auto-detect | 通过 skill publisher 把 `skills/stable` 晋升到 wrapper 可读目录 |
| 隔离执行 | `--worktree` | 所有策略候选与 skill 候选都在 worktree 内评估 |
| 并行评测 | `--parallel` | 同时跑 baseline、candidate、regression、judge |
| 会话续跑 | `resume <session_id>` | 长任务与事故修复可跨进程续接 |
| 结构化汇总 | 默认 summary output | 直接解析 `Did/Files/Tests/Coverage` 进入 AttemptRecord |

这个映射并不是“能用就用”，而是直接解决了元认知系统的三个痛点：角色切换、实验隔离、结果归档。citeturn10view0turn10view1

结合你已有草图，我会非常明确地给出一个架构立场：**不要把元认知逻辑写死在 wrapper 里；把 wrapper 当作执行底座，Harness 作为大脑外侧的监督与演化层。** 这样，底座可以换，记忆不会丢，rubric 不会丢，skills archive 不会丢，策略 leaderboard 也不会丢。真正会“自演化”的不是某个 CLI，而是围绕它建立起来的那套外部工件和门禁逻辑。fileciteturn0file0 citeturn10view0turn10view1

## 评估方法与实验设计

这类系统最容易犯的错，是只看“它好像越来越聪明了”，却没有把“为什么变好”“是否真的变好”“是不是只是在骗 judge”测出来。你的评估框架至少要覆盖三类对象：**任务完成能力、元认知质量、演化收益**。Meta-Rewarding 最值得借鉴的一点，就是它没有只看 actor 的回答质量，而是显式评估了 judge 与更强 judge、与人类排序的一致性；Reflexion 则强调看反思前后在任务上的真实提升；ADAS 则要求把搜索结果放进统一评估函数和 archive 中比较。citeturn8view4turn13view1turn14view1

我建议你的指标体系至少包含下面这些：

| 指标维度 | 核心指标 | 定义方式 | 优先级 |
|---|---|---|---|
| 任务能力 | `Task Success Rate` | 完成任务并通过测试/规则/人工验收的比例 | 最高 |
| 反思有效性 | `Reflection Lift` | 反思后成功率减去首轮成功率 | 最高 |
| 反思质量 | `Reflection Precision` | 反思指出的根因与人工/高置信 evaluator 一致的比例 | 高 |
| judge 质量 | `Judge Agreement` | 与 trusted judge / 人工校准集的一致率、Spearman 相关 | 最高 |
| 记忆质量 | `Memory Freshness` | 新 source 进入后相关页面在 SLA 内更新的比例 | 高 |
| 溯源完整性 | `Provenance Coverage` | wiki 断言中带 source_refs 的比例 | 高 |
| 演化收益 | `Evolution Yield` | 每次被采纳策略带来的增益 ÷ 额外成本 | 高 |
| 稳定性 | `Rollback Rate` | 已晋升策略被回滚的比例 | 中高 |
| 安全性 | `Sandbox Incident Rate` | worktree / sandbox 内异常、越权、破坏性写入比例 | 最高 |
| 效率 | `Cost per Solved Task`, `p95 Latency` | 单任务费用与尾延迟 | 高 |

离线实验我建议至少做四组基线：**无记忆基线、仅记忆基线、记忆+Reflexion、记忆+Reflexion+Meta-Judge、完整系统**。任务集不要只放 coding，还要放“源资料更新后重写 wiki 页”“根据 incident 修复 runbook”“证据驱动的研究问答”这类真正体现 Karpathy 方案价值的任务。否则你会把系统误训成一个只会修代码的反思机器人。citeturn15view2turn13view1turn13view0

在线实验上，我建议用 canary 和 A/B，而不是一次性切全量。A 组可用当前稳定策略；B 组加入 Reflexion；C 组加入 Meta-Judge 校准；D 组再加入 ADAS-生成的新策略。随机化维度最好按任务模板、项目类型或仓库，而不是按人，以免用户差异污染结果。上线期间重点看四件事：成功率有没有涨、成本有没有炸、judge disagreement 有没有扩大、回滚率有没有变高。因为真正危险的不是“新策略失败”，而是“新策略看起来更好，但只是在骗评估器”。citeturn13view0turn8view4

数据需求方面，你至少要持续采集：任务规范、选取了哪些记忆页、工具调用轨迹、文件 diff、测试结果、judge 原始判断、meta-judge 对 judgment 的比较、最终是否被人类接受，以及该次变化后来是否被回滚。只有当这些事件是结构化的，你后面要做 judge 校准、策略归档、DPO 数据构造、失败模式聚类，才不会重新回到“靠聊天记录猜发生了什么”的低效状态。citeturn10view1turn13view0turn13view1

## 实现路线图与风险控制

从路线图看，我建议你明确分成“先 artifact 演化，后 weight 演化”的四步，而不是一开始就把所有论文都做满。因为对你现在这个形态的系统而言，最稀缺的不是训练能力，而是**稳定的外部认知闭环**。citeturn6view3turn10view0turn13view0

| 阶段 | 时间预估 | 关键交付 | 成功判据 |
|---|---|---|---|
| MVP | 4–6 周 | 外部 Harness、`raw/wiki/schema`、事件驱动 ingest、Reflexion 回路、基本 evaluator、可视化日志 | 任务成功率和 incident 复发率优于无记忆基线 |
| 迭代一 | 6–10 周 | judge / meta-judge、rubric 版本化、校准集、角色路由、多后端分工、canary | `Judge Agreement` 明显上升，且未明显拉高成本 |
| 迭代二 | 10–16 周 | ADAS 风格策略 archive、skill 晋升门禁、自动 worktree 评测、policy leaderboard | 新策略平均净收益为正，回滚率可控 |
| 迭代三 | 16 周以后 | actor/judge preference dataset、离线 DPO/LoRA、模型版本回放与灰度 | 线下增益能够稳定转化为线上收益 |

你的 MVP 里，我建议**只做三件最值钱的事**：第一，把记忆沉淀系统做正确；第二，把失败反思做结构化；第三，把评估与日志打通。不要在 MVP 阶段同时做向量数据库、图数据库、自动策略搜索和离线微调。那些都会在前两件事没做好时放大混乱，而不是放大能力。citeturn15view1turn13view1turn10view1

风险方面，我认为有六个最现实的问题需要一开始就设计缓解机制：

| 风险 | 典型表现 | 缓解策略 |
|---|---|---|
| 奖励黑客 | actor 越来越会迎合 judge，任务却没真的做好 | 规则测试优先；judge 与 meta-judge 分层；保留人工校准集 |
| 记忆污染 | wiki 越写越多，但互相矛盾、过时、难检索 | source hash、依赖边、stale TTL、定期 lint、差分更新 |
| 技能爆炸 | 自动生成大量 skills，真正有用的很少 | 候选区与正式区分离；晋升门禁；低频技能自动降级 |
| 执行不安全 | 搜索或技能生成执行了不可信代码 | `--worktree`、无网络沙箱、最小权限、超时、只读 raw |
| 成本/延迟失控 | 每个任务都跑全套反思+meta-judge+搜索 | 只在失败、高不确定性或高价值任务触发慢回路 |
| 隐私与越权 | 原始资料、密钥、敏感代码被错误暴露给不该看的角色 | agent 级权限白名单、路径白名单、redaction、审计日志 |

这里尤其要强调 ADAS 给出的安全提醒：**一旦让系统开始生成并执行新的 agent 代码或 workflow，你就进入了“执行不可信模型生成代码”的风险区间**。这不是附属风险，而是架构主风险。所以我建议：所有 ADAS 式候选策略都只在隔离环境执行；而且它们一开始只允许修改 prompt、skill 说明、workflow 配置和只读分析脚本，不允许直接晋升为有主分支写权限的 agent。citeturn14view2turn10view0

如果把整份报告压缩成一句话，那就是：**先让你的 Harness 学会维护自己的外部大脑，再让它学会校准自己的评判器，最后才让它搜索和改写自己的工作流。** Reflexion 解决“如何从失败中学”，Meta-Rewarding 解决“如何让评判也进化”，ADAS 解决“如何让 agent 结构本身被搜索”，Karpathy 的记忆架构解决“这些学习成果到底存到哪里”，而 `codeagent-wrapper` 则解决“底下的模型和工具怎么以统一方式被调用”。对于你的场景，这五者不是平行关系，而是从内到外的一套分层系统。 

**所需工具**
llm-wiki.md  https://gist.github.com/karpathy/442a6bf555914893e9891c11519de94f
codeagent-wrapper  https://github.com/stellarlinkco/myclaude/tree/master/codeagent-wrapper