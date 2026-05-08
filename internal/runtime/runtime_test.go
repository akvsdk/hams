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

	policies, err := os.ReadFile(filepath.Join(root, PoliciesManifestPath))
	if err != nil {
		t.Fatalf("policies manifest missing: %v", err)
	}
	if len(policies) != 0 {
		t.Fatalf("new policies manifest should be empty, got %q", string(policies))
	}

	decisions, err := os.ReadFile(filepath.Join(root, PolicyDecisionsManifestPath))
	if err != nil {
		t.Fatalf("policy decisions manifest missing: %v", err)
	}
	if len(decisions) != 0 {
		t.Fatalf("new policy decisions manifest should be empty, got %q", string(decisions))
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

func TestAppendJudgmentWritesImmutableJudgmentRecord(t *testing.T) {
	rt, root := fixedRuntime(t)
	if err := rt.InitWorkspace(); err != nil {
		t.Fatal(err)
	}
	task, err := rt.CreateTask(CreateTaskOptions{
		Goal:    "Judge an attempt",
		Workdir: "/tmp/project",
	})
	if err != nil {
		t.Fatal(err)
	}
	attempt, err := rt.AppendAttempt(AppendAttemptOptions{
		TaskID:  task.TaskID,
		Summary: "ran checks",
		Status:  AttemptSucceeded,
	})
	if err != nil {
		t.Fatal(err)
	}

	judgment, err := rt.AppendJudgment(AppendJudgmentOptions{
		TaskID:     task.TaskID,
		AttemptID:  attempt.AttemptID,
		RubricID:   "rubric-v1",
		Score:      "pass",
		Rationale:  "tests and review passed",
		Confidence: "high",
		JudgeRole:  "meta-reviewer",
	})
	if err != nil {
		t.Fatalf("AppendJudgment() error = %v", err)
	}

	path := filepath.Join(root, ".harness/raw/runs", task.TaskID, "judgments", judgment.JudgmentID+".json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("judgment record missing: %v", err)
	}

	var got JudgmentRecord
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("judgment record is invalid JSON: %v", err)
	}
	if got.ObjectID != attempt.AttemptID || got.TaskID != task.TaskID || got.Score != "pass" {
		t.Fatalf("unexpected judgment: %#v", got)
	}
}

func TestAppendReflectionWritesJSONAndMarkdownLesson(t *testing.T) {
	rt, root := fixedRuntime(t)
	if err := rt.InitWorkspace(); err != nil {
		t.Fatal(err)
	}
	task, err := rt.CreateTask(CreateTaskOptions{
		Goal:    "Learn from a failure",
		Workdir: "/tmp/project",
	})
	if err != nil {
		t.Fatal(err)
	}

	reflection, err := rt.AppendReflection(AppendReflectionOptions{
		TaskID:         task.TaskID,
		FailureMode:    "missing-validation",
		Evidence:       "validate accepted a dangling record",
		Lesson:         "keep reference checks close to append paths",
		RecommendedFix: "validate linked files before writing derived records",
		Scope:          "runtime validation changes",
	})
	if err != nil {
		t.Fatalf("AppendReflection() error = %v", err)
	}

	records := readJSONLLines[ReflectionNote](t, filepath.Join(root, ReflectionsManifestPath))
	if len(records) != 1 {
		t.Fatalf("reflection records = %d", len(records))
	}
	if records[0].ReflectionID != reflection.ReflectionID || records[0].LessonPath == "" {
		t.Fatalf("unexpected reflection record: %#v", records[0])
	}

	lessonPath := filepath.Join(root, filepath.FromSlash(reflection.LessonPath))
	data, err := os.ReadFile(lessonPath)
	if err != nil {
		t.Fatalf("lesson page missing: %v", err)
	}
	content := string(data)
	for _, want := range []string{reflection.ReflectionID, reflection.Lesson, reflection.RecommendedFix} {
		if !strings.Contains(content, want) {
			t.Fatalf("lesson page missing %q:\n%s", want, content)
		}
	}
}

func TestAppendPolicyCandidateWritesJSONAndMarkdownDetail(t *testing.T) {
	rt, root := fixedRuntime(t)
	if err := rt.InitWorkspace(); err != nil {
		t.Fatal(err)
	}
	task, err := rt.CreateTask(CreateTaskOptions{
		Goal:    "Support policy evidence refs",
		Workdir: "/tmp/project",
	})
	if err != nil {
		t.Fatal(err)
	}
	attempt, err := rt.AppendAttempt(AppendAttemptOptions{
		TaskID:  task.TaskID,
		Summary: "candidate baseline attempt",
		Status:  AttemptSucceeded,
	})
	if err != nil {
		t.Fatal(err)
	}
	judgment, err := rt.AppendJudgment(AppendJudgmentOptions{
		TaskID:     task.TaskID,
		AttemptID:  attempt.AttemptID,
		RubricID:   "rubric-v1",
		Score:      "pass",
		Rationale:  "baseline is stable",
		Confidence: "high",
		JudgeRole:  "judge",
	})
	if err != nil {
		t.Fatal(err)
	}
	reflection, err := rt.AppendReflection(AppendReflectionOptions{
		TaskID:         task.TaskID,
		FailureMode:    "manual-loop",
		Evidence:       "review still required hand inspection",
		Lesson:         "attach evidence links to candidate records",
		RecommendedFix: "store explicit refs to attempt and judgment artifacts",
		Scope:          "policy review",
	})
	if err != nil {
		t.Fatal(err)
	}

	candidate, err := rt.AppendPolicyCandidate(AppendPolicyCandidateOptions{
		ArtifactKind:  "skill",
		ArtifactPath:  ".harness/skills/candidate/retry-loop.md",
		ExpectedGain:  "reduce repeated manual retry prompting",
		SandboxResult: "local dry run shows fewer repeated fixes",
		GateStatus:    "candidate",
		EvidenceRefs: []string{
			"attempt:" + filepath.ToSlash(filepath.Join(attemptsRoot, task.TaskID, attempt.AttemptID+".json")),
			"judgment:" + filepath.ToSlash(filepath.Join(attemptsRoot, task.TaskID, judgmentsDirName, judgment.JudgmentID+".json")),
			"lesson:" + reflection.LessonPath,
		},
	})
	if err != nil {
		t.Fatalf("AppendPolicyCandidate() error = %v", err)
	}

	records := readJSONLLines[PolicyCandidate](t, filepath.Join(root, PoliciesManifestPath))
	if len(records) != 1 {
		t.Fatalf("policy records = %d", len(records))
	}
	if records[0].CandidateID != candidate.CandidateID || records[0].DetailPath == "" || len(records[0].EvidenceRefs) != 3 {
		t.Fatalf("unexpected policy record: %#v", records[0])
	}

	detailPath := filepath.Join(root, filepath.FromSlash(candidate.DetailPath))
	data, err := os.ReadFile(detailPath)
	if err != nil {
		t.Fatalf("detail page missing: %v", err)
	}
	content := string(data)
	for _, want := range []string{candidate.CandidateID, candidate.ChangedArtifact, candidate.ExpectedGain, "attempt:", "judgment:", "lesson:"} {
		if !strings.Contains(content, want) {
			t.Fatalf("detail page missing %q:\n%s", want, content)
		}
	}
}

func TestAppendPolicyReviewSnapshotWritesJSONAndMarkdown(t *testing.T) {
	rt, root := fixedRuntime(t)
	candidate := createPolicyCandidateWithEvidence(t, rt)

	snapshot, err := rt.AppendPolicyReviewSnapshot(AppendPolicyReviewSnapshotOptions{
		CandidateID: candidate.CandidateID,
		Reviewer:    "reviewer",
		Notes:       "freeze this candidate for gate input",
	})
	if err != nil {
		t.Fatalf("AppendPolicyReviewSnapshot() error = %v", err)
	}

	records := readJSONLLines[PolicyReviewSnapshot](t, filepath.Join(root, PolicyReviewsManifestPath))
	if len(records) != 1 {
		t.Fatalf("policy review records = %d", len(records))
	}
	if records[0].CandidateID != candidate.CandidateID || records[0].ChangedArtifact != candidate.ChangedArtifact {
		t.Fatalf("unexpected snapshot record: %#v", records[0])
	}
	if len(records[0].EvidenceRefs) != len(candidate.EvidenceRefs) {
		t.Fatalf("snapshot evidence refs = %d", len(records[0].EvidenceRefs))
	}

	pagePath := filepath.Join(root, filepath.FromSlash(snapshot.SnapshotPath))
	data, err := os.ReadFile(pagePath)
	if err != nil {
		t.Fatalf("snapshot page missing: %v", err)
	}
	content := string(data)
	for _, want := range []string{snapshot.SnapshotID, candidate.CandidateID, candidate.ExpectedGain, "freeze this candidate"} {
		if !strings.Contains(content, want) {
			t.Fatalf("snapshot page missing %q:\n%s", want, content)
		}
	}
}

func TestAppendPolicyGateDecisionWritesJSONAndMarkdown(t *testing.T) {
	rt, root := fixedRuntime(t)
	snapshot := createPolicyReviewSnapshot(t, rt)

	decision, err := rt.AppendPolicyGateDecision(AppendPolicyGateDecisionOptions{
		SnapshotID: snapshot.SnapshotID,
		Decision:   "promote",
		Rationale:  "frozen evidence meets the local gate",
		Decider:    "gate-reviewer",
	})
	if err != nil {
		t.Fatalf("AppendPolicyGateDecision() error = %v", err)
	}

	records := readJSONLLines[PolicyGateDecision](t, filepath.Join(root, PolicyDecisionsManifestPath))
	if len(records) != 1 {
		t.Fatalf("policy decision records = %d", len(records))
	}
	if records[0].SnapshotID != snapshot.SnapshotID || records[0].CandidateID != snapshot.CandidateID || records[0].Decision != "promote" {
		t.Fatalf("unexpected decision record: %#v", records[0])
	}

	pagePath := filepath.Join(root, filepath.FromSlash(decision.DecisionPath))
	data, err := os.ReadFile(pagePath)
	if err != nil {
		t.Fatalf("decision page missing: %v", err)
	}
	content := string(data)
	for _, want := range []string{decision.DecisionID, snapshot.SnapshotID, snapshot.CandidateID, "frozen evidence meets"} {
		if !strings.Contains(content, want) {
			t.Fatalf("decision page missing %q:\n%s", want, content)
		}
	}
}

func TestBuildContextPackWritesSelectedMemorySchemaAndSkills(t *testing.T) {
	rt, root := fixedRuntime(t)
	if err := rt.InitWorkspace(); err != nil {
		t.Fatal(err)
	}
	task, err := rt.CreateTask(CreateTaskOptions{
		Goal:        "Improve retry skill loading for actor runs",
		Workdir:     "/tmp/project",
		Constraints: []string{"load stable skills explicitly"},
		BackendRole: "actor",
	})
	if err != nil {
		t.Fatal(err)
	}
	writeWorkspaceFile(t, root, ".harness/wiki/runbooks/retry-runbook.md", "# Retry Runbook\n\nUse retry lessons carefully.\n")
	writeWorkspaceFile(t, root, ".harness/schema/actor.md", "# Actor\n\nActor protocol.\n")
	writeWorkspaceFile(t, root, ".harness/skills/stable/retry-skill.md", "# Retry Skill\n\nStable skill for retry loading.\n")
	writeWorkspaceFile(t, root, ".harness/skills/stable/unrelated.md", "# Database Skill\n\nNot relevant.\n")

	pack, err := rt.BuildContextPack(BuildContextPackOptions{TaskID: task.TaskID})
	if err != nil {
		t.Fatalf("BuildContextPack() error = %v", err)
	}

	if pack.Task.TaskID != task.TaskID || pack.ContextPackPath == "" {
		t.Fatalf("unexpected pack metadata: %#v", pack)
	}
	if !containsSourcePath(pack.Sources, ".harness/wiki/runbooks/retry-runbook.md") {
		t.Fatalf("pack sources missing retry runbook: %#v", pack.Sources)
	}
	if !containsSourcePath(pack.Sources, ".harness/schema/actor.md") {
		t.Fatalf("pack sources missing actor schema: %#v", pack.Sources)
	}
	if !containsSourcePath(pack.Sources, ".harness/skills/stable/retry-skill.md") {
		t.Fatalf("pack sources missing selected stable skill: %#v", pack.Sources)
	}
	if containsSourcePath(pack.Sources, ".harness/skills/stable/unrelated.md") {
		t.Fatalf("pack loaded unrelated stable skill: %#v", pack.Sources)
	}

	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(pack.ContextPackPath)))
	if err != nil {
		t.Fatalf("context pack file missing: %v", err)
	}
	if !strings.Contains(string(data), `"consumer_hint": "codex|claude|codeagent-wrapper"`) {
		t.Fatalf("context pack missing backend-neutral consumer hint:\n%s", string(data))
	}
	report := rt.Validate()
	if !report.OK {
		t.Fatalf("Validate() errors = %v", report.Errors)
	}
}

func TestBuildContextPackRejectsUnknownTask(t *testing.T) {
	rt, _ := fixedRuntime(t)
	if err := rt.InitWorkspace(); err != nil {
		t.Fatal(err)
	}

	_, err := rt.BuildContextPack(BuildContextPackOptions{TaskID: "task-missing"})
	if err == nil {
		t.Fatal("BuildContextPack() expected an error")
	}
	if !strings.Contains(err.Error(), "unknown task") {
		t.Fatalf("error = %v", err)
	}
}

func TestValidateRejectsContextPackWithMissingSource(t *testing.T) {
	rt, root := fixedRuntime(t)
	if err := rt.InitWorkspace(); err != nil {
		t.Fatal(err)
	}
	task, err := rt.CreateTask(CreateTaskOptions{Goal: "Validate context pack refs", Workdir: "/tmp/project"})
	if err != nil {
		t.Fatal(err)
	}
	packDir := filepath.Join(root, ".harness/state/context-packs")
	if err := os.MkdirAll(packDir, 0o755); err != nil {
		t.Fatal(err)
	}
	packJSON := `{
		"context_pack_id":"context-pack-1",
		"context_pack_path":".harness/state/context-packs/` + task.TaskID + `.json",
		"consumer_hint":"codex|claude|codeagent-wrapper",
		"task":{"task_id":"` + task.TaskID + `","goal":"Validate context pack refs","constraints":[],"workdir":"/tmp/project","backend_role":"","created_at":"2026-05-07T10:11:12Z"},
		"sources":[{"kind":"wiki","path":".harness/wiki/missing.md","summary":"missing","content":"stale"}],
		"prompt":"demo",
		"created_at":"2026-05-07T10:11:12Z"
	}`
	if err := os.WriteFile(filepath.Join(packDir, task.TaskID+".json"), []byte(packJSON), 0o644); err != nil {
		t.Fatal(err)
	}

	report := rt.Validate()
	if report.OK {
		t.Fatal("Validate() OK = true, want false")
	}
	joined := strings.Join(report.Errors, "\n")
	if !strings.Contains(joined, "context pack source does not exist") {
		t.Fatalf("validation errors missing context pack source failure:\n%s", joined)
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

func TestValidateRejectsDanglingJudgmentAndIncompleteReflection(t *testing.T) {
	rt, root := fixedRuntime(t)
	if err := rt.InitWorkspace(); err != nil {
		t.Fatal(err)
	}
	taskLine := `{"task_id":"task-1","goal":"demo","constraints":[],"workdir":"/tmp/project","backend_role":"actor","created_at":"2026-05-07T10:11:12Z"}`
	if err := os.WriteFile(filepath.Join(root, TasksManifestPath), []byte(taskLine+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	judgmentDir := filepath.Join(root, ".harness/raw/runs/task-1/judgments")
	if err := os.MkdirAll(judgmentDir, 0o755); err != nil {
		t.Fatal(err)
	}
	judgmentJSON := `{
		"judgment_id":"judgment-1",
		"task_id":"task-1",
		"attempt_id":"attempt-missing",
		"object_id":"attempt-mismatch",
		"rubric_id":"rubric-v1",
		"score":"fail",
		"rationale":"attempt file is missing",
		"confidence":"medium",
		"judge_role":"judge",
		"created_at":"2026-05-07T10:11:12Z"
	}`
	if err := os.WriteFile(filepath.Join(judgmentDir, "judgment-1.json"), []byte(judgmentJSON), 0o644); err != nil {
		t.Fatal(err)
	}
	reflectionLine := `{"reflection_id":"reflection-1","task_id":"task-missing","failure_mode":"bad-link","lesson":"keep links valid","recommended_fix":"rewrite record","scope":"runtime","created_at":"2026-05-07T10:11:12Z"}`
	if err := os.WriteFile(filepath.Join(root, ReflectionsManifestPath), []byte(reflectionLine+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	report := rt.Validate()
	if report.OK {
		t.Fatal("Validate() OK = true, want false")
	}

	joined := strings.Join(report.Errors, "\n")
	for _, want := range []string{
		"references unknown attempt attempt-missing for task task-1",
		"object_id attempt-mismatch must match attempt_id attempt-missing",
		"missing required field(s): evidence, lesson_path",
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("validation errors missing %q:\n%s", want, joined)
		}
	}
}

func TestValidateRejectsIncompletePolicyCandidate(t *testing.T) {
	rt, root := fixedRuntime(t)
	if err := rt.InitWorkspace(); err != nil {
		t.Fatal(err)
	}

	lines := strings.Join([]string{
		`{"candidate_id":"policy-1","changed_artifact":"skill:.harness/skills/candidate/retry-loop.md","expected_gain":"reduce retries","sandbox_result":"baseline pending","gate_status":"candidate","created_at":"2026-05-07T10:11:12Z"}`,
		`{"candidate_id":"policy-2","changed_artifact":"skill:../outside.md","expected_gain":"","sandbox_result":"no baseline","gate_status":"pending","evidence_refs":[{"kind":"attempt","path":"../outside.json"}],"detail_path":".harness/archive/policies/policy-2.md","created_at":"2026-05-07T10:11:12Z"}`,
	}, "\n") + "\n"
	if err := os.WriteFile(filepath.Join(root, PoliciesManifestPath), []byte(lines), 0o644); err != nil {
		t.Fatal(err)
	}

	report := rt.Validate()
	if report.OK {
		t.Fatal("Validate() OK = true, want false")
	}

	joined := strings.Join(report.Errors, "\n")
	for _, want := range []string{
		"missing required field(s): evidence_refs, detail_path",
		"expected_gain is required",
		`changed_artifact path "../outside.md": must stay inside the repo`,
		`evidence_refs[0]: path "../outside.json": must stay inside the repo`,
		"gate_status must be one of candidate, promoted, rejected, rolled_back",
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("validation errors missing %q:\n%s", want, joined)
		}
	}
}

func TestValidateRejectsInvalidPolicyReviewSnapshot(t *testing.T) {
	rt, root := fixedRuntime(t)
	candidate := createPolicyCandidateWithEvidence(t, rt)

	lines := strings.Join([]string{
		`{"snapshot_id":"snapshot-1","candidate_id":"missing-candidate","changed_artifact":"skill:.harness/skills/candidate/retry-loop.md","expected_gain":"reduce retries","sandbox_result":"baseline pending","gate_status":"candidate","evidence_refs":[{"kind":"doc","path":".harness/wiki/runbooks/local-harness-cli.md"}],"reviewer":"reviewer","notes":"manual review","snapshot_path":".harness/archive/policies/reviews/snapshot-1.md","created_at":"2026-05-07T10:11:12Z"}`,
		`{"snapshot_id":"snapshot-2","candidate_id":"` + candidate.CandidateID + `","changed_artifact":"skill:.harness/skills/candidate/other.md","expected_gain":"wrong gain","sandbox_result":"` + candidate.SandboxResult + `","gate_status":"candidate","evidence_refs":[{"kind":"attempt","path":".harness/raw/runs/missing/attempt.json"}],"reviewer":"reviewer","notes":"manual review","snapshot_path":".harness/archive/policies/reviews/snapshot-2.md","created_at":"2026-05-07T10:11:12Z"}`,
	}, "\n") + "\n"
	if err := os.WriteFile(filepath.Join(root, PolicyReviewsManifestPath), []byte(lines), 0o644); err != nil {
		t.Fatal(err)
	}

	report := rt.Validate()
	if report.OK {
		t.Fatal("Validate() OK = true, want false")
	}

	joined := strings.Join(report.Errors, "\n")
	for _, want := range []string{
		"references unknown policy candidate missing-candidate",
		"changed_artifact does not match referenced candidate",
		"expected_gain does not match referenced candidate",
		"evidence_refs do not match referenced candidate",
		"snapshot page missing at .harness/archive/policies/reviews/snapshot-2.md",
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("validation errors missing %q:\n%s", want, joined)
		}
	}
}

func TestValidateRejectsInvalidPolicyGateDecision(t *testing.T) {
	rt, root := fixedRuntime(t)
	snapshot := createPolicyReviewSnapshot(t, rt)

	lines := strings.Join([]string{
		`{"decision_id":"decision-1","snapshot_id":"missing-snapshot","candidate_id":"` + snapshot.CandidateID + `","decision":"maybe","rationale":"unclear","decider":"gate","decision_path":".harness/archive/policies/decisions/decision-1.md","created_at":"2026-05-07T10:11:12Z"}`,
		`{"decision_id":"decision-2","snapshot_id":"` + snapshot.SnapshotID + `","candidate_id":"different-candidate","decision":"reject","rationale":"review found risk","decider":"gate","decision_path":".harness/archive/policies/decisions/decision-2.md","created_at":"2026-05-07T10:11:12Z"}`,
	}, "\n") + "\n"
	if err := os.WriteFile(filepath.Join(root, PolicyDecisionsManifestPath), []byte(lines), 0o644); err != nil {
		t.Fatal(err)
	}

	report := rt.Validate()
	if report.OK {
		t.Fatal("Validate() OK = true, want false")
	}

	joined := strings.Join(report.Errors, "\n")
	for _, want := range []string{
		"decision must be one of no_op, promote, reject",
		"references unknown policy review snapshot missing-snapshot",
		"candidate_id does not match referenced snapshot",
		"decision page missing at .harness/archive/policies/decisions/decision-2.md",
	} {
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
	attempt := readAttempts(t, rt.Root, task.TaskID)[0]
	judgment, err := rt.AppendJudgment(AppendJudgmentOptions{
		TaskID:     task.TaskID,
		AttemptID:  attempt.AttemptID,
		RubricID:   "rubric-v1",
		Score:      "pass",
		Rationale:  "green checks",
		Confidence: "high",
		JudgeRole:  "judge",
	})
	if err != nil {
		t.Fatal(err)
	}
	reflection, err := rt.AppendReflection(AppendReflectionOptions{
		TaskID:         task.TaskID,
		FailureMode:    "regression-gap",
		Evidence:       "judge found a gap before release",
		Lesson:         "capture lessons as part of validation",
		RecommendedFix: "write both JSON and markdown records",
		Scope:          "local harness runtime",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rt.AppendPolicyCandidate(AppendPolicyCandidateOptions{
		ArtifactKind:  "workflow",
		ArtifactPath:  ".harness/wiki/runbooks/local-harness-cli.md",
		ExpectedGain:  "make candidate workflow reviewable before promotion",
		SandboxResult: "record-only slice validates and diff remains readable",
		GateStatus:    "candidate",
		EvidenceRefs: []string{
			"attempt:" + filepath.ToSlash(filepath.Join(attemptsRoot, task.TaskID, attempt.AttemptID+".json")),
			"judgment:" + filepath.ToSlash(filepath.Join(attemptsRoot, task.TaskID, judgmentsDirName, judgment.JudgmentID+".json")),
			"lesson:" + reflection.LessonPath,
		},
	}); err != nil {
		t.Fatal(err)
	}
	candidate := readJSONLLines[PolicyCandidate](t, filepath.Join(rt.Root, PoliciesManifestPath))[0]
	snapshot, err := rt.AppendPolicyReviewSnapshot(AppendPolicyReviewSnapshotOptions{
		CandidateID: candidate.CandidateID,
		Reviewer:    "runtime-reviewer",
		Notes:       "freeze policy candidate before gate",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rt.AppendPolicyGateDecision(AppendPolicyGateDecisionOptions{
		SnapshotID: snapshot.SnapshotID,
		Decision:   "no_op",
		Rationale:  "record-only validation path keeps candidate unchanged",
		Decider:    "runtime-gate",
	}); err != nil {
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

func readAttempts(t *testing.T, root, taskID string) []AttemptRecord {
	t.Helper()

	dir := filepath.Join(root, ".harness/raw/runs", taskID)
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var out []AttemptRecord
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		var attempt AttemptRecord
		if err := json.Unmarshal(data, &attempt); err != nil {
			t.Fatal(err)
		}
		out = append(out, attempt)
	}
	return out
}

func writeWorkspaceFile(t *testing.T, root, rel, content string) {
	t.Helper()

	path := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func containsSourcePath(sources []ContextSource, path string) bool {
	for _, source := range sources {
		if source.Path == path {
			return true
		}
	}
	return false
}

func createPolicyCandidateWithEvidence(t *testing.T, rt *Runtime) PolicyCandidate {
	t.Helper()

	if err := rt.InitWorkspace(); err != nil {
		t.Fatal(err)
	}
	task, err := rt.CreateTask(CreateTaskOptions{
		Goal:    "Create policy review inputs",
		Workdir: "/tmp/project",
	})
	if err != nil {
		t.Fatal(err)
	}
	attempt, err := rt.AppendAttempt(AppendAttemptOptions{
		TaskID:  task.TaskID,
		Summary: "candidate baseline attempt",
		Status:  AttemptSucceeded,
	})
	if err != nil {
		t.Fatal(err)
	}
	judgment, err := rt.AppendJudgment(AppendJudgmentOptions{
		TaskID:     task.TaskID,
		AttemptID:  attempt.AttemptID,
		RubricID:   "rubric-v1",
		Score:      "pass",
		Rationale:  "baseline is stable",
		Confidence: "high",
		JudgeRole:  "judge",
	})
	if err != nil {
		t.Fatal(err)
	}
	reflection, err := rt.AppendReflection(AppendReflectionOptions{
		TaskID:         task.TaskID,
		FailureMode:    "manual-loop",
		Evidence:       "review still required hand inspection",
		Lesson:         "attach evidence links to candidate records",
		RecommendedFix: "store explicit refs to attempt and judgment artifacts",
		Scope:          "policy review",
	})
	if err != nil {
		t.Fatal(err)
	}
	candidate, err := rt.AppendPolicyCandidate(AppendPolicyCandidateOptions{
		ArtifactKind:  "skill",
		ArtifactPath:  ".harness/skills/candidate/retry-loop.md",
		ExpectedGain:  "reduce repeated manual retry prompting",
		SandboxResult: "local dry run shows fewer repeated fixes",
		GateStatus:    "candidate",
		EvidenceRefs: []string{
			"attempt:" + filepath.ToSlash(filepath.Join(attemptsRoot, task.TaskID, attempt.AttemptID+".json")),
			"judgment:" + filepath.ToSlash(filepath.Join(attemptsRoot, task.TaskID, judgmentsDirName, judgment.JudgmentID+".json")),
			"lesson:" + reflection.LessonPath,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return candidate
}

func createPolicyReviewSnapshot(t *testing.T, rt *Runtime) PolicyReviewSnapshot {
	t.Helper()

	candidate := createPolicyCandidateWithEvidence(t, rt)
	snapshot, err := rt.AppendPolicyReviewSnapshot(AppendPolicyReviewSnapshotOptions{
		CandidateID: candidate.CandidateID,
		Reviewer:    "reviewer",
		Notes:       "freeze this candidate for gate input",
	})
	if err != nil {
		t.Fatal(err)
	}
	return snapshot
}
