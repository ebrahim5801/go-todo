package tasks

import (
	"fmt"
	"os"
	"text/tabwriter"
	"time"
)

var task Task

func GetTodoList() {
	results, err := All()
	if err != nil {
		panic(err)
	}

	w := tabwriter.NewWriter(os.Stdout, 20, 30, 1, ' ', tabwriter.Debug)
	fmt.Fprintln(w, "ID\tTitle\tCreatedAt")
	for _, value := range results {
		fmt.Fprintf(w, "%d\t%s\t%s\n",
			value.ID,
			value.Title,
			value.DateTime.Format("2006-01-02 15:04:05"),
		)
	}
	w.Flush()
}

func Create(title string) error {
	task.Status = 1
	task.DateTime = time.Now()
	task.Title = title
	return task.Save()
}

func UpdateTask(id int64, title string) error {
	task.ID = id
	task.Title = title
	return task.Update()
}

func DeleteTask(id int64) error {
	task.ID = id
	return task.Delete()
}
