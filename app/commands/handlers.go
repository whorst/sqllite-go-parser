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

// HandleColumnQuery handles SELECT column(s) FROM table [WHERE ...] queries
func HandleColumnQuery(databaseInfo models.DatabaseInfo, filePath string, query string) {
	// Parse the query to extract column names, table name, and WHERE clause
	// Format: "SELECT col1, col2, ... FROM table [WHERE column = 'value']"
	upperQuery := strings.ToUpper(query)
	selectIdx := strings.Index(upperQuery, "SELECT")
	fromIdx := strings.Index(upperQuery, "FROM")
	whereIdx := strings.Index(upperQuery, "WHERE")

	if selectIdx == -1 || fromIdx == -1 || fromIdx <= selectIdx {
		return
	}

	// Extract the column list (between SELECT and FROM)
	columnList := strings.TrimSpace(query[selectIdx+6 : fromIdx])

	// Extract table name (between FROM and WHERE, or FROM to end)
	var tableName string
	if whereIdx != -1 && whereIdx > fromIdx {
		tableName = strings.TrimSpace(query[fromIdx+4 : whereIdx])
	} else {
		tableName = strings.TrimSpace(query[fromIdx+4:])
	}

	// Parse WHERE clause if present
	var whereClause *models.WhereClause
	if whereIdx != -1 && whereIdx > fromIdx {
		whereClause = parseWhereClause(query[whereIdx+5:])
	}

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

	// TODO: Apply WHERE clause filtering here using whereClause
	// The whereClause variable contains the parsed WHERE clause information:
	// - whereClause.Column: the column name to filter on
	// - whereClause.Operator: the comparison operator (e.g., "=")
	// - whereClause.Value: the value to compare against
	_ = whereClause // Suppress unused variable warning - will be used for filtering

	// If only one column, use the single column method for backward compatibility
	if len(columns) == 1 {
		page.PrintValuesOfColumn(columns[0], whereClause)
	} else {
		page.PrintValuesOfColumns(columns, whereClause)
	}
}

// parseWhereClause parses a WHERE clause string and extracts column, operator, and value
// Example: "color = 'Yellow'" -> WhereClause{Column: "color", Operator: "=", Value: "Yellow"}
func parseWhereClause(whereClauseStr string) *models.WhereClause {
	whereClauseStr = strings.TrimSpace(whereClauseStr)
	if whereClauseStr == "" {
		return nil
	}

	// Find the operator (currently only supporting "=")
	// Look for " = " with spaces, or "=" without spaces
	equalIdx := strings.Index(whereClauseStr, " = ")
	if equalIdx == -1 {
		equalIdx = strings.Index(whereClauseStr, "=")
		if equalIdx == -1 {
			return nil
		}
	}

	// Extract column name (before the operator)
	column := strings.TrimSpace(whereClauseStr[:equalIdx])

	// Extract value (after the operator)
	valuePart := strings.TrimSpace(whereClauseStr[equalIdx+1:])

	// Remove quotes if present (single or double)
	value := valuePart
	if len(value) >= 2 {
		if (value[0] == '\'' && value[len(value)-1] == '\'') ||
			(value[0] == '"' && value[len(value)-1] == '"') {
			value = value[1 : len(value)-1]
		}
	}

	return &models.WhereClause{
		Column:   column,
		Operator: "=",
		Value:    value,
	}
}
