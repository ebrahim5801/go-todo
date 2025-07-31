package tasks

import (
	"database/sql"
	"todo/internal/db"
)

func (t Task) Save() error {
	taskQuery := `
 	INSERT INTO tasks(title, dateTime)
	VALUES (?, ?)
	`
	stmt, err := db.DB.Prepare(taskQuery)

	if err != nil {
		return err
	}

	defer stmt.Close()

	result, err := stmt.Exec(t.Title, t.DateTime)

	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	t.ID = id

	logQuery := `
	INSERT INTO task_logs(task_id, status, dateTime)
	VALUES (?, ?, ?)
	`

	stmt, err = db.DB.Prepare(logQuery)
	if err != nil {
		return err
	}

	_, err = stmt.Exec(t.ID, t.Status, t.DateTime)
	if err != nil {
		return err
	}

	return err
}

func All() ([]Task, error) {
	query := "SELECT * FROM tasks"
	rows, err := db.DB.Query(query)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var tasks []Task

	for rows.Next() {
		var task Task
		task.Status = 1
		err := rows.Scan(&task.ID, &task.Title, &task.DateTime)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	return tasks, nil
}

func (t *Task) Exists() (bool, error) {
	var id int64
	err := db.DB.
		QueryRow("SELECT id FROM tasks WHERE id = ?", t.ID).
		Scan(&id)

	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func (t Task) Update() error {
	_, err := t.Exists()
	if err != nil {
		return err
	}

	query := `
 	UPDATE tasks
	SET
	title = ?
	WHERE
	id = ?
	`
	stmt, err := db.DB.Prepare(query)

	if err != nil {
		return err
	}

	defer stmt.Close()

	_, err = stmt.Exec(t.Title, t.ID)

	if err != nil {
		return err
	}
	return nil
}

func (t *Task) Delete() error {
	_, err := t.Exists()
	if err != nil {
		return err
	}

	query := `
 	DELETE from tasks
	WHERE
	id = ?
	`
	stmt, err := db.DB.Prepare(query)

	if err != nil {
		return err
	}

	defer stmt.Close()

	_, err = stmt.Exec(t.ID)

	if err != nil {
		return err
	}
	return nil
}
