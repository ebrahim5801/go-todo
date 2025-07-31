package taskstatus

import (
	"fmt"
	"os"
	"text/tabwriter"
)

var status Status

func GetList(taskId int64) {
	results, err := All(taskId)
	if err != nil {
		panic(err)
	}

	w := tabwriter.NewWriter(os.Stdout, 20, 30, 1, ' ', tabwriter.Debug)
	fmt.Fprintln(w, "ID\tTask Title\tStatus\tCreatedAt")
	for _, value := range results {
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\n",
			value.ID,
			value.TaskTitle,
			value.Status.String(),
			value.DateTime.Format("2006-01-02 15:04:05"),
		)
	}
	w.Flush()
}

func Finish(id int64) error {
	status.TaskId = id
	return status.FinishTask()
}
