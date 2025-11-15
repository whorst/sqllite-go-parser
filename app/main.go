package main

import (
	"fmt"
	"github.com/codecrafters-io/sqlite-starter-go/app/commands"
	"github.com/codecrafters-io/sqlite-starter-go/app/infrastrcture"
	"log"
	"os"
)

// Usage: your_program.sh sample.db .dbinfo
func main() {
	defer recover()
	
	if len(os.Args) < 3 {
		log.Fatal("Usage: program <database_file> <command>")
	}
	
	databaseFilePath := os.Args[1]
	command := commands.ParseCommand(os.Args[2])

	// Read database header to get page size, then read first page
	databaseInfo := infrastrcture.ReadDatabase(databaseFilePath)

	switch command {
	case ".dbinfo":
		commands.HandleDatabaseInfo(databaseInfo)

	case ".tables":
		commands.HandleListTables(databaseInfo, databaseFilePath)

	case "query_count":
		commands.HandleCountQuery(databaseInfo, databaseFilePath, os.Args[2])

	case "query_column":
		commands.HandleColumnQuery(databaseInfo, databaseFilePath, os.Args[2])

	default:
		fmt.Println("Unknown command", command)
		os.Exit(1)
	}
}
