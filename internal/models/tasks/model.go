package tasks

import (
	"time"
)

type Task struct {
	ID       int64
	Title    string    `binding:"required"`
	Status   int8      `binding:"required"`
	DateTime time.Time `binding:"required"`
}
