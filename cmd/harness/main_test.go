package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunCLICreatesTaskAttemptAndValidatesWorkspace(t *testing.T) {
	root := t.TempDir()
	oldwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(oldwd); err != nil {
			t.Fatalf("restore working directory: %v", err)
		}
	})

	if err := run([]string{"init"}); err != nil {
		t.Fatalf("run init: %v", err)
	}
	if err := run([]string{"task", "create", "--goal", "CLI smoke task", "--workdir", root}); err != nil {
		t.Fatalf("run task create: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(root, ".harness/state/manifests/tasks.jsonl"))
	if err != nil {
		t.Fatalf("read tasks manifest: %v", err)
	}
	taskID := extractTaskID(t, string(data))

	if err := run([]string{"attempt", "append", "--task", taskID, "--summary", "CLI attempt passed", "--status", "succeeded"}); err != nil {
		t.Fatalf("run attempt append: %v", err)
	}
	if err := run([]string{"validate"}); err != nil {
		t.Fatalf("run validate: %v", err)
	}
}

func TestRunHelp(t *testing.T) {
	if err := run([]string{"--help"}); err != nil {
		t.Fatalf("run --help: %v", err)
	}
}

func extractTaskID(t *testing.T, manifest string) string {
	t.Helper()

	const key = `"task_id":"`
	start := strings.Index(manifest, key)
	if start < 0 {
		t.Fatalf("manifest missing task_id: %s", manifest)
	}
	start += len(key)
	end := strings.Index(manifest[start:], `"`)
	if end < 0 {
		t.Fatalf("manifest has malformed task_id: %s", manifest)
	}
	return manifest[start : start+end]
}
