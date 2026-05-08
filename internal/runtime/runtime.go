package runtime

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

const (
	// WorkspaceDir 是本地 Harness runtime 的根目录。这里是运行时工件的边界：
	// 生产代码只能管理 .harness，不应该读写 Trellis 的任务或会话状态。
	WorkspaceDir = ".harness"

	// TasksManifestPath is the append-only task manifest used by the MVP slice.
	TasksManifestPath = ".harness/state/manifests/tasks.jsonl"
	// ReflectionsManifestPath 保存结构化反思记录，保持 append-only 方便后续做 lesson 演化审计。
	ReflectionsManifestPath = ".harness/state/manifests/reflections.jsonl"
	// PoliciesManifestPath 保存策略候选的结构化记录，供后续 gate/leaderboard 自动化消费。
	PoliciesManifestPath = ".harness/state/manifests/policies.jsonl"
	// PolicyReviewsManifestPath 保存策略评审快照，冻结后续 gate 可消费的输入。
	PolicyReviewsManifestPath = ".harness/state/manifests/policy_reviews.jsonl"
	// PolicyDecisionsManifestPath 保存 gate 决策记录；决策只记录结论，不执行 promotion。
	PolicyDecisionsManifestPath = ".harness/state/manifests/policy_decisions.jsonl"

	attemptsRoot        = ".harness/raw/runs"
	contextPacksRoot    = ".harness/state/context-packs"
	judgmentsDirName    = "judgments"
	lessonsRoot         = ".harness/wiki/lessons"
	policiesRoot        = ".harness/archive/policies"
	policyReviewsRoot   = ".harness/archive/policies/reviews"
	policyDecisionsRoot = ".harness/archive/policies/decisions"
)

const (
	// AttemptSucceeded means the run produced an accepted result.
	AttemptSucceeded = "succeeded"
	// AttemptFailed means the run completed with a known failure.
	AttemptFailed = "failed"
	// AttemptBlocked means the run could not proceed because an external input is missing.
	AttemptBlocked = "blocked"
	// AttemptRunning means the run has started but no final result has been recorded.
	AttemptRunning = "running"
)

// RequiredDirectories 列出运行时认为必须存在的目录。
// 保持显式列表看起来有点啰嗦，但它让 validate 的输出稳定、可审计，
// 也避免未来目录协议被隐式散落在多个函数里。
var RequiredDirectories = []string{
	".harness",
	".harness/archive",
	".harness/archive/policies",
	".harness/archive/policies/decisions",
	".harness/archive/policies/reviews",
	".harness/archive/rollouts",
	".harness/raw",
	".harness/raw/errors",
	".harness/raw/refs",
	".harness/raw/runs",
	".harness/schema",
	".harness/skills",
	".harness/skills/candidate",
	".harness/skills/stable",
	".harness/wiki",
	".harness/wiki/concepts",
	".harness/wiki/contracts",
	".harness/wiki/decisions",
	".harness/wiki/incidents",
	".harness/wiki/lessons",
	".harness/wiki/metrics",
	".harness/wiki/roadmap",
	".harness/wiki/rubrics",
	".harness/wiki/runbooks",
	".harness/state",
	".harness/state/context-packs",
	".harness/state/manifests",
	".harness/state/queue",
	".harness/state/sessions",
}

var allowedAttemptStatuses = map[string]bool{
	AttemptSucceeded: true,
	AttemptFailed:    true,
	AttemptBlocked:   true,
	AttemptRunning:   true,
}

var allowedPolicyGateStatuses = map[string]bool{
	"candidate":   true,
	"rejected":    true,
	"promoted":    true,
	"rolled_back": true,
}

var allowedPolicyDecisions = map[string]bool{
	"no_op":   true,
	"promote": true,
	"reject":  true,
}

var allowedPolicyArtifactKinds = map[string]bool{
	"prompt":   true,
	"skill":    true,
	"workflow": true,
	"routing":  true,
	"schema":   true,
}

var allowedEvidenceKinds = map[string]bool{
	"attempt":    true,
	"judgment":   true,
	"reflection": true,
	"lesson":     true,
	"doc":        true,
}

// Runtime performs local Harness workspace operations under Root.
type Runtime struct {
	Root string
	Now  func() time.Time
}

// CreateTaskOptions contains user input for creating a TaskSpec.
type CreateTaskOptions struct {
	Goal        string
	Workdir     string
	Constraints []string
	BackendRole string
}

// AppendAttemptOptions contains user input for appending an AttemptRecord.
type AppendAttemptOptions struct {
	TaskID  string
	Summary string
	Status  string
}

// AppendJudgmentOptions contains user input for appending a JudgmentRecord.
type AppendJudgmentOptions struct {
	TaskID     string
	AttemptID  string
	RubricID   string
	Score      string
	Rationale  string
	Confidence string
	JudgeRole  string
}

// AppendReflectionOptions contains user input for appending a ReflectionNote.
type AppendReflectionOptions struct {
	TaskID         string
	FailureMode    string
	Evidence       string
	Lesson         string
	RecommendedFix string
	Scope          string
}

// AppendPolicyCandidateOptions contains user input for appending a PolicyCandidate.
type AppendPolicyCandidateOptions struct {
	ArtifactKind  string
	ArtifactPath  string
	ExpectedGain  string
	SandboxResult string
	GateStatus    string
	EvidenceRefs  []string
}

// AppendPolicyReviewSnapshotOptions contains user input for freezing a candidate review.
type AppendPolicyReviewSnapshotOptions struct {
	CandidateID string
	Reviewer    string
	Notes       string
}

// AppendPolicyGateDecisionOptions contains user input for recording a gate decision.
type AppendPolicyGateDecisionOptions struct {
	SnapshotID string
	Decision   string
	Rationale  string
	Decider    string
}

// BuildContextPackOptions contains the input for generating backend prompt context.
type BuildContextPackOptions struct {
	TaskID string
}

// TaskSpec is the machine-readable task input contract persisted in tasks.jsonl.
type TaskSpec struct {
	TaskID      string    `json:"task_id"`
	Goal        string    `json:"goal"`
	Constraints []string  `json:"constraints"`
	Workdir     string    `json:"workdir"`
	BackendRole string    `json:"backend_role"`
	CreatedAt   time.Time `json:"created_at"`
}

// AttemptRecord is the immutable execution artifact persisted under raw/runs.
type AttemptRecord struct {
	AttemptID    string        `json:"attempt_id"`
	TaskID       string        `json:"task_id"`
	Status       string        `json:"status"`
	Inputs       []RecordRef   `json:"inputs"`
	Outputs      AttemptOutput `json:"outputs"`
	FilesChanged []string      `json:"files_changed"`
	Tests        []TestResult  `json:"tests"`
	Cost         ResourceCost  `json:"cost"`
	Latency      Latency       `json:"latency"`
	CreatedAt    time.Time     `json:"created_at"`
}

// JudgmentRecord stores a machine-readable evaluation for one attempt artifact.
// 这里显式保留 task_id/attempt_id，而不是只留 object_id，
// 因为后续 validate 需要直接检查目录、attempt 文件和 judgment 之间的引用关系。
type JudgmentRecord struct {
	JudgmentID string    `json:"judgment_id"`
	TaskID     string    `json:"task_id"`
	AttemptID  string    `json:"attempt_id"`
	ObjectID   string    `json:"object_id"`
	RubricID   string    `json:"rubric_id"`
	Score      string    `json:"score"`
	Rationale  string    `json:"rationale"`
	Confidence string    `json:"confidence"`
	JudgeRole  string    `json:"judge_role"`
	CreatedAt  time.Time `json:"created_at"`
}

// ReflectionNote stores a portable lesson plus the paired markdown lesson page.
type ReflectionNote struct {
	ReflectionID   string    `json:"reflection_id"`
	TaskID         string    `json:"task_id"`
	FailureMode    string    `json:"failure_mode"`
	Evidence       string    `json:"evidence"`
	Lesson         string    `json:"lesson"`
	RecommendedFix string    `json:"recommended_fix"`
	Scope          string    `json:"scope"`
	LessonPath     string    `json:"lesson_path"`
	CreatedAt      time.Time `json:"created_at"`
}

// PolicyCandidate stores one slow-loop strategy candidate plus its review page.
// 这里继续沿用 “结构化 JSONL + 人类可读 Markdown” 的双写模式，
// 因为候选策略后续既要被程序筛选，也要被开发者直接审阅和回滚。
type PolicyCandidate struct {
	CandidateID     string        `json:"candidate_id"`
	ChangedArtifact string        `json:"changed_artifact"`
	ExpectedGain    string        `json:"expected_gain"`
	SandboxResult   string        `json:"sandbox_result"`
	GateStatus      string        `json:"gate_status"`
	EvidenceRefs    []EvidenceRef `json:"evidence_refs"`
	DetailPath      string        `json:"detail_path"`
	CreatedAt       time.Time     `json:"created_at"`
}

// EvidenceRef names a review input that justifies a policy candidate.
// 这里故意只保留 kind/path 两个字段，让协议先稳定下来；
// 以后如果需要 score、excerpt、line refs，再在这个最小边界上扩展。
type EvidenceRef struct {
	Kind string `json:"kind"`
	Path string `json:"path"`
}

// PolicyReviewSnapshot freezes the review inputs for one PolicyCandidate.
// 快照复制 candidate 字段，而不是只保存 candidate_id，是为了让 gate
// 后续读取的是当时的评审输入，不会被 live manifest 的后续编辑悄悄改变。
type PolicyReviewSnapshot struct {
	SnapshotID      string        `json:"snapshot_id"`
	CandidateID     string        `json:"candidate_id"`
	ChangedArtifact string        `json:"changed_artifact"`
	ExpectedGain    string        `json:"expected_gain"`
	SandboxResult   string        `json:"sandbox_result"`
	GateStatus      string        `json:"gate_status"`
	EvidenceRefs    []EvidenceRef `json:"evidence_refs"`
	Reviewer        string        `json:"reviewer"`
	Notes           string        `json:"notes"`
	SnapshotPath    string        `json:"snapshot_path"`
	CreatedAt       time.Time     `json:"created_at"`
}

// PolicyGateDecision records the gate result for one frozen review snapshot.
// 决策记录只引用 snapshot，不直接修改 candidate/stable 文件；这样 promotion
// 可以在后续独立命令中显式执行，并且每一步都有可审计的输入和结论。
type PolicyGateDecision struct {
	DecisionID   string    `json:"decision_id"`
	SnapshotID   string    `json:"snapshot_id"`
	CandidateID  string    `json:"candidate_id"`
	Decision     string    `json:"decision"`
	Rationale    string    `json:"rationale"`
	Decider      string    `json:"decider"`
	DecisionPath string    `json:"decision_path"`
	CreatedAt    time.Time `json:"created_at"`
}

// ContextPack is the explicit prompt/context bundle handed to future backends.
// Stable skills are inert unless they appear in Sources with kind "skill".
type ContextPack struct {
	ContextPackID   string          `json:"context_pack_id"`
	ContextPackPath string          `json:"context_pack_path"`
	ConsumerHint    string          `json:"consumer_hint"`
	Task            TaskSpec        `json:"task"`
	Sources         []ContextSource `json:"sources"`
	Prompt          string          `json:"prompt"`
	CreatedAt       time.Time       `json:"created_at"`
}

// ContextSource records one local file loaded into a context pack.
type ContextSource struct {
	Kind    string `json:"kind"`
	Path    string `json:"path"`
	Summary string `json:"summary"`
	Content string `json:"content"`
}

// RecordRef names an input material used by an attempt.
type RecordRef struct {
	Path    string `json:"path"`
	Summary string `json:"summary,omitempty"`
}

// AttemptOutput summarizes artifacts produced by an attempt.
type AttemptOutput struct {
	Summary   string   `json:"summary"`
	Artifacts []string `json:"artifacts"`
}

// TestResult records a check, test, or manual validation result.
type TestResult struct {
	Name   string `json:"name"`
	Status string `json:"status"`
	Output string `json:"output,omitempty"`
}

// ResourceCost stores optional token, money, or compute usage.
type ResourceCost struct {
	Tokens int64   `json:"tokens"`
	USD    float64 `json:"usd"`
}

// Latency stores end-to-end timing in milliseconds for reviewable JSON.
type Latency struct {
	Milliseconds int64 `json:"milliseconds"`
}

// ValidationReport is returned by validate and used by the CLI for exit codes.
type ValidationReport struct {
	OK     bool
	Errors []string
}

// New returns a Runtime rooted at root. Empty root means the current directory.
func New(root string) *Runtime {
	if root == "" {
		root = "."
	}
	return &Runtime{
		Root: root,
		Now:  func() time.Time { return time.Now().UTC() },
	}
}

// InitWorkspace creates the local Harness workspace directories and task
// manifest. 已存在的目录会被复用，这让命令可以安全重复执行。
func (r *Runtime) InitWorkspace() error {
	for _, rel := range RequiredDirectories {
		if err := os.MkdirAll(r.path(rel), 0o755); err != nil {
			return fmt.Errorf("create %s: %w", rel, err)
		}
	}

	manifest := r.path(TasksManifestPath)
	file, err := os.OpenFile(manifest, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("create task manifest %s: %w", TasksManifestPath, err)
	}
	if err := file.Close(); err != nil {
		return err
	}

	reflections, err := os.OpenFile(r.path(ReflectionsManifestPath), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("create reflection manifest %s: %w", ReflectionsManifestPath, err)
	}
	if err := reflections.Close(); err != nil {
		return err
	}

	policies, err := os.OpenFile(r.path(PoliciesManifestPath), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("create policy manifest %s: %w", PoliciesManifestPath, err)
	}
	if err := policies.Close(); err != nil {
		return err
	}

	reviews, err := os.OpenFile(r.path(PolicyReviewsManifestPath), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("create policy review manifest %s: %w", PolicyReviewsManifestPath, err)
	}
	if err := reviews.Close(); err != nil {
		return err
	}

	decisions, err := os.OpenFile(r.path(PolicyDecisionsManifestPath), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("create policy decision manifest %s: %w", PolicyDecisionsManifestPath, err)
	}
	return decisions.Close()
}

// CreateTask appends a TaskSpec to the task manifest and returns the persisted
// record. The manifest is append-only so git history remains easy to audit.
func (r *Runtime) CreateTask(opts CreateTaskOptions) (TaskSpec, error) {
	if err := r.InitWorkspace(); err != nil {
		return TaskSpec{}, err
	}

	goal := strings.TrimSpace(opts.Goal)
	workdir := strings.TrimSpace(opts.Workdir)
	if goal == "" {
		return TaskSpec{}, errors.New("goal is required")
	}
	if workdir == "" {
		return TaskSpec{}, errors.New("workdir is required")
	}

	createdAt := r.Now().UTC()
	task := TaskSpec{
		TaskID:      makeID("task", createdAt, goal),
		Goal:        goal,
		Constraints: cleanStrings(opts.Constraints),
		Workdir:     workdir,
		BackendRole: strings.TrimSpace(opts.BackendRole),
		CreatedAt:   createdAt,
	}
	if err := validateTask(task); err != nil {
		return TaskSpec{}, err
	}
	if exists, err := r.taskExists(task.TaskID); err != nil {
		return TaskSpec{}, err
	} else if exists {
		return TaskSpec{}, fmt.Errorf("task %s already exists", task.TaskID)
	}

	if err := appendJSONLine(r.path(TasksManifestPath), task); err != nil {
		return TaskSpec{}, err
	}
	return task, nil
}

// AppendAttempt writes one immutable AttemptRecord for an existing task.
func (r *Runtime) AppendAttempt(opts AppendAttemptOptions) (AttemptRecord, error) {
	if err := r.InitWorkspace(); err != nil {
		return AttemptRecord{}, err
	}

	taskID := strings.TrimSpace(opts.TaskID)
	if taskID == "" {
		return AttemptRecord{}, errors.New("task is required")
	}
	exists, err := r.taskExists(taskID)
	if err != nil {
		return AttemptRecord{}, err
	}
	if !exists {
		return AttemptRecord{}, fmt.Errorf("unknown task %s", taskID)
	}

	status := strings.TrimSpace(opts.Status)
	summary := strings.TrimSpace(opts.Summary)
	createdAt := r.Now().UTC()
	attempt := AttemptRecord{
		AttemptID: makeID("attempt", createdAt, status),
		TaskID:    taskID,
		Status:    status,
		Inputs:    []RecordRef{},
		Outputs: AttemptOutput{
			Summary:   summary,
			Artifacts: []string{},
		},
		FilesChanged: []string{},
		Tests:        []TestResult{},
		Cost:         ResourceCost{},
		Latency:      Latency{},
		CreatedAt:    createdAt,
	}
	if err := validateAttempt(attempt); err != nil {
		return AttemptRecord{}, err
	}

	dir := r.path(filepath.Join(attemptsRoot, taskID))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return AttemptRecord{}, fmt.Errorf("create attempt directory: %w", err)
	}

	// 同一秒内可能多次追加 attempt。记录本身仍是不可变文件，但 ID 需要
	// 在目录内找到一个未占用的后缀，避免因为时间戳粒度导致正常追加失败。
	attemptID, path := nextAttemptPath(dir, attempt.AttemptID)
	attempt.AttemptID = attemptID
	if err := writeJSONFileExclusive(path, attempt); err != nil {
		return AttemptRecord{}, err
	}
	return attempt, nil
}

// AppendJudgment writes one immutable JudgmentRecord for an existing attempt.
func (r *Runtime) AppendJudgment(opts AppendJudgmentOptions) (JudgmentRecord, error) {
	if err := r.InitWorkspace(); err != nil {
		return JudgmentRecord{}, err
	}

	taskID := strings.TrimSpace(opts.TaskID)
	attemptID := strings.TrimSpace(opts.AttemptID)
	if taskID == "" {
		return JudgmentRecord{}, errors.New("task is required")
	}
	if attemptID == "" {
		return JudgmentRecord{}, errors.New("attempt is required")
	}
	if exists, err := r.taskExists(taskID); err != nil {
		return JudgmentRecord{}, err
	} else if !exists {
		return JudgmentRecord{}, fmt.Errorf("unknown task %s", taskID)
	}
	if exists, err := r.attemptExists(taskID, attemptID); err != nil {
		return JudgmentRecord{}, err
	} else if !exists {
		return JudgmentRecord{}, fmt.Errorf("unknown attempt %s for task %s", attemptID, taskID)
	}

	createdAt := r.Now().UTC()
	judgment := JudgmentRecord{
		JudgmentID: makeID("judgment", createdAt, opts.RubricID),
		TaskID:     taskID,
		AttemptID:  attemptID,
		ObjectID:   attemptID,
		RubricID:   strings.TrimSpace(opts.RubricID),
		Score:      strings.TrimSpace(opts.Score),
		Rationale:  strings.TrimSpace(opts.Rationale),
		Confidence: strings.TrimSpace(opts.Confidence),
		JudgeRole:  strings.TrimSpace(opts.JudgeRole),
		CreatedAt:  createdAt,
	}
	if err := validateJudgment(judgment); err != nil {
		return JudgmentRecord{}, err
	}

	dir := r.path(filepath.Join(attemptsRoot, taskID, judgmentsDirName))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return JudgmentRecord{}, fmt.Errorf("create judgment directory: %w", err)
	}

	judgmentID, path := nextRecordPath(dir, judgment.JudgmentID)
	judgment.JudgmentID = judgmentID
	if err := writeJSONFileExclusive(path, judgment); err != nil {
		return JudgmentRecord{}, err
	}
	return judgment, nil
}

// AppendReflection appends a structured reflection note and a paired markdown lesson page.
func (r *Runtime) AppendReflection(opts AppendReflectionOptions) (ReflectionNote, error) {
	if err := r.InitWorkspace(); err != nil {
		return ReflectionNote{}, err
	}

	taskID := strings.TrimSpace(opts.TaskID)
	if taskID == "" {
		return ReflectionNote{}, errors.New("task is required")
	}
	if exists, err := r.taskExists(taskID); err != nil {
		return ReflectionNote{}, err
	} else if !exists {
		return ReflectionNote{}, fmt.Errorf("unknown task %s", taskID)
	}

	createdAt := r.Now().UTC()
	reflection := ReflectionNote{
		ReflectionID:   makeID("reflection", createdAt, opts.FailureMode),
		TaskID:         taskID,
		FailureMode:    strings.TrimSpace(opts.FailureMode),
		Evidence:       strings.TrimSpace(opts.Evidence),
		Lesson:         strings.TrimSpace(opts.Lesson),
		RecommendedFix: strings.TrimSpace(opts.RecommendedFix),
		Scope:          strings.TrimSpace(opts.Scope),
		CreatedAt:      createdAt,
	}
	reflection.LessonPath = filepath.ToSlash(filepath.Join(lessonsRoot, reflection.ReflectionID+".md"))
	if err := validateReflection(reflection); err != nil {
		return ReflectionNote{}, err
	}

	lessonPath := r.path(reflection.LessonPath)
	if fileExists(lessonPath) {
		return ReflectionNote{}, fmt.Errorf("lesson page already exists for reflection %s", reflection.ReflectionID)
	}
	if err := os.WriteFile(lessonPath, []byte(renderLessonMarkdown(reflection)), 0o644); err != nil {
		return ReflectionNote{}, fmt.Errorf("write lesson page: %w", err)
	}
	if err := appendJSONLine(r.path(ReflectionsManifestPath), reflection); err != nil {
		_ = os.Remove(lessonPath)
		return ReflectionNote{}, err
	}
	return reflection, nil
}

// AppendPolicyCandidate appends a structured policy candidate and a paired markdown detail page.
func (r *Runtime) AppendPolicyCandidate(opts AppendPolicyCandidateOptions) (PolicyCandidate, error) {
	if err := r.InitWorkspace(); err != nil {
		return PolicyCandidate{}, err
	}

	artifactKind := strings.TrimSpace(opts.ArtifactKind)
	artifactPath := normalizeRepoRelativePath(opts.ArtifactPath)
	gateStatus := strings.TrimSpace(opts.GateStatus)
	if gateStatus == "" {
		gateStatus = "candidate"
	}

	createdAt := r.Now().UTC()
	candidate := PolicyCandidate{
		CandidateID:     makeID("policy", createdAt, artifactKind+" "+artifactPath),
		ChangedArtifact: joinChangedArtifact(artifactKind, artifactPath),
		ExpectedGain:    strings.TrimSpace(opts.ExpectedGain),
		SandboxResult:   strings.TrimSpace(opts.SandboxResult),
		GateStatus:      gateStatus,
		CreatedAt:       createdAt,
	}
	evidenceRefs, err := parseEvidenceRefs(opts.EvidenceRefs)
	if err != nil {
		return PolicyCandidate{}, err
	}
	candidate.EvidenceRefs = evidenceRefs
	candidate.DetailPath = filepath.ToSlash(filepath.Join(policiesRoot, candidate.CandidateID+".md"))
	if err := validatePolicyCandidate(candidate); err != nil {
		return PolicyCandidate{}, err
	}
	if errs := r.validateEvidenceTargets(candidate.EvidenceRefs); len(errs) > 0 {
		return PolicyCandidate{}, errors.New(strings.Join(errs, "; "))
	}

	detailPath := r.path(candidate.DetailPath)
	if fileExists(detailPath) {
		return PolicyCandidate{}, fmt.Errorf("detail page already exists for candidate %s", candidate.CandidateID)
	}
	if err := os.WriteFile(detailPath, []byte(renderPolicyCandidateMarkdown(candidate)), 0o644); err != nil {
		return PolicyCandidate{}, fmt.Errorf("write policy detail page: %w", err)
	}
	if err := appendJSONLine(r.path(PoliciesManifestPath), candidate); err != nil {
		_ = os.Remove(detailPath)
		return PolicyCandidate{}, err
	}
	return candidate, nil
}

// AppendPolicyReviewSnapshot freezes the current review input for an existing candidate.
func (r *Runtime) AppendPolicyReviewSnapshot(opts AppendPolicyReviewSnapshotOptions) (PolicyReviewSnapshot, error) {
	if err := r.InitWorkspace(); err != nil {
		return PolicyReviewSnapshot{}, err
	}

	candidateID := strings.TrimSpace(opts.CandidateID)
	if candidateID == "" {
		return PolicyReviewSnapshot{}, errors.New("candidate is required")
	}
	candidate, err := r.findPolicyCandidate(candidateID)
	if err != nil {
		return PolicyReviewSnapshot{}, err
	}
	if errs := r.validateEvidenceTargets(candidate.EvidenceRefs); len(errs) > 0 {
		return PolicyReviewSnapshot{}, errors.New(strings.Join(errs, "; "))
	}

	createdAt := r.Now().UTC()
	snapshot := PolicyReviewSnapshot{
		SnapshotID:      makeID("policy-review", createdAt, candidate.CandidateID),
		CandidateID:     candidate.CandidateID,
		ChangedArtifact: candidate.ChangedArtifact,
		ExpectedGain:    candidate.ExpectedGain,
		SandboxResult:   candidate.SandboxResult,
		GateStatus:      candidate.GateStatus,
		EvidenceRefs:    append([]EvidenceRef(nil), candidate.EvidenceRefs...),
		Reviewer:        strings.TrimSpace(opts.Reviewer),
		Notes:           strings.TrimSpace(opts.Notes),
		CreatedAt:       createdAt,
	}
	if snapshot.Reviewer == "" {
		snapshot.Reviewer = "manual-review"
	}
	snapshot.SnapshotPath = filepath.ToSlash(filepath.Join(policyReviewsRoot, snapshot.SnapshotID+".md"))
	if err := validatePolicyReviewSnapshot(snapshot); err != nil {
		return PolicyReviewSnapshot{}, err
	}

	snapshotPath := r.path(snapshot.SnapshotPath)
	if fileExists(snapshotPath) {
		return PolicyReviewSnapshot{}, fmt.Errorf("snapshot page already exists for review %s", snapshot.SnapshotID)
	}
	if err := os.WriteFile(snapshotPath, []byte(renderPolicyReviewSnapshotMarkdown(snapshot)), 0o644); err != nil {
		return PolicyReviewSnapshot{}, fmt.Errorf("write policy review snapshot page: %w", err)
	}
	if err := appendJSONLine(r.path(PolicyReviewsManifestPath), snapshot); err != nil {
		_ = os.Remove(snapshotPath)
		return PolicyReviewSnapshot{}, err
	}
	return snapshot, nil
}

// AppendPolicyGateDecision records a decision for an existing frozen review snapshot.
func (r *Runtime) AppendPolicyGateDecision(opts AppendPolicyGateDecisionOptions) (PolicyGateDecision, error) {
	if err := r.InitWorkspace(); err != nil {
		return PolicyGateDecision{}, err
	}

	snapshotID := strings.TrimSpace(opts.SnapshotID)
	if snapshotID == "" {
		return PolicyGateDecision{}, errors.New("snapshot is required")
	}
	snapshot, err := r.findPolicyReviewSnapshot(snapshotID)
	if err != nil {
		return PolicyGateDecision{}, err
	}

	createdAt := r.Now().UTC()
	decision := PolicyGateDecision{
		DecisionID:  makeID("policy-decision", createdAt, snapshot.SnapshotID),
		SnapshotID:  snapshot.SnapshotID,
		CandidateID: snapshot.CandidateID,
		Decision:    strings.TrimSpace(opts.Decision),
		Rationale:   strings.TrimSpace(opts.Rationale),
		Decider:     strings.TrimSpace(opts.Decider),
		CreatedAt:   createdAt,
	}
	if decision.Decider == "" {
		decision.Decider = "manual-gate"
	}
	decision.DecisionPath = filepath.ToSlash(filepath.Join(policyDecisionsRoot, decision.DecisionID+".md"))
	if err := validatePolicyGateDecision(decision); err != nil {
		return PolicyGateDecision{}, err
	}

	decisionPath := r.path(decision.DecisionPath)
	if fileExists(decisionPath) {
		return PolicyGateDecision{}, fmt.Errorf("decision page already exists for gate decision %s", decision.DecisionID)
	}
	if err := os.WriteFile(decisionPath, []byte(renderPolicyGateDecisionMarkdown(decision, snapshot)), 0o644); err != nil {
		return PolicyGateDecision{}, fmt.Errorf("write policy gate decision page: %w", err)
	}
	if err := appendJSONLine(r.path(PolicyDecisionsManifestPath), decision); err != nil {
		_ = os.Remove(decisionPath)
		return PolicyGateDecision{}, err
	}
	return decision, nil
}

// BuildContextPack creates a deterministic local prompt bundle for an existing task.
func (r *Runtime) BuildContextPack(opts BuildContextPackOptions) (ContextPack, error) {
	if err := r.InitWorkspace(); err != nil {
		return ContextPack{}, err
	}

	taskID := strings.TrimSpace(opts.TaskID)
	if taskID == "" {
		return ContextPack{}, errors.New("task is required")
	}
	task, err := r.findTask(taskID)
	if err != nil {
		return ContextPack{}, err
	}

	terms := contextTerms(task)
	sources, err := r.selectContextSources(terms, task.BackendRole)
	if err != nil {
		return ContextPack{}, err
	}

	createdAt := r.Now().UTC()
	pack := ContextPack{
		ContextPackID:   "context-pack-" + task.TaskID,
		ContextPackPath: filepath.ToSlash(filepath.Join(contextPacksRoot, task.TaskID+".json")),
		ConsumerHint:    "codex|claude|codeagent-wrapper",
		Task:            task,
		Sources:         sources,
		CreatedAt:       createdAt,
	}
	pack.Prompt = renderContextPackPrompt(pack)
	if err := validateContextPack(pack); err != nil {
		return ContextPack{}, err
	}

	if err := os.MkdirAll(r.path(contextPacksRoot), 0o755); err != nil {
		return ContextPack{}, fmt.Errorf("create context pack directory: %w", err)
	}
	if err := writeJSONFile(r.path(pack.ContextPackPath), pack); err != nil {
		return ContextPack{}, err
	}
	return pack, nil
}

// Validate checks workspace shape and record consistency. It returns every
// issue it can find in one pass so the caller can fix files in batches.
func (r *Runtime) Validate() ValidationReport {
	var errs []string

	for _, rel := range RequiredDirectories {
		info, err := os.Stat(r.path(rel))
		if err != nil {
			errs = append(errs, fmt.Sprintf("%s: required directory missing", rel))
			continue
		}
		if !info.IsDir() {
			errs = append(errs, fmt.Sprintf("%s: must be a directory", rel))
		}
	}

	tasks, taskErrs := r.readTasks()
	errs = append(errs, taskErrs...)

	taskIDs := make(map[string]bool, len(tasks))
	for i, task := range tasks {
		if err := validateTask(task); err != nil {
			errs = append(errs, fmt.Sprintf("%s line %d: %v", TasksManifestPath, i+1, err))
			continue
		}
		if taskIDs[task.TaskID] {
			errs = append(errs, fmt.Sprintf("%s line %d: duplicate task_id %s", TasksManifestPath, i+1, task.TaskID))
		}
		taskIDs[task.TaskID] = true
	}

	attemptErrs := r.validateAttemptFiles(taskIDs)
	errs = append(errs, attemptErrs...)
	errs = append(errs, r.validateJudgmentFiles(taskIDs)...)
	errs = append(errs, r.validateReflectionManifest(taskIDs)...)
	errs = append(errs, r.validatePolicyManifest()...)
	errs = append(errs, r.validatePolicyReviewManifest()...)
	errs = append(errs, r.validatePolicyDecisionManifest()...)
	errs = append(errs, r.validateContextPackFiles(taskIDs)...)

	return ValidationReport{
		OK:     len(errs) == 0,
		Errors: errs,
	}
}

func (r *Runtime) path(rel string) string {
	return filepath.Join(r.Root, filepath.FromSlash(rel))
}

func (r *Runtime) taskExists(taskID string) (bool, error) {
	tasks, errs := r.readTasks()
	if len(errs) > 0 {
		return false, errors.New(strings.Join(errs, "; "))
	}
	for _, task := range tasks {
		if task.TaskID == taskID {
			return true, nil
		}
	}
	return false, nil
}

func (r *Runtime) findTask(taskID string) (TaskSpec, error) {
	tasks, errs := r.readTasks()
	if len(errs) > 0 {
		return TaskSpec{}, errors.New(strings.Join(errs, "; "))
	}
	for _, task := range tasks {
		if task.TaskID == taskID {
			return task, nil
		}
	}
	return TaskSpec{}, fmt.Errorf("unknown task %s", taskID)
}

func (r *Runtime) attemptExists(taskID, attemptID string) (bool, error) {
	path := r.path(filepath.Join(attemptsRoot, taskID, attemptID+".json"))
	var attempt AttemptRecord
	if err := readJSONFile(path, &attempt); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return false, fmt.Errorf("read attempt %s for task %s: %w", attemptID, taskID, err)
	}
	return true, nil
}

func (r *Runtime) findPolicyCandidate(candidateID string) (PolicyCandidate, error) {
	candidates, errs := r.readPolicyCandidates()
	if len(errs) > 0 {
		return PolicyCandidate{}, errors.New(strings.Join(errs, "; "))
	}
	for _, candidate := range candidates {
		if candidate.CandidateID == candidateID {
			return candidate, nil
		}
	}
	return PolicyCandidate{}, fmt.Errorf("unknown policy candidate %s", candidateID)
}

func (r *Runtime) findPolicyReviewSnapshot(snapshotID string) (PolicyReviewSnapshot, error) {
	snapshots, errs := r.readPolicyReviewSnapshots()
	if len(errs) > 0 {
		return PolicyReviewSnapshot{}, errors.New(strings.Join(errs, "; "))
	}
	for _, snapshot := range snapshots {
		if snapshot.SnapshotID == snapshotID {
			return snapshot, nil
		}
	}
	return PolicyReviewSnapshot{}, fmt.Errorf("unknown policy review snapshot %s", snapshotID)
}

func (r *Runtime) readTasks() ([]TaskSpec, []string) {
	path := r.path(TasksManifestPath)
	file, err := os.Open(path)
	if err != nil {
		return nil, []string{fmt.Sprintf("%s: cannot open: %v", TasksManifestPath, err)}
	}
	defer file.Close()

	var tasks []TaskSpec
	var errs []string
	scanner := bufio.NewScanner(file)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if missing := missingJSONFields([]byte(line),
			"task_id",
			"goal",
			"constraints",
			"workdir",
			"backend_role",
			"created_at",
		); len(missing) > 0 {
			errs = append(errs, fmt.Sprintf("%s line %d: missing required field(s): %s", TasksManifestPath, lineNo, strings.Join(missing, ", ")))
			continue
		}
		var task TaskSpec
		if err := json.Unmarshal([]byte(line), &task); err != nil {
			errs = append(errs, fmt.Sprintf("%s line %d: invalid JSON: %v", TasksManifestPath, lineNo, err))
			continue
		}
		tasks = append(tasks, task)
	}
	if err := scanner.Err(); err != nil {
		errs = append(errs, fmt.Sprintf("%s: read failed: %v", TasksManifestPath, err))
	}
	return tasks, errs
}

func (r *Runtime) validateAttemptFiles(taskIDs map[string]bool) []string {
	root := r.path(attemptsRoot)
	var errs []string
	walkErr := filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", path, walkErr))
			return nil
		}
		if entry.IsDir() || filepath.Ext(path) != ".json" || filepath.Base(filepath.Dir(path)) == judgmentsDirName {
			return nil
		}
		rel, _ := filepath.Rel(r.Root, path)
		data, err := os.ReadFile(path)
		if err != nil {
			errs = append(errs, fmt.Sprintf("%s: cannot read: %v", filepath.ToSlash(rel), err))
			return nil
		}
		if missing := missingJSONFields(data,
			"attempt_id",
			"task_id",
			"status",
			"inputs",
			"outputs",
			"files_changed",
			"tests",
			"cost",
			"latency",
			"created_at",
		); len(missing) > 0 {
			errs = append(errs, fmt.Sprintf("%s: missing required field(s): %s", filepath.ToSlash(rel), strings.Join(missing, ", ")))
			return nil
		}
		var attempt AttemptRecord
		if err := readJSONBytes(data, &attempt); err != nil {
			errs = append(errs, fmt.Sprintf("%s: invalid JSON: %v", filepath.ToSlash(rel), err))
			return nil
		}
		// 即使单个 attempt 自身字段不完整，也继续检查目录 task_id 和
		// manifest 引用关系。这样一次 validate 能暴露更多问题，开发者
		// 不需要反复修一个字段、跑一次命令。
		if err := validateAttempt(attempt); err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", filepath.ToSlash(rel), err))
		}
		dirTaskID := filepath.Base(filepath.Dir(path))
		if dirTaskID != attempt.TaskID {
			errs = append(errs, fmt.Sprintf("%s: directory task_id %s does not match record task_id %s", filepath.ToSlash(rel), dirTaskID, attempt.TaskID))
		}
		if !taskIDs[attempt.TaskID] {
			errs = append(errs, fmt.Sprintf("%s: references unknown task %s", filepath.ToSlash(rel), attempt.TaskID))
		}
		return nil
	})
	if walkErr != nil {
		errs = append(errs, fmt.Sprintf("%s: scan failed: %v", attemptsRoot, walkErr))
	}
	sort.Strings(errs)
	return errs
}

func (r *Runtime) validateJudgmentFiles(taskIDs map[string]bool) []string {
	root := r.path(attemptsRoot)
	var errs []string
	walkErr := filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", path, walkErr))
			return nil
		}
		if entry.IsDir() || filepath.Ext(path) != ".json" || filepath.Base(filepath.Dir(path)) != judgmentsDirName {
			return nil
		}
		rel, _ := filepath.Rel(r.Root, path)
		data, err := os.ReadFile(path)
		if err != nil {
			errs = append(errs, fmt.Sprintf("%s: cannot read: %v", filepath.ToSlash(rel), err))
			return nil
		}
		if missing := missingJSONFields(data,
			"judgment_id",
			"task_id",
			"attempt_id",
			"object_id",
			"rubric_id",
			"score",
			"rationale",
			"confidence",
			"judge_role",
			"created_at",
		); len(missing) > 0 {
			errs = append(errs, fmt.Sprintf("%s: missing required field(s): %s", filepath.ToSlash(rel), strings.Join(missing, ", ")))
			return nil
		}
		var judgment JudgmentRecord
		if err := readJSONBytes(data, &judgment); err != nil {
			errs = append(errs, fmt.Sprintf("%s: invalid JSON: %v", filepath.ToSlash(rel), err))
			return nil
		}
		if err := validateJudgment(judgment); err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", filepath.ToSlash(rel), err))
		}
		dirTaskID := filepath.Base(filepath.Dir(filepath.Dir(path)))
		if dirTaskID != judgment.TaskID {
			errs = append(errs, fmt.Sprintf("%s: directory task_id %s does not match record task_id %s", filepath.ToSlash(rel), dirTaskID, judgment.TaskID))
		}
		if !taskIDs[judgment.TaskID] {
			errs = append(errs, fmt.Sprintf("%s: references unknown task %s", filepath.ToSlash(rel), judgment.TaskID))
			return nil
		}
		if exists, err := r.attemptExists(judgment.TaskID, judgment.AttemptID); err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", filepath.ToSlash(rel), err))
		} else if !exists {
			errs = append(errs, fmt.Sprintf("%s: references unknown attempt %s for task %s", filepath.ToSlash(rel), judgment.AttemptID, judgment.TaskID))
		}
		if judgment.ObjectID != judgment.AttemptID {
			errs = append(errs, fmt.Sprintf("%s: object_id %s must match attempt_id %s in this MVP slice", filepath.ToSlash(rel), judgment.ObjectID, judgment.AttemptID))
		}
		return nil
	})
	if walkErr != nil {
		errs = append(errs, fmt.Sprintf("%s: scan failed: %v", attemptsRoot, walkErr))
	}
	sort.Strings(errs)
	return errs
}

func (r *Runtime) validateReflectionManifest(taskIDs map[string]bool) []string {
	path := r.path(ReflectionsManifestPath)
	file, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return []string{fmt.Sprintf("%s: cannot open: %v", ReflectionsManifestPath, err)}
	}
	defer file.Close()

	var errs []string
	seen := map[string]bool{}
	scanner := bufio.NewScanner(file)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if missing := missingJSONFields([]byte(line),
			"reflection_id",
			"task_id",
			"failure_mode",
			"evidence",
			"lesson",
			"recommended_fix",
			"scope",
			"lesson_path",
			"created_at",
		); len(missing) > 0 {
			errs = append(errs, fmt.Sprintf("%s line %d: missing required field(s): %s", ReflectionsManifestPath, lineNo, strings.Join(missing, ", ")))
			continue
		}
		var reflection ReflectionNote
		if err := json.Unmarshal([]byte(line), &reflection); err != nil {
			errs = append(errs, fmt.Sprintf("%s line %d: invalid JSON: %v", ReflectionsManifestPath, lineNo, err))
			continue
		}
		if err := validateReflection(reflection); err != nil {
			errs = append(errs, fmt.Sprintf("%s line %d: %v", ReflectionsManifestPath, lineNo, err))
		}
		if seen[reflection.ReflectionID] {
			errs = append(errs, fmt.Sprintf("%s line %d: duplicate reflection_id %s", ReflectionsManifestPath, lineNo, reflection.ReflectionID))
		}
		seen[reflection.ReflectionID] = true
		if !taskIDs[reflection.TaskID] {
			errs = append(errs, fmt.Sprintf("%s line %d: references unknown task %s", ReflectionsManifestPath, lineNo, reflection.TaskID))
		}
		if !strings.HasPrefix(reflection.LessonPath, lessonsRoot+"/") {
			errs = append(errs, fmt.Sprintf("%s line %d: lesson_path must stay under %s", ReflectionsManifestPath, lineNo, lessonsRoot))
			continue
		}
		if !fileExists(r.path(reflection.LessonPath)) {
			errs = append(errs, fmt.Sprintf("%s line %d: lesson page missing at %s", ReflectionsManifestPath, lineNo, reflection.LessonPath))
		}
	}
	if err := scanner.Err(); err != nil {
		errs = append(errs, fmt.Sprintf("%s: read failed: %v", ReflectionsManifestPath, err))
	}
	sort.Strings(errs)
	return errs
}

func (r *Runtime) validatePolicyManifest() []string {
	path := r.path(PoliciesManifestPath)
	file, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return []string{fmt.Sprintf("%s: cannot open: %v", PoliciesManifestPath, err)}
	}
	defer file.Close()

	var errs []string
	seen := map[string]bool{}
	scanner := bufio.NewScanner(file)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if missing := missingJSONFields([]byte(line),
			"candidate_id",
			"changed_artifact",
			"expected_gain",
			"sandbox_result",
			"gate_status",
			"evidence_refs",
			"detail_path",
			"created_at",
		); len(missing) > 0 {
			errs = append(errs, fmt.Sprintf("%s line %d: missing required field(s): %s", PoliciesManifestPath, lineNo, strings.Join(missing, ", ")))
			continue
		}
		var candidate PolicyCandidate
		if err := json.Unmarshal([]byte(line), &candidate); err != nil {
			errs = append(errs, fmt.Sprintf("%s line %d: invalid JSON: %v", PoliciesManifestPath, lineNo, err))
			continue
		}
		if err := validatePolicyCandidate(candidate); err != nil {
			errs = append(errs, fmt.Sprintf("%s line %d: %v", PoliciesManifestPath, lineNo, err))
		}
		if seen[candidate.CandidateID] {
			errs = append(errs, fmt.Sprintf("%s line %d: duplicate candidate_id %s", PoliciesManifestPath, lineNo, candidate.CandidateID))
		}
		seen[candidate.CandidateID] = true
		if !strings.HasPrefix(candidate.DetailPath, policiesRoot+"/") {
			errs = append(errs, fmt.Sprintf("%s line %d: detail_path must stay under %s", PoliciesManifestPath, lineNo, policiesRoot))
			continue
		}
		for _, err := range r.validateEvidenceTargets(candidate.EvidenceRefs) {
			errs = append(errs, fmt.Sprintf("%s line %d: %s", PoliciesManifestPath, lineNo, err))
		}
		if !fileExists(r.path(candidate.DetailPath)) {
			errs = append(errs, fmt.Sprintf("%s line %d: detail page missing at %s", PoliciesManifestPath, lineNo, candidate.DetailPath))
		}
	}
	if err := scanner.Err(); err != nil {
		errs = append(errs, fmt.Sprintf("%s: read failed: %v", PoliciesManifestPath, err))
	}
	sort.Strings(errs)
	return errs
}

func (r *Runtime) validatePolicyReviewManifest() []string {
	path := r.path(PolicyReviewsManifestPath)
	file, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return []string{fmt.Sprintf("%s: cannot open: %v", PolicyReviewsManifestPath, err)}
	}
	defer file.Close()

	candidates, candidateErrs := r.readPolicyCandidates()
	var errs []string
	errs = append(errs, candidateErrs...)
	candidateByID := map[string]PolicyCandidate{}
	for _, candidate := range candidates {
		candidateByID[candidate.CandidateID] = candidate
	}

	seen := map[string]bool{}
	scanner := bufio.NewScanner(file)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if missing := missingJSONFields([]byte(line),
			"snapshot_id",
			"candidate_id",
			"changed_artifact",
			"expected_gain",
			"sandbox_result",
			"gate_status",
			"evidence_refs",
			"reviewer",
			"notes",
			"snapshot_path",
			"created_at",
		); len(missing) > 0 {
			errs = append(errs, fmt.Sprintf("%s line %d: missing required field(s): %s", PolicyReviewsManifestPath, lineNo, strings.Join(missing, ", ")))
			continue
		}
		var snapshot PolicyReviewSnapshot
		if err := json.Unmarshal([]byte(line), &snapshot); err != nil {
			errs = append(errs, fmt.Sprintf("%s line %d: invalid JSON: %v", PolicyReviewsManifestPath, lineNo, err))
			continue
		}
		if err := validatePolicyReviewSnapshot(snapshot); err != nil {
			errs = append(errs, fmt.Sprintf("%s line %d: %v", PolicyReviewsManifestPath, lineNo, err))
		}
		if seen[snapshot.SnapshotID] {
			errs = append(errs, fmt.Sprintf("%s line %d: duplicate snapshot_id %s", PolicyReviewsManifestPath, lineNo, snapshot.SnapshotID))
		}
		seen[snapshot.SnapshotID] = true
		candidate, ok := candidateByID[snapshot.CandidateID]
		if !ok {
			errs = append(errs, fmt.Sprintf("%s line %d: references unknown policy candidate %s", PolicyReviewsManifestPath, lineNo, snapshot.CandidateID))
		} else {
			for _, mismatch := range policySnapshotMismatches(snapshot, candidate) {
				errs = append(errs, fmt.Sprintf("%s line %d: %s", PolicyReviewsManifestPath, lineNo, mismatch))
			}
		}
		if !strings.HasPrefix(snapshot.SnapshotPath, policyReviewsRoot+"/") {
			errs = append(errs, fmt.Sprintf("%s line %d: snapshot_path must stay under %s", PolicyReviewsManifestPath, lineNo, policyReviewsRoot))
			continue
		}
		for _, err := range r.validateEvidenceTargets(snapshot.EvidenceRefs) {
			errs = append(errs, fmt.Sprintf("%s line %d: %s", PolicyReviewsManifestPath, lineNo, err))
		}
		if !fileExists(r.path(snapshot.SnapshotPath)) {
			errs = append(errs, fmt.Sprintf("%s line %d: snapshot page missing at %s", PolicyReviewsManifestPath, lineNo, snapshot.SnapshotPath))
		}
	}
	if err := scanner.Err(); err != nil {
		errs = append(errs, fmt.Sprintf("%s: read failed: %v", PolicyReviewsManifestPath, err))
	}
	sort.Strings(errs)
	return errs
}

func (r *Runtime) validatePolicyDecisionManifest() []string {
	path := r.path(PolicyDecisionsManifestPath)
	file, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return []string{fmt.Sprintf("%s: cannot open: %v", PolicyDecisionsManifestPath, err)}
	}
	defer file.Close()

	snapshots, snapshotErrs := r.readPolicyReviewSnapshots()
	var errs []string
	errs = append(errs, snapshotErrs...)
	snapshotByID := map[string]PolicyReviewSnapshot{}
	for _, snapshot := range snapshots {
		snapshotByID[snapshot.SnapshotID] = snapshot
	}

	seen := map[string]bool{}
	scanner := bufio.NewScanner(file)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if missing := missingJSONFields([]byte(line),
			"decision_id",
			"snapshot_id",
			"candidate_id",
			"decision",
			"rationale",
			"decider",
			"decision_path",
			"created_at",
		); len(missing) > 0 {
			errs = append(errs, fmt.Sprintf("%s line %d: missing required field(s): %s", PolicyDecisionsManifestPath, lineNo, strings.Join(missing, ", ")))
			continue
		}
		var decision PolicyGateDecision
		if err := json.Unmarshal([]byte(line), &decision); err != nil {
			errs = append(errs, fmt.Sprintf("%s line %d: invalid JSON: %v", PolicyDecisionsManifestPath, lineNo, err))
			continue
		}
		if err := validatePolicyGateDecision(decision); err != nil {
			errs = append(errs, fmt.Sprintf("%s line %d: %v", PolicyDecisionsManifestPath, lineNo, err))
		}
		if seen[decision.DecisionID] {
			errs = append(errs, fmt.Sprintf("%s line %d: duplicate decision_id %s", PolicyDecisionsManifestPath, lineNo, decision.DecisionID))
		}
		seen[decision.DecisionID] = true
		snapshot, ok := snapshotByID[decision.SnapshotID]
		if !ok {
			errs = append(errs, fmt.Sprintf("%s line %d: references unknown policy review snapshot %s", PolicyDecisionsManifestPath, lineNo, decision.SnapshotID))
		} else if decision.CandidateID != snapshot.CandidateID {
			errs = append(errs, fmt.Sprintf("%s line %d: candidate_id does not match referenced snapshot", PolicyDecisionsManifestPath, lineNo))
		}
		if !strings.HasPrefix(decision.DecisionPath, policyDecisionsRoot+"/") {
			errs = append(errs, fmt.Sprintf("%s line %d: decision_path must stay under %s", PolicyDecisionsManifestPath, lineNo, policyDecisionsRoot))
			continue
		}
		if !fileExists(r.path(decision.DecisionPath)) {
			errs = append(errs, fmt.Sprintf("%s line %d: decision page missing at %s", PolicyDecisionsManifestPath, lineNo, decision.DecisionPath))
		}
	}
	if err := scanner.Err(); err != nil {
		errs = append(errs, fmt.Sprintf("%s: read failed: %v", PolicyDecisionsManifestPath, err))
	}
	sort.Strings(errs)
	return errs
}

func (r *Runtime) validateContextPackFiles(taskIDs map[string]bool) []string {
	root := r.path(contextPacksRoot)
	var errs []string
	walkErr := filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", path, walkErr))
			return nil
		}
		if entry.IsDir() || filepath.Ext(path) != ".json" {
			return nil
		}
		rel, _ := filepath.Rel(r.Root, path)
		rel = filepath.ToSlash(rel)
		data, err := os.ReadFile(path)
		if err != nil {
			errs = append(errs, fmt.Sprintf("%s: cannot read: %v", rel, err))
			return nil
		}
		if missing := missingJSONFields(data,
			"context_pack_id",
			"context_pack_path",
			"consumer_hint",
			"task",
			"sources",
			"prompt",
			"created_at",
		); len(missing) > 0 {
			errs = append(errs, fmt.Sprintf("%s: missing required field(s): %s", rel, strings.Join(missing, ", ")))
			return nil
		}
		var pack ContextPack
		if err := readJSONBytes(data, &pack); err != nil {
			errs = append(errs, fmt.Sprintf("%s: invalid JSON: %v", rel, err))
			return nil
		}
		if err := validateContextPack(pack); err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", rel, err))
		}
		if pack.ContextPackPath != rel {
			errs = append(errs, fmt.Sprintf("%s: context_pack_path %s does not match file path", rel, pack.ContextPackPath))
		}
		if !taskIDs[pack.Task.TaskID] {
			errs = append(errs, fmt.Sprintf("%s: references unknown task %s", rel, pack.Task.TaskID))
		}
		for i, source := range pack.Sources {
			if err := r.validateContextSourceTarget(source); err != nil {
				errs = append(errs, fmt.Sprintf("%s: sources[%d]: %v", rel, i, err))
			}
		}
		return nil
	})
	if walkErr != nil {
		errs = append(errs, fmt.Sprintf("%s: scan failed: %v", contextPacksRoot, walkErr))
	}
	sort.Strings(errs)
	return errs
}

func (r *Runtime) readPolicyCandidates() ([]PolicyCandidate, []string) {
	path := r.path(PoliciesManifestPath)
	file, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, []string{fmt.Sprintf("%s: cannot open: %v", PoliciesManifestPath, err)}
	}
	defer file.Close()

	var candidates []PolicyCandidate
	var errs []string
	scanner := bufio.NewScanner(file)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var candidate PolicyCandidate
		if err := json.Unmarshal([]byte(line), &candidate); err != nil {
			errs = append(errs, fmt.Sprintf("%s line %d: invalid JSON: %v", PoliciesManifestPath, lineNo, err))
			continue
		}
		if err := validatePolicyCandidate(candidate); err != nil {
			errs = append(errs, fmt.Sprintf("%s line %d: %v", PoliciesManifestPath, lineNo, err))
			continue
		}
		candidates = append(candidates, candidate)
	}
	if err := scanner.Err(); err != nil {
		errs = append(errs, fmt.Sprintf("%s: read failed: %v", PoliciesManifestPath, err))
	}
	return candidates, errs
}

func (r *Runtime) readPolicyReviewSnapshots() ([]PolicyReviewSnapshot, []string) {
	path := r.path(PolicyReviewsManifestPath)
	file, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, []string{fmt.Sprintf("%s: cannot open: %v", PolicyReviewsManifestPath, err)}
	}
	defer file.Close()

	var snapshots []PolicyReviewSnapshot
	var errs []string
	scanner := bufio.NewScanner(file)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var snapshot PolicyReviewSnapshot
		if err := json.Unmarshal([]byte(line), &snapshot); err != nil {
			errs = append(errs, fmt.Sprintf("%s line %d: invalid JSON: %v", PolicyReviewsManifestPath, lineNo, err))
			continue
		}
		if err := validatePolicyReviewSnapshot(snapshot); err != nil {
			errs = append(errs, fmt.Sprintf("%s line %d: %v", PolicyReviewsManifestPath, lineNo, err))
			continue
		}
		snapshots = append(snapshots, snapshot)
	}
	if err := scanner.Err(); err != nil {
		errs = append(errs, fmt.Sprintf("%s: read failed: %v", PolicyReviewsManifestPath, err))
	}
	return snapshots, errs
}

func validateTask(task TaskSpec) error {
	var errs []string
	if strings.TrimSpace(task.TaskID) == "" {
		errs = append(errs, "task_id is required")
	}
	if strings.TrimSpace(task.Goal) == "" {
		errs = append(errs, "goal is required")
	}
	if strings.TrimSpace(task.Workdir) == "" {
		errs = append(errs, "workdir is required")
	}
	if task.CreatedAt.IsZero() {
		errs = append(errs, "created_at is required")
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "; "))
	}
	return nil
}

func validateAttempt(attempt AttemptRecord) error {
	var errs []string
	if strings.TrimSpace(attempt.AttemptID) == "" {
		errs = append(errs, "attempt_id is required")
	}
	if strings.TrimSpace(attempt.TaskID) == "" {
		errs = append(errs, "task_id is required")
	}
	if !allowedAttemptStatuses[attempt.Status] {
		errs = append(errs, fmt.Sprintf("status must be one of %s", strings.Join(allowedStatuses(), ", ")))
	}
	if strings.TrimSpace(attempt.Outputs.Summary) == "" {
		errs = append(errs, "outputs.summary is required")
	}
	if attempt.CreatedAt.IsZero() {
		errs = append(errs, "created_at is required")
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "; "))
	}
	return nil
}

func validateJudgment(judgment JudgmentRecord) error {
	var errs []string
	if strings.TrimSpace(judgment.JudgmentID) == "" {
		errs = append(errs, "judgment_id is required")
	}
	if strings.TrimSpace(judgment.TaskID) == "" {
		errs = append(errs, "task_id is required")
	}
	if strings.TrimSpace(judgment.AttemptID) == "" {
		errs = append(errs, "attempt_id is required")
	}
	if strings.TrimSpace(judgment.ObjectID) == "" {
		errs = append(errs, "object_id is required")
	}
	if strings.TrimSpace(judgment.RubricID) == "" {
		errs = append(errs, "rubric_id is required")
	}
	if strings.TrimSpace(judgment.Score) == "" {
		errs = append(errs, "score is required")
	}
	if strings.TrimSpace(judgment.Rationale) == "" {
		errs = append(errs, "rationale is required")
	}
	if strings.TrimSpace(judgment.Confidence) == "" {
		errs = append(errs, "confidence is required")
	}
	if strings.TrimSpace(judgment.JudgeRole) == "" {
		errs = append(errs, "judge_role is required")
	}
	if judgment.CreatedAt.IsZero() {
		errs = append(errs, "created_at is required")
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "; "))
	}
	return nil
}

func validateReflection(reflection ReflectionNote) error {
	var errs []string
	if strings.TrimSpace(reflection.ReflectionID) == "" {
		errs = append(errs, "reflection_id is required")
	}
	if strings.TrimSpace(reflection.TaskID) == "" {
		errs = append(errs, "task_id is required")
	}
	if strings.TrimSpace(reflection.FailureMode) == "" {
		errs = append(errs, "failure_mode is required")
	}
	if strings.TrimSpace(reflection.Evidence) == "" {
		errs = append(errs, "evidence is required")
	}
	if strings.TrimSpace(reflection.Lesson) == "" {
		errs = append(errs, "lesson is required")
	}
	if strings.TrimSpace(reflection.RecommendedFix) == "" {
		errs = append(errs, "recommended_fix is required")
	}
	if strings.TrimSpace(reflection.Scope) == "" {
		errs = append(errs, "scope is required")
	}
	if strings.TrimSpace(reflection.LessonPath) == "" {
		errs = append(errs, "lesson_path is required")
	}
	if reflection.CreatedAt.IsZero() {
		errs = append(errs, "created_at is required")
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "; "))
	}
	return nil
}

func validatePolicyCandidate(candidate PolicyCandidate) error {
	var errs []string
	if strings.TrimSpace(candidate.CandidateID) == "" {
		errs = append(errs, "candidate_id is required")
	}
	kind, path, err := splitChangedArtifact(candidate.ChangedArtifact)
	if err != nil {
		errs = append(errs, err.Error())
	} else {
		if !allowedPolicyArtifactKinds[kind] {
			errs = append(errs, fmt.Sprintf("artifact kind must be one of %s", strings.Join(allowedPolicyArtifactKindsList(), ", ")))
		}
		if err := validateRepoRelativePath(path); err != nil {
			errs = append(errs, fmt.Sprintf("changed_artifact path %q: %v", path, err))
		}
	}
	if strings.TrimSpace(candidate.ExpectedGain) == "" {
		errs = append(errs, "expected_gain is required")
	}
	if strings.TrimSpace(candidate.SandboxResult) == "" {
		errs = append(errs, "sandbox_result is required")
	}
	if !allowedPolicyGateStatuses[candidate.GateStatus] {
		errs = append(errs, fmt.Sprintf("gate_status must be one of %s", strings.Join(allowedPolicyGateStatusesList(), ", ")))
	}
	if len(candidate.EvidenceRefs) == 0 {
		errs = append(errs, "evidence_refs must contain at least one ref")
	}
	for i, ref := range candidate.EvidenceRefs {
		if err := validateEvidenceRef(ref); err != nil {
			errs = append(errs, fmt.Sprintf("evidence_refs[%d]: %v", i, err))
		}
	}
	if strings.TrimSpace(candidate.DetailPath) == "" {
		errs = append(errs, "detail_path is required")
	}
	if candidate.CreatedAt.IsZero() {
		errs = append(errs, "created_at is required")
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "; "))
	}
	return nil
}

func validatePolicyReviewSnapshot(snapshot PolicyReviewSnapshot) error {
	var errs []string
	if strings.TrimSpace(snapshot.SnapshotID) == "" {
		errs = append(errs, "snapshot_id is required")
	}
	if strings.TrimSpace(snapshot.CandidateID) == "" {
		errs = append(errs, "candidate_id is required")
	}
	candidateLike := PolicyCandidate{
		CandidateID:     snapshot.CandidateID,
		ChangedArtifact: snapshot.ChangedArtifact,
		ExpectedGain:    snapshot.ExpectedGain,
		SandboxResult:   snapshot.SandboxResult,
		GateStatus:      snapshot.GateStatus,
		EvidenceRefs:    snapshot.EvidenceRefs,
		DetailPath:      "placeholder",
		CreatedAt:       snapshot.CreatedAt,
	}
	if err := validatePolicyCandidate(candidateLike); err != nil {
		errs = append(errs, err.Error())
	}
	if strings.TrimSpace(snapshot.Reviewer) == "" {
		errs = append(errs, "reviewer is required")
	}
	if strings.TrimSpace(snapshot.Notes) == "" {
		errs = append(errs, "notes is required")
	}
	if strings.TrimSpace(snapshot.SnapshotPath) == "" {
		errs = append(errs, "snapshot_path is required")
	}
	if snapshot.CreatedAt.IsZero() {
		errs = append(errs, "created_at is required")
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "; "))
	}
	return nil
}

func validatePolicyGateDecision(decision PolicyGateDecision) error {
	var errs []string
	if strings.TrimSpace(decision.DecisionID) == "" {
		errs = append(errs, "decision_id is required")
	}
	if strings.TrimSpace(decision.SnapshotID) == "" {
		errs = append(errs, "snapshot_id is required")
	}
	if strings.TrimSpace(decision.CandidateID) == "" {
		errs = append(errs, "candidate_id is required")
	}
	if !allowedPolicyDecisions[decision.Decision] {
		errs = append(errs, fmt.Sprintf("decision must be one of %s", strings.Join(allowedPolicyDecisionsList(), ", ")))
	}
	if strings.TrimSpace(decision.Rationale) == "" {
		errs = append(errs, "rationale is required")
	}
	if strings.TrimSpace(decision.Decider) == "" {
		errs = append(errs, "decider is required")
	}
	if strings.TrimSpace(decision.DecisionPath) == "" {
		errs = append(errs, "decision_path is required")
	}
	if decision.CreatedAt.IsZero() {
		errs = append(errs, "created_at is required")
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "; "))
	}
	return nil
}

func validateContextPack(pack ContextPack) error {
	var errs []string
	if strings.TrimSpace(pack.ContextPackID) == "" {
		errs = append(errs, "context_pack_id is required")
	}
	if strings.TrimSpace(pack.ContextPackPath) == "" {
		errs = append(errs, "context_pack_path is required")
	} else {
		if err := validateRepoRelativePath(pack.ContextPackPath); err != nil {
			errs = append(errs, fmt.Sprintf("context_pack_path %q: %v", pack.ContextPackPath, err))
		}
		if !strings.HasPrefix(pack.ContextPackPath, contextPacksRoot+"/") {
			errs = append(errs, fmt.Sprintf("context_pack_path must stay under %s", contextPacksRoot))
		}
	}
	if strings.TrimSpace(pack.ConsumerHint) == "" {
		errs = append(errs, "consumer_hint is required")
	}
	if err := validateTask(pack.Task); err != nil {
		errs = append(errs, fmt.Sprintf("task: %v", err))
	}
	if pack.Sources == nil {
		errs = append(errs, "sources is required")
	}
	for i, source := range pack.Sources {
		if err := validateContextSource(source); err != nil {
			errs = append(errs, fmt.Sprintf("sources[%d]: %v", i, err))
		}
	}
	if strings.TrimSpace(pack.Prompt) == "" {
		errs = append(errs, "prompt is required")
	}
	if pack.CreatedAt.IsZero() {
		errs = append(errs, "created_at is required")
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "; "))
	}
	return nil
}

func validateContextSource(source ContextSource) error {
	var errs []string
	switch source.Kind {
	case "wiki", "schema", "skill", "manifest":
	default:
		errs = append(errs, "kind must be one of wiki, schema, skill, manifest")
	}
	if err := validateRepoRelativePath(source.Path); err != nil {
		errs = append(errs, fmt.Sprintf("path %q: %v", source.Path, err))
	}
	if strings.TrimSpace(source.Summary) == "" {
		errs = append(errs, "summary is required")
	}
	if strings.TrimSpace(source.Content) == "" {
		errs = append(errs, "content is required")
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "; "))
	}
	return nil
}

func policySnapshotMismatches(snapshot PolicyReviewSnapshot, candidate PolicyCandidate) []string {
	var mismatches []string
	if snapshot.ChangedArtifact != candidate.ChangedArtifact {
		mismatches = append(mismatches, "changed_artifact does not match referenced candidate")
	}
	if snapshot.ExpectedGain != candidate.ExpectedGain {
		mismatches = append(mismatches, "expected_gain does not match referenced candidate")
	}
	if snapshot.SandboxResult != candidate.SandboxResult {
		mismatches = append(mismatches, "sandbox_result does not match referenced candidate")
	}
	if snapshot.GateStatus != candidate.GateStatus {
		mismatches = append(mismatches, "gate_status does not match referenced candidate")
	}
	if !sameEvidenceRefs(snapshot.EvidenceRefs, candidate.EvidenceRefs) {
		mismatches = append(mismatches, "evidence_refs do not match referenced candidate")
	}
	return mismatches
}

func sameEvidenceRefs(left, right []EvidenceRef) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if left[i] != right[i] {
			return false
		}
	}
	return true
}

func allowedStatuses() []string {
	statuses := make([]string, 0, len(allowedAttemptStatuses))
	for status := range allowedAttemptStatuses {
		statuses = append(statuses, status)
	}
	sort.Strings(statuses)
	return statuses
}

func allowedPolicyGateStatusesList() []string {
	statuses := make([]string, 0, len(allowedPolicyGateStatuses))
	for status := range allowedPolicyGateStatuses {
		statuses = append(statuses, status)
	}
	sort.Strings(statuses)
	return statuses
}

func allowedPolicyDecisionsList() []string {
	decisions := make([]string, 0, len(allowedPolicyDecisions))
	for decision := range allowedPolicyDecisions {
		decisions = append(decisions, decision)
	}
	sort.Strings(decisions)
	return decisions
}

func allowedPolicyArtifactKindsList() []string {
	kinds := make([]string, 0, len(allowedPolicyArtifactKinds))
	for kind := range allowedPolicyArtifactKinds {
		kinds = append(kinds, kind)
	}
	sort.Strings(kinds)
	return kinds
}

func allowedEvidenceKindsList() []string {
	kinds := make([]string, 0, len(allowedEvidenceKinds))
	for kind := range allowedEvidenceKinds {
		kinds = append(kinds, kind)
	}
	sort.Strings(kinds)
	return kinds
}

func appendJSONLine(path string, value any) error {
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("open %s: %w", path, err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return fmt.Errorf("append JSON line: %w", err)
	}
	return nil
}

func writeJSONFile(path string, value any) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(value); err != nil {
		return fmt.Errorf("write JSON: %w", err)
	}
	return nil
}

func writeJSONFileExclusive(path string, value any) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return fmt.Errorf("create immutable record %s: %w", path, err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(value); err != nil {
		return fmt.Errorf("write JSON: %w", err)
	}
	return nil
}

func nextAttemptPath(dir, baseID string) (string, string) {
	return nextRecordPath(dir, baseID)
}

func nextRecordPath(dir, baseID string) (string, string) {
	id := baseID
	path := filepath.Join(dir, id+".json")
	for suffix := 2; fileExists(path); suffix++ {
		id = fmt.Sprintf("%s-%d", baseID, suffix)
		path = filepath.Join(dir, id+".json")
	}
	return id, path
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func readJSONFile(path string, out any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return readJSONBytes(data, out)
}

func readJSONBytes(data []byte, out any) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	if err := decoder.Decode(out); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("file contains multiple JSON values")
	}
	return nil
}

func missingJSONFields(data []byte, fields ...string) []string {
	var object map[string]json.RawMessage
	if err := json.Unmarshal(data, &object); err != nil {
		return nil
	}

	missing := make([]string, 0, len(fields))
	for _, field := range fields {
		value, ok := object[field]
		if !ok || bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
			missing = append(missing, field)
		}
	}
	return missing
}

func makeID(prefix string, at time.Time, text string) string {
	return fmt.Sprintf("%s-%s-%s", prefix, at.UTC().Format("20060102T150405Z"), slugify(text))
}

var nonSlugChars = regexp.MustCompile(`[^a-z0-9]+`)

func slugify(text string) string {
	slug := strings.ToLower(strings.TrimSpace(text))
	slug = nonSlugChars.ReplaceAllString(slug, "-")
	slug = strings.Trim(slug, "-")
	if slug == "" {
		return "record"
	}
	if len(slug) > 48 {
		slug = strings.Trim(slug[:48], "-")
	}
	return slug
}

func cleanStrings(values []string) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" {
			out = append(out, value)
		}
	}
	return out
}

func parseEvidenceRefs(values []string) ([]EvidenceRef, error) {
	refs := make([]EvidenceRef, 0, len(values))
	for _, value := range values {
		ref, err := parseEvidenceRef(value)
		if err != nil {
			return nil, err
		}
		refs = append(refs, ref)
	}
	return refs, nil
}

func parseEvidenceRef(value string) (EvidenceRef, error) {
	kind, path, ok := strings.Cut(strings.TrimSpace(value), ":")
	if !ok {
		return EvidenceRef{}, errors.New("evidence_ref must use <kind>:<path> format")
	}
	ref := EvidenceRef{
		Kind: strings.TrimSpace(kind),
		Path: normalizeRepoRelativePath(path),
	}
	if err := validateEvidenceRef(ref); err != nil {
		return EvidenceRef{}, err
	}
	return ref, nil
}

func validateEvidenceRef(ref EvidenceRef) error {
	var errs []string
	if !allowedEvidenceKinds[ref.Kind] {
		errs = append(errs, fmt.Sprintf("kind must be one of %s", strings.Join(allowedEvidenceKindsList(), ", ")))
	}
	if err := validateRepoRelativePath(ref.Path); err != nil {
		errs = append(errs, fmt.Sprintf("path %q: %v", ref.Path, err))
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "; "))
	}
	return nil
}

func (r *Runtime) validateEvidenceTargets(refs []EvidenceRef) []string {
	var errs []string
	for _, ref := range refs {
		if err := r.validateEvidenceTarget(ref); err != nil {
			errs = append(errs, err.Error())
		}
	}
	return errs
}

func (r *Runtime) validateEvidenceTarget(ref EvidenceRef) error {
	if !fileExists(r.path(ref.Path)) {
		return fmt.Errorf("evidence_ref %s:%s does not exist", ref.Kind, ref.Path)
	}
	switch ref.Kind {
	case "attempt":
		if err := expectAttemptEvidencePath(ref.Path); err != nil {
			return fmt.Errorf("evidence_ref %s:%s: %v", ref.Kind, ref.Path, err)
		}
	case "judgment":
		if err := expectJudgmentEvidencePath(ref.Path); err != nil {
			return fmt.Errorf("evidence_ref %s:%s: %v", ref.Kind, ref.Path, err)
		}
	case "reflection":
		if err := expectReflectionEvidencePath(ref.Path); err != nil {
			return fmt.Errorf("evidence_ref %s:%s: %v", ref.Kind, ref.Path, err)
		}
	case "lesson":
		if err := expectLessonEvidencePath(ref.Path); err != nil {
			return fmt.Errorf("evidence_ref %s:%s: %v", ref.Kind, ref.Path, err)
		}
	case "doc":
		// doc 只要求文件真实存在且路径留在 repo 内；具体分类留给上层流程。
	}
	return nil
}

func (r *Runtime) validateContextSourceTarget(source ContextSource) error {
	if !fileExists(r.path(source.Path)) {
		return fmt.Errorf("context pack source does not exist: %s", source.Path)
	}
	switch source.Kind {
	case "wiki":
		if !strings.HasPrefix(source.Path, ".harness/wiki/") {
			return errors.New("wiki source must stay under .harness/wiki")
		}
	case "schema":
		if !strings.HasPrefix(source.Path, ".harness/schema/") {
			return errors.New("schema source must stay under .harness/schema")
		}
	case "skill":
		if !strings.HasPrefix(source.Path, ".harness/skills/stable/") {
			return errors.New("skill source must stay under .harness/skills/stable")
		}
	case "manifest":
		if !strings.HasPrefix(source.Path, ".harness/state/manifests/") {
			return errors.New("manifest source must stay under .harness/state/manifests")
		}
	}
	return nil
}

func normalizeRepoRelativePath(path string) string {
	path = filepath.ToSlash(strings.TrimSpace(path))
	path = strings.TrimPrefix(path, "./")
	return path
}

func validateRepoRelativePath(path string) error {
	path = normalizeRepoRelativePath(path)
	if path == "" {
		return errors.New("must not be empty")
	}
	if strings.HasPrefix(path, "/") {
		return errors.New("must be repo-relative, not absolute")
	}
	cleaned := filepath.ToSlash(filepath.Clean(path))
	if cleaned == "." || cleaned == "" {
		return errors.New("must not resolve to current directory")
	}
	if cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return errors.New("must stay inside the repo")
	}
	return nil
}

func joinChangedArtifact(kind, path string) string {
	return strings.TrimSpace(kind) + ":" + normalizeRepoRelativePath(path)
}

func splitChangedArtifact(value string) (string, string, error) {
	kind, path, ok := strings.Cut(strings.TrimSpace(value), ":")
	if !ok {
		return "", "", errors.New("changed_artifact must use <kind>:<path> format")
	}
	kind = strings.TrimSpace(kind)
	path = normalizeRepoRelativePath(path)
	if kind == "" {
		return "", "", errors.New("changed_artifact kind is required")
	}
	if path == "" {
		return "", "", errors.New("changed_artifact path is required")
	}
	return kind, path, nil
}

func expectAttemptEvidencePath(path string) error {
	if !strings.HasPrefix(path, attemptsRoot+"/") {
		return fmt.Errorf("attempt evidence must stay under %s", attemptsRoot)
	}
	if filepath.Ext(path) != ".json" {
		return errors.New("attempt evidence must point to a .json file")
	}
	if filepath.Base(filepath.Dir(path)) == judgmentsDirName {
		return errors.New("attempt evidence must not point into the judgments directory")
	}
	return nil
}

func expectJudgmentEvidencePath(path string) error {
	if !strings.HasPrefix(path, attemptsRoot+"/") {
		return fmt.Errorf("judgment evidence must stay under %s", attemptsRoot)
	}
	if filepath.Ext(path) != ".json" {
		return errors.New("judgment evidence must point to a .json file")
	}
	if filepath.Base(filepath.Dir(path)) != judgmentsDirName {
		return errors.New("judgment evidence must point into the judgments directory")
	}
	return nil
}

func expectReflectionEvidencePath(path string) error {
	if path == ReflectionsManifestPath {
		return nil
	}
	if strings.HasPrefix(path, lessonsRoot+"/") && filepath.Ext(path) == ".md" {
		return nil
	}
	return fmt.Errorf("reflection evidence must point to %s or a lesson page under %s", ReflectionsManifestPath, lessonsRoot)
}

func expectLessonEvidencePath(path string) error {
	if !strings.HasPrefix(path, lessonsRoot+"/") {
		return fmt.Errorf("lesson evidence must stay under %s", lessonsRoot)
	}
	if filepath.Ext(path) != ".md" {
		return errors.New("lesson evidence must point to a .md file")
	}
	return nil
}

func (r *Runtime) selectContextSources(terms map[string]bool, backendRole string) ([]ContextSource, error) {
	var sources []ContextSource
	groups := []struct {
		root string
		kind string
	}{
		{root: ".harness/wiki", kind: "wiki"},
		{root: ".harness/schema", kind: "schema"},
		{root: ".harness/skills/stable", kind: "skill"},
		{root: ".harness/state/manifests", kind: "manifest"},
	}

	for _, group := range groups {
		selected, err := r.selectSourcesFromRoot(group.root, group.kind, terms, backendRole)
		if err != nil {
			return nil, err
		}
		sources = append(sources, selected...)
	}
	sort.Slice(sources, func(i, j int) bool {
		if sources[i].Kind == sources[j].Kind {
			return sources[i].Path < sources[j].Path
		}
		return sources[i].Kind < sources[j].Kind
	})
	return sources, nil
}

func (r *Runtime) selectSourcesFromRoot(root, kind string, terms map[string]bool, backendRole string) ([]ContextSource, error) {
	var sources []ContextSource
	walkErr := filepath.WalkDir(r.path(root), func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		ext := filepath.Ext(path)
		if ext != ".md" && ext != ".jsonl" {
			return nil
		}
		rel, err := filepath.Rel(r.Root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		content := string(data)
		if !shouldIncludeContextSource(kind, rel, content, terms, backendRole) {
			return nil
		}
		source := ContextSource{
			Kind:    kind,
			Path:    rel,
			Summary: summarizeContextSource(rel, content),
			Content: content,
		}
		if err := validateContextSource(source); err != nil {
			return err
		}
		sources = append(sources, source)
		return nil
	})
	if walkErr != nil {
		return nil, fmt.Errorf("select context sources from %s: %w", root, walkErr)
	}
	return sources, nil
}

func shouldIncludeContextSource(kind, path, content string, terms map[string]bool, backendRole string) bool {
	if filepath.Base(path) == "index.md" {
		return false
	}
	lowerPath := strings.ToLower(path)
	lowerContent := strings.ToLower(content)
	switch kind {
	case "schema":
		role := strings.ToLower(strings.TrimSpace(backendRole))
		if role != "" && strings.Contains(lowerPath, role) {
			return true
		}
		return contextMatchCount(lowerPath, "", terms) > 0
	case "manifest":
		return filepath.Base(path) == "tasks.jsonl"
	case "skill":
		// Stable skills are intentionally conservative: a generic word in the
		// body must not activate a skill. Path/name matches are the explicit load signal.
		return contextMatchCount(lowerPath, "", terms) > 0
	default:
		return contextMatchCount(lowerPath, lowerContent, terms) > 0
	}
}

func contextTerms(task TaskSpec) map[string]bool {
	values := []string{task.Goal, task.BackendRole}
	values = append(values, task.Constraints...)
	stopwords := map[string]bool{
		"a": true, "an": true, "and": true, "for": true, "from": true, "into": true,
		"load": true, "loading": true, "of": true, "runs": true, "skill": true,
		"skills": true, "stable": true, "the": true, "to": true, "with": true,
	}
	terms := map[string]bool{}
	for _, value := range values {
		for _, token := range strings.Fields(nonSlugChars.ReplaceAllString(strings.ToLower(value), " ")) {
			if len(token) < 3 || stopwords[token] {
				continue
			}
			terms[token] = true
		}
	}
	return terms
}

func contextMatchCount(path, content string, terms map[string]bool) int {
	count := 0
	for term := range terms {
		if strings.Contains(path, term) || strings.Contains(content, term) {
			count++
		}
	}
	return count
}

func summarizeContextSource(path, content string) string {
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(strings.TrimPrefix(line, "#"))
		if line != "" {
			return line
		}
	}
	return filepath.Base(path)
}

func renderLessonMarkdown(reflection ReflectionNote) string {
	// Markdown lesson 不是结构化记录的替代品，而是给人类维护者阅读、引用和二次编辑的视图层。
	// JSON 保证机器稳定消费；Markdown 保证经验能进入 wiki 工作流。
	return fmt.Sprintf(`# Lesson: %s

- Reflection ID: %s
- Task ID: %s
- Failure Mode: %s
- Scope: %s
- Created At: %s

## Evidence

%s

## Lesson

%s

## Recommended Fix

%s
`, reflection.ReflectionID, reflection.ReflectionID, reflection.TaskID, reflection.FailureMode, reflection.Scope, reflection.CreatedAt.Format(time.RFC3339), reflection.Evidence, reflection.Lesson, reflection.RecommendedFix)
}

func renderPolicyCandidateMarkdown(candidate PolicyCandidate) string {
	var evidenceLines strings.Builder
	for _, ref := range candidate.EvidenceRefs {
		evidenceLines.WriteString(fmt.Sprintf("- %s: %s\n", ref.Kind, ref.Path))
	}
	return fmt.Sprintf(`# Policy Candidate: %s

- Candidate ID: %s
- Changed Artifact: %s
- Gate Status: %s
- Created At: %s

## Expected Gain

%s

## Sandbox Result

%s

## Evidence Refs

%s
`, candidate.CandidateID, candidate.CandidateID, candidate.ChangedArtifact, candidate.GateStatus, candidate.CreatedAt.Format(time.RFC3339), candidate.ExpectedGain, candidate.SandboxResult, evidenceLines.String())
}

func renderPolicyReviewSnapshotMarkdown(snapshot PolicyReviewSnapshot) string {
	var evidenceLines strings.Builder
	for _, ref := range snapshot.EvidenceRefs {
		evidenceLines.WriteString(fmt.Sprintf("- %s: %s\n", ref.Kind, ref.Path))
	}
	return fmt.Sprintf(`# Policy Review Snapshot: %s

- Snapshot ID: %s
- Candidate ID: %s
- Changed Artifact: %s
- Gate Status: %s
- Reviewer: %s
- Created At: %s

## Expected Gain

%s

## Sandbox Result

%s

## Evidence Refs

%s

## Notes

%s
`, snapshot.SnapshotID, snapshot.SnapshotID, snapshot.CandidateID, snapshot.ChangedArtifact, snapshot.GateStatus, snapshot.Reviewer, snapshot.CreatedAt.Format(time.RFC3339), snapshot.ExpectedGain, snapshot.SandboxResult, evidenceLines.String(), snapshot.Notes)
}

func renderPolicyGateDecisionMarkdown(decision PolicyGateDecision, snapshot PolicyReviewSnapshot) string {
	return fmt.Sprintf(`# Policy Gate Decision: %s

- Decision ID: %s
- Snapshot ID: %s
- Candidate ID: %s
- Decision: %s
- Decider: %s
- Created At: %s

## Rationale

%s

## Frozen Review Input

- Changed Artifact: %s
- Gate Status At Review: %s
- Review Snapshot Path: %s
`, decision.DecisionID, decision.DecisionID, decision.SnapshotID, decision.CandidateID, decision.Decision, decision.Decider, decision.CreatedAt.Format(time.RFC3339), decision.Rationale, snapshot.ChangedArtifact, snapshot.GateStatus, snapshot.SnapshotPath)
}

func renderContextPackPrompt(pack ContextPack) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Harness Context Pack\n\n")
	fmt.Fprintf(&b, "Task ID: %s\n", pack.Task.TaskID)
	fmt.Fprintf(&b, "Goal: %s\n", pack.Task.Goal)
	fmt.Fprintf(&b, "Workdir: %s\n", pack.Task.Workdir)
	fmt.Fprintf(&b, "Backend Role: %s\n\n", pack.Task.BackendRole)
	if len(pack.Task.Constraints) > 0 {
		fmt.Fprintf(&b, "## Constraints\n\n")
		for _, constraint := range pack.Task.Constraints {
			fmt.Fprintf(&b, "- %s\n", constraint)
		}
		fmt.Fprintf(&b, "\n")
	}
	fmt.Fprintf(&b, "## Loaded Sources\n\n")
	if len(pack.Sources) == 0 {
		fmt.Fprintf(&b, "- No local memory, schema, manifest, or stable skill sources matched this task.\n")
	} else {
		for _, source := range pack.Sources {
			fmt.Fprintf(&b, "- %s: %s — %s\n", source.Kind, source.Path, source.Summary)
		}
	}
	fmt.Fprintf(&b, "\n## Runtime Boundary\n\n")
	fmt.Fprintf(&b, "Use only the files explicitly listed in this context pack. Stable skills are inert unless listed as skill sources here.\n")
	fmt.Fprintf(&b, "This pack is input material only; it does not run Codex, Claude, or codeagent-wrapper.\n")
	return b.String()
}
