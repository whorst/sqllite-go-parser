package main

import (
	"fmt"
	"github.com/codecrafters-io/sqlite-starter-go/app/infrastrcture"
	"log"
	"os"
	// Available if you need it!
	// "github.com/xwb1989/sqlparser"
)

// Usage: your_program.sh sample.db .dbinfo
func main() {
	databaseFilePath := os.Args[1]
	command := os.Args[2]
	header := make([]byte, 4096)

	switch command {
	case ".dbinfo":
		readDatabaseFile(databaseFilePath, header)
		databaseInfo := infrastrcture.GetDatabaseInfo(&header)
		fmt.Printf("database page size: %v\n", databaseInfo.PageSize)
		fmt.Printf("number of tables: %v\n", databaseInfo.TableAmount)

	case ".tables":
		readDatabaseFile(databaseFilePath, header)

		databaseInfo := infrastrcture.GetDatabaseInfo(&header)
		infrastrcture.ReadSqlLitePage(&databaseInfo, databaseInfo.TableAmount, &header)
		infrastrcture.ReadCells(&databaseInfo, header)
		for index := range databaseInfo.Records {
			if databaseInfo.Records[index].ColumnInfo[2] == "sqlite_sequence" {
				continue
			}
			fmt.Printf("%s ", databaseInfo.Records[index].ColumnInfo[2])
		}

	default:
		fmt.Println("Unknown command", command)
		os.Exit(1)
	}
}

func readDatabaseFile(databaseFilePath string, header []byte) {
	databaseFile, err := os.Open(databaseFilePath)
	if err != nil {
		log.Fatal(err)
	}
	_, err = databaseFile.Read(header)
	if err != nil {
		log.Fatal(err)
	}
}
