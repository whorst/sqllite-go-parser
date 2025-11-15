package main

import (
	"fmt"
	"github.com/codecrafters-io/sqlite-starter-go/app/infrastrcture"
	"github.com/codecrafters-io/sqlite-starter-go/app/models"
	"io"
	"log"
	"os"
	"strings"
	// Available if you need it!
	// "github.com/xwb1989/sqlparser"
)

// Usage: your_program.sh sample.db .dbinfo
func main() {
	defer recover()
	databaseFilePath := os.Args[1]
	command := os.Args[2]
	header := make([]byte, 4096)
	allWords := strings.Fields(command)
	if len(allWords) >= 4 {
		if allWords[1] == "COUNT(*)" {
			command = "query_count"
		} else {
			command = "query_column"
		}
	}

	readDatabaseFile(databaseFilePath, header)
	databaseInfo := infrastrcture.GetDatabaseInfo(&header)

	switch command {
	case ".dbinfo":
		fmt.Printf("database page size: %v\n", databaseInfo.PageSize)
		fmt.Printf("number of tables: %v\n", databaseInfo.TableAmount)

	case ".tables":
		infrastrcture.ReadSqlLitePage(&databaseInfo, databaseInfo.TableAmount, &header)
		infrastrcture.ReadCells(&databaseInfo, header)
		for index := range databaseInfo.Records {
			if databaseInfo.Records[index].ColumnInfo[2] == "sqlite_sequence" {
				continue
			}
			fmt.Printf("%s ", databaseInfo.Records[index].ColumnInfo[2])
		}
	case "query_count":
		table := allWords[3]
		infrastrcture.ReadSqlLitePage(&databaseInfo, databaseInfo.TableAmount, &header)
		infrastrcture.ReadCells(&databaseInfo, header)
		var record = databaseInfo.GetRecord(table)
		if record == nil {
			panic("help")
		}
		rootpage := record.GetRootPage()
		// We only need to read one page, starting at the correct offset
		pageHeader := make([]byte, databaseInfo.PageSize)
		readDatabaseFileAtOffset(databaseFilePath, pageHeader, int64(databaseInfo.PageSize)*(int64(rootpage)-1))
		bTreePage := infrastrcture.GetBTreePage(pageHeader, databaseInfo, *record)
		fmt.Println(len(bTreePage.Cells))

	case "query_column":
		tableToFind := allWords[3]
		columnToFind := allWords[1]
		var record *models.Record
		var column *models.Column

		infrastrcture.ReadSqlLitePage(&databaseInfo, databaseInfo.TableAmount, &header)
		infrastrcture.ReadCells(&databaseInfo, header)
		record = databaseInfo.GetRecord(tableToFind)
		if record == nil {
			return
		}
		fmt.Println(">>>>>>>>>>> Table Name ", record.GetTableName())
		fmt.Printf(">>>>>>>>>>> ColumnInfo length: %d\n", len(record.ColumnInfo))
		if len(record.ColumnInfo) > 0 {
			fmt.Printf(">>>>>>>>>>> Last ColumnInfo (CREATE statement): %s\n", record.GetCreateStatement())
		}
		columns := record.GetColumns()
		fmt.Printf(">>>>>>>>>>> GetColumns returned %d columns\n", len(columns))
		for _, col := range columns {
			fmt.Printf(">>>>>>>>>>> Column %+v \n", col)
		}

		column = record.GetColumn(columnToFind)
		if column == nil {
			return
		}

		rootpage := record.GetRootPage()
		// We only need to read one page, starting at the correct offset
		pageHeader := make([]byte, databaseInfo.PageSize)
		readDatabaseFileAtOffset(databaseFilePath, pageHeader, int64(databaseInfo.PageSize)*(int64(rootpage)-1))
		page := infrastrcture.GetBTreePage(pageHeader, databaseInfo, *record)
		page.PrintValuesOfColumn(*column)

	default:
		fmt.Println("Unknown command", command)
		os.Exit(1)
	}
}

func readDatabaseFile(databaseFilePath string, header []byte) {
	readDatabaseFileAtOffset(databaseFilePath, header, 0)
}

func readDatabaseFileAtOffset(databaseFilePath string, header []byte, offset int64) {
	databaseFile, err := os.Open(databaseFilePath)
	if err != nil {
		log.Fatal(err)
	}
	defer databaseFile.Close()

	// Seek to the correct offset
	_, err = databaseFile.Seek(offset, 0)
	if err != nil {
		log.Fatal(err)
	}

	// Read the full buffer - use io.ReadFull to ensure we read exactly len(header) bytes
	_, err = io.ReadFull(databaseFile, header)
	if err != nil {
		// If we can't read a full page, that's an error
		log.Fatal(err)
	}
}
