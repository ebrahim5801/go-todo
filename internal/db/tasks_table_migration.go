package db

func CreateTasksTable() {
	createTasksTableQuery := `
	CREATE TABLE IF NOT EXISTS tasks (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		dateTime DATETIME NOT NULL
	)
	`
	var err error
	_, err = DB.Exec(createTasksTableQuery)

	if err != nil {
		panic("Could not create tasks table")
	}
}

func CreateTaskLogsTable() {
	createTasksLogTableQuery := `
	CREATE TABLE IF NOT EXISTS task_logs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		task_id INTEGER NOT NULL,
		status TINYINTEGER NOT NULL,
		dateTime DATATIME NOT NULL,
		FOREIGN KEY(task_id) REFERENCES tasks(id)
	)
	`

	_, err := DB.Exec(createTasksLogTableQuery)

	if err != nil {
		panic("Could not create task logs table")
	}
}
