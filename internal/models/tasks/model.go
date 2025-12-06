package tasks

import (
	"time"
	taskstatus "todo/internal/models/taskStatus"
)

type Task struct {
	ID       int64
	Title    string                `binding:"required"`
	Status   taskstatus.StatusCode `binding:"required"`
	DateTime time.Time             `binding:"required"`
}
