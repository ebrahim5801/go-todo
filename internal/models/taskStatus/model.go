package taskstatus

import (
	"time"
)

type StatusCode int8

type Status struct {
	ID        int64
	TaskId    int64      `binding:"required"`
	Status    StatusCode `binding:"required"`
	DateTime  time.Time  `binding:"required"`
	TaskTitle string
}

const (
	StatusNew StatusCode = iota + 1
	StatusStarted
	StatusDone
)

func (s StatusCode) String() string {
	switch s {
	case StatusNew:
		return "new"
	case StatusStarted:
		return "pending"
	case StatusDone:
		return "done"
	}
	return "unknown"
}
