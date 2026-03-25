package storage

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/timholm/eval-forge/internal/stats"
	_ "modernc.org/sqlite"
)

// Store wraps a SQLite database and provides typed access to eval-forge data.
type Store struct {
	db *sql.DB
}

// Open opens (or creates) a SQLite database at path and runs schema migrations.
func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1) // SQLite does not support concurrent writers
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return s, nil
}

// Close closes the underlying database connection.
func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) migrate() error {
	schema := `
CREATE TABLE IF NOT EXISTS runs (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    name       TEXT NOT NULL,
    harness_id TEXT NOT NULL,
    config     TEXT NOT NULL DEFAULT '{}',
    created_at TEXT NOT NULL,
    tags       TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS tasks (
    id      INTEGER PRIMARY KEY AUTOINCREMENT,
    run_id  INTEGER NOT NULL REFERENCES runs(id),
    task_id TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS trials (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    task_id     INTEGER NOT NULL REFERENCES tasks(id),
    attempt     INTEGER NOT NULL,
    success     INTEGER NOT NULL DEFAULT 0,
    score       REAL NOT NULL DEFAULT 0,
    duration_ms INTEGER NOT NULL DEFAULT 0,
    output      TEXT NOT NULL DEFAULT '',
    created_at  TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_tasks_run_id  ON tasks(run_id);
CREATE INDEX IF NOT EXISTS idx_trials_task_id ON trials(task_id);
`
	_, err := s.db.Exec(schema)
	return err
}

// CreateRun inserts a new run and returns it with its assigned ID.
func (s *Store) CreateRun(r Run) (Run, error) {
	r.CreatedAt = time.Now().UTC()
	res, err := s.db.Exec(
		`INSERT INTO runs (name, harness_id, config, created_at, tags) VALUES (?,?,?,?,?)`,
		r.Name, r.HarnessID, r.Config, r.CreatedAt.Format(time.RFC3339), r.Tags,
	)
	if err != nil {
		return Run{}, err
	}
	id, _ := res.LastInsertId()
	r.ID = id
	return r, nil
}

// GetRun retrieves a run by ID.
func (s *Store) GetRun(id int64) (Run, error) {
	row := s.db.QueryRow(`SELECT id, name, harness_id, config, created_at, tags FROM runs WHERE id=?`, id)
	return scanRun(row)
}

// ListRuns returns all runs ordered by creation time descending.
func (s *Store) ListRuns() ([]Run, error) {
	rows, err := s.db.Query(`SELECT id, name, harness_id, config, created_at, tags FROM runs ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var runs []Run
	for rows.Next() {
		r, err := scanRunRow(rows)
		if err != nil {
			return nil, err
		}
		runs = append(runs, r)
	}
	return runs, rows.Err()
}

// CreateTask inserts a task record.
func (s *Store) CreateTask(t Task) (Task, error) {
	res, err := s.db.Exec(`INSERT INTO tasks (run_id, task_id) VALUES (?,?)`, t.RunID, t.TaskID)
	if err != nil {
		return Task{}, err
	}
	id, _ := res.LastInsertId()
	t.ID = id
	return t, nil
}

// CreateTrial inserts a trial record.
func (s *Store) CreateTrial(t Trial) (Trial, error) {
	t.CreatedAt = time.Now().UTC()
	successInt := 0
	if t.Success {
		successInt = 1
	}
	res, err := s.db.Exec(
		`INSERT INTO trials (task_id, attempt, success, score, duration_ms, output, created_at) VALUES (?,?,?,?,?,?,?)`,
		t.TaskID, t.Attempt, successInt, t.Score, t.DurationMs, t.Output, t.CreatedAt.Format(time.RFC3339),
	)
	if err != nil {
		return Trial{}, err
	}
	id, _ := res.LastInsertId()
	t.ID = id
	return t, nil
}

// RunSummaryFor computes aggregated statistics for a run.
func (s *Store) RunSummaryFor(runID int64) (RunSummary, error) {
	// Load all tasks and their trials for this run.
	rows, err := s.db.Query(`
		SELECT t.id, t.task_id, tr.success, tr.score, tr.attempt
		FROM tasks t
		JOIN trials tr ON tr.task_id = t.id
		WHERE t.run_id = ?
		ORDER BY t.id, tr.attempt
	`, runID)
	if err != nil {
		return RunSummary{}, err
	}
	defer rows.Close()

	type taskData struct {
		successes []bool
		scores    []float64
	}
	tasks := map[int64]*taskData{}
	taskOrder := []int64{}

	for rows.Next() {
		var taskRowID int64
		var taskID string
		var success int
		var score float64
		var attempt int
		if err := rows.Scan(&taskRowID, &taskID, &success, &score, &attempt); err != nil {
			return RunSummary{}, err
		}
		if _, ok := tasks[taskRowID]; !ok {
			tasks[taskRowID] = &taskData{}
			taskOrder = append(taskOrder, taskRowID)
		}
		tasks[taskRowID].successes = append(tasks[taskRowID].successes, success == 1)
		tasks[taskRowID].scores = append(tasks[taskRowID].scores, score)
	}
	if err := rows.Err(); err != nil {
		return RunSummary{}, err
	}

	if len(tasks) == 0 {
		return RunSummary{RunID: runID}, nil
	}

	successes1 := make([]int, len(taskOrder))
	totals1 := make([]int, len(taskOrder))
	allScores := []float64{}

	for i, id := range taskOrder {
		td := tasks[id]
		c := 0
		for _, ok := range td.successes {
			if ok {
				c++
			}
		}
		successes1[i] = c
		totals1[i] = len(td.successes)
		allScores = append(allScores, td.scores...)
	}

	numTasks := len(taskOrder)
	numTrials := len(allScores)

	p1, _ := stats.PassAtKFromTrials(successes1, totals1, 1)
	p5, _ := stats.PassAtKFromTrials(successes1, totals1, 5)
	p10, _ := stats.PassAtKFromTrials(successes1, totals1, 10)

	meanScore := 0.0
	for _, sc := range allScores {
		meanScore += sc
	}
	if numTrials > 0 {
		meanScore /= float64(numTrials)
	}
	iqm, _ := iqmScores(allScores)

	return RunSummary{
		RunID:     runID,
		NumTasks:  numTasks,
		NumTrials: numTrials,
		PassAt1:   p1,
		PassAt5:   p5,
		PassAt10:  p10,
		MeanScore: meanScore,
		IQMScore:  iqm,
	}, nil
}

// iqmScores returns the IQM of a score slice; falls back to mean for small slices.
func iqmScores(scores []float64) (float64, error) {
	if len(scores) == 0 {
		return 0, nil
	}
	if len(scores) < 4 {
		sum := 0.0
		for _, v := range scores {
			sum += v
		}
		return sum / float64(len(scores)), nil
	}
	return stats.IQM(scores)
}

func scanRun(row *sql.Row) (Run, error) {
	var r Run
	var createdAt string
	err := row.Scan(&r.ID, &r.Name, &r.HarnessID, &r.Config, &createdAt, &r.Tags)
	if err != nil {
		return Run{}, err
	}
	r.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	return r, nil
}

func scanRunRow(rows *sql.Rows) (Run, error) {
	var r Run
	var createdAt string
	err := rows.Scan(&r.ID, &r.Name, &r.HarnessID, &r.Config, &createdAt, &r.Tags)
	if err != nil {
		return Run{}, err
	}
	r.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	return r, nil
}
