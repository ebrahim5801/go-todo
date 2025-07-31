package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"todo/internal/models/tasks"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "todo",
	Short: "A simple CLI application for todo list",
	Run: func(cmd *cobra.Command, args []string) {
		reader := bufio.NewReader(os.Stdin)
		fmt.Println(cmd.Short)
		for {
			fmt.Println("Choose action: ")
			fmt.Println("1- List all tasks: ")
			fmt.Println("2- Add new task: ")
			fmt.Println("3- Update task: ")
			fmt.Println("4- Delete task: ")
			fmt.Println("0- Exit: ")

			input, err := reader.ReadString('\n')
			if err != nil {
				fmt.Fprintln(os.Stderr, "Error reading input:", err)
				continue
			}
			input = strings.TrimSpace(input)
			if input == "0" {
				fmt.Println("Goodbye!")
				break
			}

			if input == "1" {
				tasks.GetTodoList()
				continue
			}

			if input == "2" {
				fmt.Println("Enter task title: ")
				title, err := reader.ReadString('\n')
				if err != nil {
					fmt.Fprintln(os.Stderr, "Error reading input:", err)
					continue
				}
				title = strings.TrimSpace(title)
				err = tasks.Create(title)
				if err != nil {
					fmt.Fprintln(os.Stderr, "Error adding new task:", err)
					continue
				}
				fmt.Println("Task saved successfully")
			}

			if input == "3" {
				fmt.Println("Enter task id: ")
				id, err := reader.ReadString('\n')
				if err != nil {
					fmt.Fprintln(os.Stderr, "Error reading input:", err)
					continue
				}
				stringId := strings.TrimSpace(id)

				intgerId, err := strconv.ParseInt(stringId, 10, 64)
				if err != nil {
					fmt.Fprintln(os.Stderr, "Invalid number, please try again.")
					continue
				}

				fmt.Println("Enter new title: ")
				title, err := reader.ReadString('\n')
				if err != nil {
					fmt.Fprintln(os.Stderr, "Error reading input:", err)
					continue
				}
				title = strings.TrimSpace(title)

				err = tasks.UpdateTask(intgerId, title)
				if err != nil {
					fmt.Fprintln(os.Stderr, "Error updating task:", err)
					continue
				}
				fmt.Println("Task updated successfully")
			}

			if input == "4" {
				fmt.Println("Enter task id: ")
				id, err := reader.ReadString('\n')
				if err != nil {
					fmt.Fprintln(os.Stderr, "Error reading input:", err)
					continue
				}
				stringId := strings.TrimSpace(id)

				intgerId, err := strconv.ParseInt(stringId, 10, 64)
				if err != nil {
					fmt.Fprintln(os.Stderr, "Invalid number, please try again.")
					continue
				}

				err = tasks.DeleteTask(intgerId)
				if err != nil {
					fmt.Fprintln(os.Stderr, "Error deleting task:", err)
					continue
				}
				fmt.Println("Task deleted successfully")
			}
		}
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	// Here you will define your flags and configuration settings.
	// Cobra supports persistent flags, which, if defined here,
	// will be global for your application.

	// rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.todo.yaml)")

	// Cobra also supports local flags, which will only run
	// when this action is called directly.
	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
