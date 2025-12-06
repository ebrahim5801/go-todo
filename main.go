package main

import (
	"todo/cmd"
	"todo/internal/db"
)

func main() {
	db.InitDB()
	cmd.InitiateCli()
}
