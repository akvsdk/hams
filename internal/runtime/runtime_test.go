package runtime

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func fixedRuntime(t *testing.T) (*Runtime, string) {
	t.Helper()

	root := t.TempDir()
	rt := New(root)
	rt.Now = func() time.Time {
		return time.Date(2026, 5, 7, 10, 11, 12, 0, time.UTC)
	}
	return rt, root
}

func TestInitWorkspaceCreatesRequiredDirectoriesAndManifest(t *testing.T) {
	rt, root := fixedRuntime(t)

	if err := rt.InitWorkspace(); err != nil {
		t.Fatalf("InitWorkspace() error = %v", err)
	}

	for _, rel := range RequiredDirectories {
		info, err := os.Stat(filepath.Join(root, rel))
		if err != nil {
			t.Fatalf("required directory %s missing: %v", rel, err)
		}
		if !info.IsDir() {
			t.Fatalf("%s is not a directory", rel)
		}
	}

	data, err := os.ReadFile(filepath.Join(root, TasksManifestPath))
	if err != nil {
		t.Fatalf("tasks manifest missing: %v", err)
	}
	if len(data) != 0 {
		t.Fatalf("new tasks manifest should be empty, got %q", string(data))
	}
}

func TestCreateTaskAppendsTaskSpec(t *testing.T) {
	rt, root := fixedRuntime(t)
	if err := rt.InitWorkspace(); err != nil {
		t.Fatal(err)
	}

	task, err := rt.CreateTask(CreateTaskOptions{
		Goal:        "Build local runtime records",
		Workdir:     "/tmp/project",
		Constraints: []string{"local-first"},
		BackendRole: "actor",
	})
	if err != nil {
		t.Fatalf("CreateTask() error = %v", err)
	}

	if task.TaskID != "task-20260507T101112Z-build-local-runtime-records" {
		t.Fatalf("TaskID = %q", task.TaskID)
	}
	if !task.CreatedAt.Equal(rt.Now()) {
		t.Fatalf("CreatedAt = %s", task.CreatedAt)
	}

	records := readJSONLLines[TaskSpec](t, filepath.Join(root, TasksManifestPath))
	if len(records) != 1 {
		t.Fatalf("manifest records = %d", len(records))
	}
	if records[0].Goal != "Build local runtime records" || records[0].Workdir != "/tmp/project" {
		t.Fatalf("unexpected task record: %#v", records[0])
	}
}

func TestAppendAttemptWritesImmutableAttemptRecord(t *testing.T) {
	rt, root := fixedRuntime(t)
	if err := rt.InitWorkspace(); err != nil {
		t.Fatal(err)
	}
	task, err := rt.CreateTask(CreateTaskOptions{
		Goal:    "Build local runtime records",
		Workdir: "/tmp/project",
	})
	if err != nil {
		t.Fatal(err)
	}

	attempt, err := rt.AppendAttempt(AppendAttemptOptions{
		TaskID:  task.TaskID,
		Summary: "created records",
		Status:  AttemptSucceeded,
	})
	if err != nil {
		t.Fatalf("AppendAttempt() error = %v", err)
	}

	wantPath := filepath.Join(root, ".harness/raw/runs", task.TaskID, attempt.AttemptID+".json")
	data, err := os.ReadFile(wantPath)
	if err != nil {
		t.Fatalf("attempt record missing: %v", err)
	}

	var got AttemptRecord
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("attempt record is invalid JSON: %v", err)
	}
	if got.TaskID != task.TaskID || got.Outputs.Summary != "created records" || got.Status != AttemptSucceeded {
		t.Fatalf("unexpected attempt: %#v", got)
	}

	second, err := rt.AppendAttempt(AppendAttemptOptions{
		TaskID:  task.TaskID,
		Summary: "same timestamp",
		Status:  AttemptSucceeded,
	})
	if err != nil {
		t.Fatalf("AppendAttempt() should allow a second immutable record: %v", err)
	}
	if second.AttemptID == attempt.AttemptID {
		t.Fatalf("second attempt reused id %q", second.AttemptID)
	}
	if _, err := os.Stat(filepath.Join(root, ".harness/raw/runs", task.TaskID, second.AttemptID+".json")); err != nil {
		t.Fatalf("second attempt record missing: %v", err)
	}
}

func TestAppendAttemptRejectsUnknownTask(t *testing.T) {
	rt, _ := fixedRuntime(t)
	if err := rt.InitWorkspace(); err != nil {
		t.Fatal(err)
	}

	_, err := rt.AppendAttempt(AppendAttemptOptions{
		TaskID:  "task-missing",
		Summary: "nothing happened",
		Status:  AttemptFailed,
	})
	if err == nil {
		t.Fatal("AppendAttempt() expected an error")
	}
	if !strings.Contains(err.Error(), "unknown task") {
		t.Fatalf("error = %v", err)
	}
}

func TestValidateRejectsInvalidTaskAndDanglingAttempt(t *testing.T) {
	rt, root := fixedRuntime(t)
	if err := rt.InitWorkspace(); err != nil {
		t.Fatal(err)
	}

	taskLine := `{"task_id":"","goal":"","constraints":[],"workdir":"","backend_role":"","created_at":"2026-05-07T10:11:12Z"}`
	if err := os.WriteFile(filepath.Join(root, TasksManifestPath), []byte(taskLine+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, ".harness/raw/runs/task-missing"), 0o755); err != nil {
		t.Fatal(err)
	}
	attemptJSON := `{
		"attempt_id":"attempt-1",
		"task_id":"task-missing",
		"status":"succeeded",
		"inputs":[],
		"outputs":{"summary":"ok","artifacts":[]},
		"files_changed":[],
		"tests":[],
		"cost":{"tokens":0,"usd":0},
		"latency":{"milliseconds":0},
		"created_at":"2026-05-07T10:11:12Z"
	}`
	if err := os.WriteFile(filepath.Join(root, ".harness/raw/runs/task-missing/attempt-1.json"), []byte(attemptJSON), 0o644); err != nil {
		t.Fatal(err)
	}

	report := rt.Validate()
	if report.OK {
		t.Fatalf("Validate() OK = true, want false")
	}

	joined := strings.Join(report.Errors, "\n")
	for _, want := range []string{"task_id is required", "goal is required", "references unknown task"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("validation errors missing %q:\n%s", want, joined)
		}
	}
}

func TestValidateRejectsMissingRequiredJSONFields(t *testing.T) {
	rt, root := fixedRuntime(t)
	if err := rt.InitWorkspace(); err != nil {
		t.Fatal(err)
	}

	taskLine := `{"task_id":"task-1","goal":"demo","workdir":"/tmp/project","created_at":"2026-05-07T10:11:12Z"}`
	if err := os.WriteFile(filepath.Join(root, TasksManifestPath), []byte(taskLine+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	attemptDir := filepath.Join(root, ".harness/raw/runs/task-1")
	if err := os.MkdirAll(attemptDir, 0o755); err != nil {
		t.Fatal(err)
	}
	attemptJSON := `{
		"attempt_id":"attempt-1",
		"task_id":"task-1",
		"status":"succeeded",
		"outputs":{"summary":"ok"},
		"created_at":"2026-05-07T10:11:12Z"
	}`
	if err := os.WriteFile(filepath.Join(attemptDir, "attempt-1.json"), []byte(attemptJSON), 0o644); err != nil {
		t.Fatal(err)
	}

	report := rt.Validate()
	if report.OK {
		t.Fatal("Validate() OK = true, want false")
	}

	joined := strings.Join(report.Errors, "\n")
	for _, want := range []string{
		"missing required field(s): constraints, backend_role",
		"missing required field(s): inputs, files_changed, tests, cost, latency",
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("validation errors missing %q:\n%s", want, joined)
		}
	}
}

func TestValidateAcceptsCreatedTaskAndAttempt(t *testing.T) {
	rt, _ := fixedRuntime(t)
	if err := rt.InitWorkspace(); err != nil {
		t.Fatal(err)
	}
	task, err := rt.CreateTask(CreateTaskOptions{Goal: "Validate records", Workdir: "/tmp/project"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rt.AppendAttempt(AppendAttemptOptions{TaskID: task.TaskID, Summary: "passed", Status: AttemptSucceeded}); err != nil {
		t.Fatal(err)
	}

	report := rt.Validate()
	if !report.OK {
		t.Fatalf("Validate() errors = %v", report.Errors)
	}
}

func readJSONLLines[T any](t *testing.T, path string) []T {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var out []T
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if line == "" {
			continue
		}
		var item T
		if err := json.Unmarshal([]byte(line), &item); err != nil {
			t.Fatalf("decode %s: %v", path, err)
		}
		out = append(out, item)
	}
	return out
}
