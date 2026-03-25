// Package storage defines data models for eval-forge persistent storage.
package storage

import "time"

// Run represents a single evaluation run (one experiment).
type Run struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`      // human-readable label
	HarnessID string    `json:"harness_id"` // e.g. "swebench", "custom"
	Config    string    `json:"config"`    // JSON-encoded harness config
	CreatedAt time.Time `json:"created_at"`
	Tags      string    `json:"tags"` // comma-separated key=value pairs
}

// Task represents one task (problem) within a run.
type Task struct {
	ID     int64  `json:"id"`
	RunID  int64  `json:"run_id"`
	TaskID string `json:"task_id"` // benchmark-specific identifier
}

// Trial represents one attempt at a task.
type Trial struct {
	ID         int64         `json:"id"`
	TaskID     int64         `json:"task_id"`
	Attempt    int           `json:"attempt"` // 1-based
	Success    bool          `json:"success"`
	Score      float64       `json:"score"`    // continuous score if applicable
	DurationMs int64         `json:"duration_ms"`
	Output     string        `json:"output"`   // truncated stdout/stderr
	CreatedAt  time.Time     `json:"created_at"`
}

// RunSummary aggregates statistics for a run.
type RunSummary struct {
	RunID       int64   `json:"run_id"`
	NumTasks    int     `json:"num_tasks"`
	NumTrials   int     `json:"num_trials"`
	PassRate    float64 `json:"pass_rate"`
	PassAt1     float64 `json:"pass_at_1"`
	PassAt5     float64 `json:"pass_at_5"`
	PassAt10    float64 `json:"pass_at_10"`
	MeanScore   float64 `json:"mean_score"`
	IQMScore    float64 `json:"iqm_score"`
}
