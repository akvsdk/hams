package main

import (
	"flag"
	"fmt"
	"os"

	"harness/internal/runtime"
)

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

func usage() error {
	printUsage(os.Stderr)
	return fmt.Errorf("usage: harness <init|task|attempt|validate>")
}

func printUsage(out *os.File) {
	fmt.Fprintln(out, "usage: harness <init|task|attempt|validate>")
	fmt.Fprintln(out, "")
	fmt.Fprintln(out, "commands:")
	fmt.Fprintln(out, "  init")
	fmt.Fprintln(out, "  task create --goal <goal> --workdir <path> [--backend-role <role>]")
	fmt.Fprintln(out, "  attempt append --task <task-id> --summary <summary> --status <succeeded|failed|blocked|running>")
	fmt.Fprintln(out, "  validate")
}
