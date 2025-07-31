package taskstatus

import (
	"database/sql"
	"time"
	"todo/internal/db"
)

func All(taskId int64) ([]Status, error) {
	query := `
	SELECT task_logs.id, task_logs.status, task_logs.dateTime, tasks.title FROM task_logs
	INNER JOIN tasks ON task_logs.task_id = tasks.id
	WHERE task_id = ?
	`
	rows, err := db.DB.Query(query, taskId)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var statuses []Status

	for rows.Next() {
		var status Status
		err := rows.Scan(&status.ID, &status.Status, &status.DateTime, &status.TaskTitle)
		if err != nil {
			return nil, err
		}
		statuses = append(statuses, status)
	}
	return statuses, nil
}

func (s *Status) Exists() (bool, error) {
	var id int64
	err := db.DB.
		QueryRow("SELECT id FROM task_logs WHERE id = ?", s.ID).
		Scan(&id)

	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func (s *Status) FinishTask() error {
	logQuery := `
	INSERT INTO task_logs(task_id, status, dateTime)
	VALUES (?, ?, ?)
	`

	stmt, err := db.DB.Prepare(logQuery)
	if err != nil {
		return err
	}

	_, err = stmt.Exec(s.TaskId, 2, time.Now())
	if err != nil {
		return err
	}

	return nil
}
