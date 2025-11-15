package commands

import (
	"fmt"
	"github.com/codecrafters-io/sqlite-starter-go/app/infrastrcture"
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
	firstPage := infrastrcture.ReadPageAtOffset(filePath, 0, databaseInfo.PageSize)

	infrastrcture.ParseSchemaRecords(&databaseInfo, databaseInfo.TableAmount, &firstPage)
	infrastrcture.ParseRecordCellData(&databaseInfo, firstPage)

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

// HandleColumnQuery handles SELECT column(s) FROM table queries
func HandleColumnQuery(databaseInfo models.DatabaseInfo, filePath string, query string) {
	// Parse the query to extract column names and table name
	// Format: "SELECT col1, col2, ... FROM table"
	upperQuery := strings.ToUpper(query)
	selectIdx := strings.Index(upperQuery, "SELECT")
	fromIdx := strings.Index(upperQuery, "FROM")
	
	if selectIdx == -1 || fromIdx == -1 || fromIdx <= selectIdx {
		return
	}
	
	// Extract the column list (between SELECT and FROM)
	columnList := strings.TrimSpace(query[selectIdx+6 : fromIdx])
	tableName := strings.TrimSpace(query[fromIdx+4:])
	
	// Split column names by comma
	columnNames := []string{}
	for _, col := range strings.Split(columnList, ",") {
		col = strings.TrimSpace(col)
		if col != "" {
			columnNames = append(columnNames, col)
		}
	}
	
	if len(columnNames) == 0 {
		return
	}

	record := infrastrcture.FindTableRecord(databaseInfo, filePath, tableName)
	if record == nil {
		return
	}

	// Get all requested columns
	columns := []models.Column{}
	for _, columnName := range columnNames {
		column := record.GetColumn(columnName)
		if column == nil {
			return // Return early if any column is not found
		}
		columns = append(columns, *column)
	}

	page := infrastrcture.ReadTablePage(filePath, databaseInfo, *record)
	
	// If only one column, use the single column method for backward compatibility
	if len(columns) == 1 {
		page.PrintValuesOfColumn(columns[0])
	} else {
		page.PrintValuesOfColumns(columns)
	}
}
