/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package main

import (
	"todo/cmd"
	"todo/internal/db"
)

func main() {
	db.InitDB()
	cmd.InitiateCli()
}
