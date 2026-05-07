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

	attemptsRoot = ".harness/raw/runs"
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
	return file.Close()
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
		if entry.IsDir() || filepath.Ext(path) != ".json" {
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

func allowedStatuses() []string {
	statuses := make([]string, 0, len(allowedAttemptStatuses))
	for status := range allowedAttemptStatuses {
		statuses = append(statuses, status)
	}
	sort.Strings(statuses)
	return statuses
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
