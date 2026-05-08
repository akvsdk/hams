package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"harness/internal/runtime"
)

type multiValueFlag []string

func (m *multiValueFlag) String() string {
	return strings.Join(*m, ",")
}

func (m *multiValueFlag) Set(value string) error {
	*m = append(*m, value)
	return nil
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "harness:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return usage()
	}
	if args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		printUsage(os.Stdout)
		return nil
	}

	// 当前 MVP 故意以当前工作目录作为 repo 根目录。
	// 这样 `harness validate` 的行为直观：在哪个仓库运行，就校验哪个仓库的 `.harness/`。
	rt := runtime.New(".")
	switch args[0] {
	case "init":
		return rt.InitWorkspace()
	case "task":
		return runTask(rt, args[1:])
	case "attempt":
		return runAttempt(rt, args[1:])
	case "judge":
		return runJudge(rt, args[1:])
	case "reflection":
		return runReflection(rt, args[1:])
	case "policy":
		return runPolicy(rt, args[1:])
	case "context":
		return runContext(rt, args[1:])
	case "validate":
		report := rt.Validate()
		if report.OK {
			fmt.Fprintln(os.Stdout, "Harness workspace is valid")
			return nil
		}
		for _, item := range report.Errors {
			fmt.Fprintln(os.Stderr, item)
		}
		return fmt.Errorf("validation failed with %d error(s)", len(report.Errors))
	default:
		return usage()
	}
}

func runTask(rt *runtime.Runtime, args []string) error {
	if len(args) == 0 || args[0] != "create" {
		return fmt.Errorf("usage: harness task create --goal <goal> --workdir <path>")
	}

	// Go 标准库 flag 足够支撑第一版 CLI；暂不引入 cobra/urfave-cli，
	// 是为了让 runtime 二进制保持低依赖，也方便学习最基础的参数解析。
	flags := flag.NewFlagSet("task create", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	goal := flags.String("goal", "", "task goal")
	workdir := flags.String("workdir", "", "execution workdir")
	backendRole := flags.String("backend-role", "", "optional backend role")
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}

	task, err := rt.CreateTask(runtime.CreateTaskOptions{
		Goal:        *goal,
		Workdir:     *workdir,
		BackendRole: *backendRole,
	})
	if err != nil {
		return err
	}
	fmt.Fprintln(os.Stdout, task.TaskID)
	return nil
}

func runAttempt(rt *runtime.Runtime, args []string) error {
	if len(args) == 0 || args[0] != "append" {
		return fmt.Errorf("usage: harness attempt append --task <task-id> --summary <summary> --status <status>")
	}

	// attempt append 只负责记录一次尝试的最小事实。
	// 后续 wrapper、judge、Reflexion 都应在这个记录边界上扩展，而不是绕过它直接写散落文件。
	flags := flag.NewFlagSet("attempt append", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	taskID := flags.String("task", "", "task id")
	summary := flags.String("summary", "", "attempt summary")
	status := flags.String("status", "", "attempt status")
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}

	attempt, err := rt.AppendAttempt(runtime.AppendAttemptOptions{
		TaskID:  *taskID,
		Summary: *summary,
		Status:  *status,
	})
	if err != nil {
		return err
	}
	fmt.Fprintln(os.Stdout, attempt.AttemptID)
	return nil
}

func runJudge(rt *runtime.Runtime, args []string) error {
	if len(args) == 0 || args[0] != "append" {
		return fmt.Errorf("usage: harness judge append --task <task-id> --attempt <attempt-id> --rubric <rubric-id> --score <score> --rationale <text> --confidence <value> --judge-role <role>")
	}

	flags := flag.NewFlagSet("judge append", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	taskID := flags.String("task", "", "task id")
	attemptID := flags.String("attempt", "", "attempt id")
	rubricID := flags.String("rubric", "", "rubric id")
	score := flags.String("score", "", "judgment score or grade")
	rationale := flags.String("rationale", "", "judgment rationale")
	confidence := flags.String("confidence", "", "judge confidence")
	judgeRole := flags.String("judge-role", "", "judge role or backend")
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}

	judgment, err := rt.AppendJudgment(runtime.AppendJudgmentOptions{
		TaskID:     *taskID,
		AttemptID:  *attemptID,
		RubricID:   *rubricID,
		Score:      *score,
		Rationale:  *rationale,
		Confidence: *confidence,
		JudgeRole:  *judgeRole,
	})
	if err != nil {
		return err
	}
	fmt.Fprintln(os.Stdout, judgment.JudgmentID)
	return nil
}

func runReflection(rt *runtime.Runtime, args []string) error {
	if len(args) == 0 || args[0] != "append" {
		return fmt.Errorf("usage: harness reflection append --task <task-id> --failure-mode <mode> --evidence <text> --lesson <text> --recommended-fix <text> --scope <scope>")
	}

	flags := flag.NewFlagSet("reflection append", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	taskID := flags.String("task", "", "task id")
	failureMode := flags.String("failure-mode", "", "failure mode")
	evidence := flags.String("evidence", "", "supporting evidence")
	lesson := flags.String("lesson", "", "portable lesson")
	recommendedFix := flags.String("recommended-fix", "", "recommended fix")
	scope := flags.String("scope", "", "applicable scope")
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}

	reflection, err := rt.AppendReflection(runtime.AppendReflectionOptions{
		TaskID:         *taskID,
		FailureMode:    *failureMode,
		Evidence:       *evidence,
		Lesson:         *lesson,
		RecommendedFix: *recommendedFix,
		Scope:          *scope,
	})
	if err != nil {
		return err
	}
	fmt.Fprintln(os.Stdout, reflection.ReflectionID)
	return nil
}

func runContext(rt *runtime.Runtime, args []string) error {
	if len(args) == 0 || args[0] != "build" {
		return fmt.Errorf("usage: harness context build --task <task-id>")
	}

	// context build 只生成可审计输入包，不调用任何后端。
	// 这样 skill loading 的边界保持显式：只有写入 pack 的 stable skill 才会影响后续执行。
	flags := flag.NewFlagSet("context build", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	taskID := flags.String("task", "", "task id")
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}

	pack, err := rt.BuildContextPack(runtime.BuildContextPackOptions{TaskID: *taskID})
	if err != nil {
		return err
	}
	fmt.Fprintln(os.Stdout, pack.ContextPackPath)
	return nil
}

func runPolicy(rt *runtime.Runtime, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: harness policy <append|review|decide>")
	}
	switch args[0] {
	case "append":
		return runPolicyAppend(rt, args[1:])
	case "review":
		return runPolicyReview(rt, args[1:])
	case "decide":
		return runPolicyDecide(rt, args[1:])
	default:
		return fmt.Errorf("usage: harness policy <append|review|decide>")
	}
}

func runPolicyAppend(rt *runtime.Runtime, args []string) error {
	// policy append 只负责把候选策略记录成稳定工件，
	// 不在这一版里偷偷做 gate、promotion 或 rollout 自动化。
	flags := flag.NewFlagSet("policy append", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	artifact := flags.String("artifact", "", "artifact kind")
	path := flags.String("path", "", "repo-relative artifact path")
	expectedGain := flags.String("expected-gain", "", "expected gain")
	sandboxResult := flags.String("sandbox-result", "", "sandbox result summary")
	status := flags.String("status", "candidate", "candidate gate status")
	var evidenceRefs multiValueFlag
	flags.Var(&evidenceRefs, "evidence-ref", "evidence ref in <kind>:<repo-relative-path> form; repeatable")
	if err := flags.Parse(args); err != nil {
		return err
	}

	candidate, err := rt.AppendPolicyCandidate(runtime.AppendPolicyCandidateOptions{
		ArtifactKind:  *artifact,
		ArtifactPath:  *path,
		ExpectedGain:  *expectedGain,
		SandboxResult: *sandboxResult,
		GateStatus:    *status,
		EvidenceRefs:  []string(evidenceRefs),
	})
	if err != nil {
		return err
	}
	fmt.Fprintln(os.Stdout, candidate.CandidateID)
	return nil
}

func runPolicyReview(rt *runtime.Runtime, args []string) error {
	flags := flag.NewFlagSet("policy review", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	candidateID := flags.String("candidate", "", "policy candidate id")
	reviewer := flags.String("reviewer", "", "reviewer role or name")
	notes := flags.String("notes", "", "review notes")
	if err := flags.Parse(args); err != nil {
		return err
	}

	snapshot, err := rt.AppendPolicyReviewSnapshot(runtime.AppendPolicyReviewSnapshotOptions{
		CandidateID: *candidateID,
		Reviewer:    *reviewer,
		Notes:       *notes,
	})
	if err != nil {
		return err
	}
	fmt.Fprintln(os.Stdout, snapshot.SnapshotID)
	return nil
}

func runPolicyDecide(rt *runtime.Runtime, args []string) error {
	// policy decide 只记录 gate 结论；真正的 promotion/rollback 会在后续命令显式执行。
	flags := flag.NewFlagSet("policy decide", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	snapshotID := flags.String("snapshot", "", "policy review snapshot id")
	decisionValue := flags.String("decision", "", "gate decision: promote, reject, or no_op")
	rationale := flags.String("rationale", "", "decision rationale")
	decider := flags.String("decider", "", "decider role or name")
	if err := flags.Parse(args); err != nil {
		return err
	}

	decision, err := rt.AppendPolicyGateDecision(runtime.AppendPolicyGateDecisionOptions{
		SnapshotID: *snapshotID,
		Decision:   *decisionValue,
		Rationale:  *rationale,
		Decider:    *decider,
	})
	if err != nil {
		return err
	}
	fmt.Fprintln(os.Stdout, decision.DecisionID)
	return nil
}

func usage() error {
	printUsage(os.Stderr)
	return fmt.Errorf("usage: harness <init|task|attempt|judge|reflection|policy|context|validate>")
}

func printUsage(out *os.File) {
	fmt.Fprintln(out, "usage: harness <init|task|attempt|judge|reflection|policy|context|validate>")
	fmt.Fprintln(out, "")
	fmt.Fprintln(out, "commands:")
	fmt.Fprintln(out, "  init")
	fmt.Fprintln(out, "  task create --goal <goal> --workdir <path> [--backend-role <role>]")
	fmt.Fprintln(out, "  attempt append --task <task-id> --summary <summary> --status <succeeded|failed|blocked|running>")
	fmt.Fprintln(out, "  judge append --task <task-id> --attempt <attempt-id> --rubric <rubric-id> --score <score> --rationale <text> --confidence <value> --judge-role <role>")
	fmt.Fprintln(out, "  reflection append --task <task-id> --failure-mode <mode> --evidence <text> --lesson <text> --recommended-fix <text> --scope <scope>")
	fmt.Fprintln(out, "  policy append --artifact <prompt|skill|workflow|routing|schema> --path <path> --expected-gain <text> --sandbox-result <text> --evidence-ref <attempt|judgment|reflection|lesson|doc>:<path> [--evidence-ref ...] [--status <candidate|rejected|promoted|rolled_back>]")
	fmt.Fprintln(out, "  policy review --candidate <candidate-id> [--reviewer <role-or-name>] [--notes <text>]")
	fmt.Fprintln(out, "  policy decide --snapshot <snapshot-id> --decision <promote|reject|no_op> --rationale <text> [--decider <role-or-name>]")
	fmt.Fprintln(out, "  context build --task <task-id>")
	fmt.Fprintln(out, "  validate")
}
