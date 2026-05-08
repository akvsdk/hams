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
	attemptID := findFirstJSONBaseName(t, filepath.Join(root, ".harness/raw/runs", taskID))
	if err := run([]string{"judge", "append", "--task", taskID, "--attempt", attemptID, "--rubric", "rubric-v1", "--score", "pass", "--rationale", "tests passed", "--confidence", "high", "--judge-role", "judge"}); err != nil {
		t.Fatalf("run judge append: %v", err)
	}
	if err := run([]string{"reflection", "append", "--task", taskID, "--failure-mode", "thin-coverage", "--evidence", "judge needed extra checks", "--lesson", "capture lessons next to validation", "--recommended-fix", "record both machine and human views", "--scope", "runtime"}); err != nil {
		t.Fatalf("run reflection append: %v", err)
	}
	judgmentID := findFirstJSONBaseName(t, filepath.Join(root, ".harness/raw/runs", taskID, "judgments"))
	lessonPath := findFirstRelativePath(t, root, filepath.Join(root, ".harness/wiki/lessons"), ".md")
	if err := run([]string{
		"policy", "append",
		"--artifact", "skill",
		"--path", ".harness/skills/candidate/retry-loop.md",
		"--expected-gain", "reduce repeated retries",
		"--sandbox-result", "review-only candidate record",
		"--evidence-ref", "attempt:.harness/raw/runs/" + taskID + "/" + attemptID + ".json",
		"--evidence-ref", "judgment:.harness/raw/runs/" + taskID + "/judgments/" + judgmentID + ".json",
		"--evidence-ref", "lesson:" + lessonPath,
	}); err != nil {
		t.Fatalf("run policy append: %v", err)
	}
	policyData, err := os.ReadFile(filepath.Join(root, ".harness/state/manifests/policies.jsonl"))
	if err != nil {
		t.Fatalf("read policies manifest: %v", err)
	}
	candidateID := extractCandidateID(t, string(policyData))
	if err := run([]string{"policy", "review", "--candidate", candidateID, "--reviewer", "cli-reviewer", "--notes", "freeze candidate input"}); err != nil {
		t.Fatalf("run policy review: %v", err)
	}
	reviewData, err := os.ReadFile(filepath.Join(root, ".harness/state/manifests/policy_reviews.jsonl"))
	if err != nil {
		t.Fatalf("read policy reviews manifest: %v", err)
	}
	snapshotID := extractSnapshotID(t, string(reviewData))
	if err := run([]string{"policy", "decide", "--snapshot", snapshotID, "--decision", "no_op", "--rationale", "CLI smoke only records the gate decision", "--decider", "cli-gate"}); err != nil {
		t.Fatalf("run policy decide: %v", err)
	}
	if err := run([]string{"validate"}); err != nil {
		t.Fatalf("run validate: %v", err)
	}
}

func TestRunCLIContextBuildWritesContextPack(t *testing.T) {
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
	if err := os.WriteFile(filepath.Join(root, ".harness/wiki/runbooks/retry.md"), []byte("# Retry\n\nRetry context.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".harness/schema/actor.md"), []byte("# Actor\n\nActor context.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".harness/skills/stable/retry.md"), []byte("# Retry Skill\n\nExplicit stable skill.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"task", "create", "--goal", "Retry actor work", "--workdir", root, "--backend-role", "actor"}); err != nil {
		t.Fatalf("run task create: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(root, ".harness/state/manifests/tasks.jsonl"))
	if err != nil {
		t.Fatalf("read tasks manifest: %v", err)
	}
	taskID := extractTaskID(t, string(data))

	if err := run([]string{"context", "build", "--task", taskID}); err != nil {
		t.Fatalf("run context build: %v", err)
	}

	packPath := filepath.Join(root, ".harness/state/context-packs", taskID+".json")
	pack, err := os.ReadFile(packPath)
	if err != nil {
		t.Fatalf("context pack missing: %v", err)
	}
	content := string(pack)
	for _, want := range []string{`"consumer_hint": "codex|claude|codeagent-wrapper"`, ".harness/skills/stable/retry.md", "Stable skills are inert"} {
		if !strings.Contains(content, want) {
			t.Fatalf("context pack missing %q:\n%s", want, content)
		}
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

func extractCandidateID(t *testing.T, manifest string) string {
	t.Helper()

	const key = `"candidate_id":"`
	start := strings.Index(manifest, key)
	if start < 0 {
		t.Fatalf("manifest missing candidate_id: %s", manifest)
	}
	start += len(key)
	end := strings.Index(manifest[start:], `"`)
	if end < 0 {
		t.Fatalf("manifest has malformed candidate_id: %s", manifest)
	}
	return manifest[start : start+end]
}

func extractSnapshotID(t *testing.T, manifest string) string {
	t.Helper()

	const key = `"snapshot_id":"`
	start := strings.Index(manifest, key)
	if start < 0 {
		t.Fatalf("manifest missing snapshot_id: %s", manifest)
	}
	start += len(key)
	end := strings.Index(manifest[start:], `"`)
	if end < 0 {
		t.Fatalf("manifest has malformed snapshot_id: %s", manifest)
	}
	return manifest[start : start+end]
}

func findFirstJSONBaseName(t *testing.T, dir string) string {
	t.Helper()

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		return strings.TrimSuffix(entry.Name(), ".json")
	}
	t.Fatalf("no json files found in %s", dir)
	return ""
}

func findFirstRelativePath(t *testing.T, root, dir, ext string) string {
	t.Helper()

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ext {
			continue
		}
		abs := filepath.Join(dir, entry.Name())
		rel, err := filepath.Rel(root, abs)
		if err != nil {
			t.Fatal(err)
		}
		return filepath.ToSlash(rel)
	}
	t.Fatalf("no %s files found in %s", ext, dir)
	return ""
}
