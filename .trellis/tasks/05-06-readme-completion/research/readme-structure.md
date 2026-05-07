# Research: README structure for Agent Harness scaffold

- Query: Research README structure conventions for developer-tool / AI-agent workflow repositories; compare comparable tools or patterns; map findings onto this Trellis-managed Agent Harness scaffold.
- Scope: mixed
- Date: 2026-05-06

## Findings

### Files found

- `README.md` - Current root README is a Chinese architecture narrative for a "元认知自演化 Agent Harness"; it lacks Markdown heading syntax, a project status section, repository structure, getting-started instructions, and clear separation between implemented scaffold and planned runtime capabilities.
- `.trellis/tasks/05-06-readme-completion/prd.md` - Defines the README completion goal, acceptance criteria, constraints, and out-of-scope items for this task.
- `.trellis/workflow.md` - Source of truth for Trellis workflow commands, task lifecycle, research persistence, JSONL context curation, implementation/check agents, and finish flow.
- `AGENTS.md` - Root AI-assistant instructions describing Trellis-managed project knowledge locations and subagent policy.
- `.trellis/spec/backend/index.md` - Placeholder backend spec index; relevant mainly as evidence that backend implementation conventions are not yet filled.
- `.trellis/spec/frontend/index.md` - Placeholder frontend spec index; relevant mainly as evidence that frontend implementation conventions are not yet filled.

### Code and documentation patterns

- Current README's value proposition is present but not discoverable as a normal README: it starts with plain text rather than `#` heading syntax and moves directly into concept narrative (`README.md:1`, `README.md:3`).
- Current README contains useful conceptual material worth preserving: meta-cognitive self-evolution (`README.md:3`-`README.md:5`), four-layer architecture (`README.md:6`-`README.md:23`), rollout phases (`README.md:25`-`README.md:44`), scheduler pseudocode (`README.md:45`-`README.md:66`), and safety controls (`README.md:69`-`README.md:72`).
- PRD requires a reader to quickly understand project purpose, current state, architecture, getting started, Trellis workflow, and planned-vs-existing capabilities (`.trellis/tasks/05-06-readme-completion/prd.md:3`-`.trellis/tasks/05-06-readme-completion/prd.md:5`).
- PRD explicitly says the repo has no application source, build script, or package manager file, so README must not invent install/build/test/runtime commands (`.trellis/tasks/05-06-readme-completion/prd.md:12`-`.trellis/tasks/05-06-readme-completion/prd.md:13`, `.trellis/tasks/05-06-readme-completion/prd.md:31`-`.trellis/tasks/05-06-readme-completion/prd.md:32`).
- PRD acceptance criteria require commands and paths to be grounded in current repo facts or explicitly marked as planned (`.trellis/tasks/05-06-readme-completion/prd.md:37`-`.trellis/tasks/05-06-readme-completion/prd.md:41`).
- Trellis workflow offers concrete, current commands that README can safely include: developer initialization (`.trellis/workflow.md:17`-`.trellis/workflow.md:25`), task lifecycle commands (`.trellis/workflow.md:40`-`.trellis/workflow.md:76`), context discovery (`.trellis/workflow.md:89`-`.trellis/workflow.md:95`), and Phase 1/2/3 flow (`.trellis/workflow.md:142`-`.trellis/workflow.md:198`).
- Trellis workflow requires research and decisions to be persisted to files (`.trellis/workflow.md:5`-`.trellis/workflow.md:11`, `.trellis/workflow.md:338`-`.trellis/workflow.md:345`), which is a concrete existing behavior the README can present as a project discipline.
- `AGENTS.md` gives a concise repository map: `.trellis/workflow.md`, `.trellis/spec/`, `.trellis/workspace/`, `.trellis/tasks/`, `.agents/skills/`, and `.codex/agents/` (`AGENTS.md:6`-`AGENTS.md:17`).
- Backend and frontend spec indexes are scaffold placeholders, not project-specific conventions yet (`.trellis/spec/backend/index.md:7`-`.trellis/spec/backend/index.md:21`, `.trellis/spec/frontend/index.md:7`-`.trellis/spec/frontend/index.md:22`).
- Spec indexes currently say documentation should be English (`.trellis/spec/backend/index.md:38`, `.trellis/spec/frontend/index.md:39`), while PRD temporarily chooses Chinese because README and user request are Chinese (`.trellis/tasks/05-06-readme-completion/prd.md:20`-`.trellis/tasks/05-06-readme-completion/prd.md:21`). Treat this as a caveat for the implement/check agents rather than silently switching language.

### External references

- GitHub Docs, "About the repository README file" (opened 2026-05-06): README should explain what the project does, why it is useful, how users get started, where to get help, and who maintains/contributes. GitHub also recommends relative links for repo-local docs and keeping longer docs outside the README when they exceed getting-started scope. Source: https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/customizing-your-repository/about-readmes
- Google Developer Documentation Style Guide, "READMEs" (opened 2026-05-06): README is a short directory/package summary for first-time code browsers. Minimum package README content includes purpose, contact/status, usage, and links to relevant documentation. Source: https://google.github.io/styleguide/docguide/READMEs.html
- OpenAI Agents SDK Python README (opened 2026-05-06): Comparable AI-agent tooling README pattern: one-line product definition, core concepts list, documentation/examples links, "Get started", first runnable/sandboxed example, and acknowledgements/dependency notes. Source: https://github.com/openai/openai-agents-python/blob/main/README.md
- LangChain README (opened 2026-05-06): Comparable AI/agent ecosystem README pattern: quickstart first, then ecosystem map, documentation, community, and additional resources. Source: https://github.com/langchain-ai/langchain/blob/master/README.md
- Microsoft AutoGen README (opened 2026-05-06): Comparable agent framework README pattern: installation, quickstart, version/status guidance, migration/status note, contribution limits, FAQ/community support, and legal/license notice. Source: https://github.com/microsoft/autogen

### Recommended README structure for this repo

The README should be a project homepage, not a runtime manual. Recommended sections:

1. `# Agent Harness` plus a short Chinese subtitle that states it is a Trellis-managed scaffold for a meta-cognitive, self-evolving AI coding workflow.
2. `## 当前状态` with a small table separating "已具备" from "规划中". Current: Trellis task/workflow scaffold, cross-platform agent/skill config, task PRD/research/context files. Planned: Go scheduler, Cloudflare memory, Meta-Judge runtime, PVE sandbox.
3. `## 适合谁阅读` for maintainers/builders of the harness, not end users of a finished product.
4. `## 核心理念` preserving the meta-cognitive narrative, but condensed so the first screen is not only philosophy.
5. `## 当前仓库结构` listing `.trellis/`, `.agents/`, `.claude/`, `.codex/`, `.cursor/`, `AGENTS.md`, and `README.md` with repo-fact descriptions.
6. `## 快速开始` using only existing Trellis commands: inspect current task, initialize developer identity if needed, list spec packages, create/start/archive tasks where appropriate. Avoid package-manager commands.
7. `## Trellis 工作流` describing Plan -> Execute -> Finish and how `prd.md`, `research/`, `implement.jsonl`, and `check.jsonl` are used.
8. `## 架构蓝图` retaining the four-layer architecture, preferably as a Markdown table instead of the current loose line blocks.
9. `## 演进路线` listing MVP/local isolation, memory persistence, Meta-Judge, and PVE sandbox as planned phases, clearly marked as not yet implemented runtime.
10. `## 安全与治理原则` preserving approval gateway, regression testing, retry/token limits, plus the existing Trellis discipline of persisted research and spec updates.
11. `## 贡献方式 / 继续建设` pointing readers to Trellis task creation, PRD update, research artifacts, implementation/check agents, and spec update flow.
12. `## 边界与非目标` to prevent misunderstanding: no app source, no product runtime, no installable package, no CI at present.

### Suggested wording and content guardrails

- Use Chinese as the README language for this task, because current README and PRD are Chinese; mention that package-level implementation specs currently prefer English if that becomes relevant.
- Avoid badges unless the repo has real package, test, CI, license, or release state to show.
- Avoid "安装", "运行服务", "构建", or "测试" sections unless they only state that no product runtime exists yet. Use "快速开始：理解和继续建设这个仓库" instead.
- Every command block should correspond to an existing `.trellis/scripts/*.py` command documented in `.trellis/workflow.md`.
- Keep the current Go pseudocode only if it is explicitly labelled as "规划中的调度器伪代码"; otherwise readers may infer a Go module exists.
- Prefer repo-relative links such as `[Trellis workflow](.trellis/workflow.md)` so links work in clones.
- The README should use standard Markdown headings and tables to improve GitHub outline rendering.

## Related Specs

- `.trellis/spec/backend/index.md` - Placeholder backend guideline index; no backend-specific rules to apply yet.
- `.trellis/spec/frontend/index.md` - Placeholder frontend guideline index; no frontend-specific rules to apply yet.
- `.trellis/workflow.md` - Workflow source of truth for task lifecycle, research persistence, JSONL context curation, subagent routing, and finish flow.
- `.trellis/tasks/05-06-readme-completion/prd.md` - Task requirements and acceptance criteria.

## Caveats / Not Found

- No application source tree, package manager manifest, build script, CI workflow, Go module, Cloudflare schema, or PVE automation was found in the retrieved repo context; README must mark those as roadmap/design items, not current capabilities.
- Backend/frontend spec files are scaffold placeholders and do not yet provide project-specific coding conventions.
- External examples are larger, mature projects with runnable packages; their structure is useful, but their install/quickstart patterns should not be copied verbatim into this scaffold.
- There is a language mismatch: generic backend/frontend spec indexes ask for English docs, but the task PRD and existing README are Chinese. For this README task, Chinese is the better fit unless the main agent asks the user to choose otherwise.
