package commands

import (
	"fmt"
	"github.com/codecrafters-io/sqlite-starter-go/app/infrastrcture"
	"github.com/codecrafters-io/sqlite-starter-go/app/infrastrcture/fileio"
	"github.com/codecrafters-io/sqlite-starter-go/app/models"
	"strings"
)

// HandleDatabaseInfo prints database metadata
func HandleDatabaseInfo(databaseInfo models.DatabaseInfo) {
	fmt.Printf("database page size: %v\n", databaseInfo.PageSize)
	fmt.Printf("number of tables: %v\n", databaseInfo.TableAmount)
}

// HandleListTables lists all tables in the database
func HandleListTables(databaseInfo models.DatabaseInfo, filePath string) {
	firstPage := fileio.ReadPageAtOffset(filePath, 0, databaseInfo.PageSize)

	infrastrcture.GetRecordsOfSqlLitePage(&databaseInfo, databaseInfo.TableAmount, &firstPage)
	infrastrcture.GetCellsOfRecords(&databaseInfo, firstPage)

	for _, record := range databaseInfo.Records {
		tableName := record.ColumnInfo[2]
		if tableName != "sqlite_sequence" {
			fmt.Printf("%s ", tableName)
		}
	}
	fmt.Println()
}

// HandleCountQuery handles SELECT COUNT(*) queries
func HandleCountQuery(databaseInfo models.DatabaseInfo, filePath string, query string) {
	words := strings.Fields(query)
	if len(words) < 4 {
		return
	}
	tableName := words[3]

	record := infrastrcture.FindTableRecord(databaseInfo, filePath, tableName)
	if record == nil {
		return
	}

	page := infrastrcture.ReadTablePage(filePath, databaseInfo, *record)
	fmt.Println(len(page.Cells))
}

// HandleColumnQuery handles SELECT column FROM table queries
func HandleColumnQuery(databaseInfo models.DatabaseInfo, filePath string, query string) {
	words := strings.Fields(query)
	if len(words) < 4 {
		return
	}

	tableName := words[3]
	columnName := words[1]

	record := infrastrcture.FindTableRecord(databaseInfo, filePath, tableName)
	if record == nil {
		return
	}

	column := record.GetColumn(columnName)
	if column == nil {
		return
	}

	page := infrastrcture.ReadTablePage(filePath, databaseInfo, *record)
	page.PrintValuesOfColumn(*column)
}
