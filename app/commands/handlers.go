package commands

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/codecrafters-io/sqlite-starter-go/app/infrastrcture"
	"github.com/codecrafters-io/sqlite-starter-go/app/models"
	"github.com/codecrafters-io/sqlite-starter-go/app/pageprocessors"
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
	infrastrcture.ParseSchemaRecordData(&databaseInfo, firstPage)

	// Prints Table Structure
	for _, record := range databaseInfo.TableRecords {
		tableName := record.ColumnInfo[2]
		if tableName != "sqlite_sequence" {
			fmt.Printf("%s \n", tableName)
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

	record := infrastrcture.FindTableRecord(&databaseInfo, filePath, tableName)
	if record == nil {
		return
	}
	rootPage := record.GetRootPage()
	pageOffset := int64(databaseInfo.PageSize) * (int64(rootPage) - 1)

	request := &infrastrcture.ReadTablePageRequest{
		FilePath:      filePath,
		DatabaseInfo:  databaseInfo,
		TableRecord:   *record,
		WhereClause:   nil,
		ColumnsToFind: nil,
		PageOffset:    pageOffset,
	}
	page := infrastrcture.ReadTablePage(request)
	fmt.Println(len(page.BTreeLeafCells))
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
		whereClause = models.ParseWhereClause(query[whereIdx+5:])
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

	tablerecord := infrastrcture.FindTableRecord(&databaseInfo, filePath, tableName)
	if tablerecord == nil {
		return
	}

	// Get all requested columns
	columnsToFind := map[int]*models.SchemaColumnInfo{}
	for index, columnName := range columnNames {
		column := tablerecord.GetSchemaColumnByColumnName(columnName)
		if column == nil {
			return // Return early if any column is not found
		}
		columnsToFind[column.Position] = column
		column.QueryIndexOrder = index
	}

	whereClauseExists := whereClause != nil && whereClause.HasWhereClause()
	whereClauseColumnIsIndex := false

	if whereClauseExists {
		whereColumn := tablerecord.GetSchemaColumnByColumnName(whereClause.ColumnName)
		whereClause.SchemaColumnInfo = whereColumn
		_, whereClauseColumnIsIndex = databaseInfo.ColumnIndexes[whereClause.ColumnName]
	}

	idsToFind := []string{}
	if whereClauseExists && whereClauseColumnIsIndex {
		columnIndexTableRecord := databaseInfo.ColumnIndexes[whereClause.ColumnName]
		columnIndexTableRecord.IsIndex = true
		indexRootPage := columnIndexTableRecord.GetRootPage()
		pageOffset := int64(databaseInfo.PageSize) * (int64(indexRootPage) - 1)
		idsToFind = CallOperationIndex(databaseInfo, filePath, columnIndexTableRecord, whereClause, columnsToFind, pageOffset)
	}

	rootPage := tablerecord.GetRootPage()
	pageOffset := int64(databaseInfo.PageSize) * (int64(rootPage) - 1)

	if len(idsToFind) > 0 {
		for _, id := range idsToFind {
			newInt, _ := strconv.Atoi(id)
			CallOperationWithIds(databaseInfo, filePath, tablerecord, whereClause, columnsToFind, pageOffset, newInt)
		}
	} else {
		CallOperation(databaseInfo, filePath, tablerecord, whereClause, columnsToFind, pageOffset)

	}

}

// CallOperation processes table pages with WHERE clause filtering
func CallOperation(databaseInfo models.DatabaseInfo, filePath string, tablerecord *models.TableRecord, whereClause *models.WhereClause, columnsToFind map[int]*models.SchemaColumnInfo, pageOffset int64) {
	processor := &pageprocessors.DefaultTablePageProcessor{
		WhereClause:   whereClause,
		ColumnsToFind: columnsToFind,
		Tablerecord:   tablerecord,
	}
	traverseTablePages(databaseInfo, filePath, tablerecord, whereClause, columnsToFind, pageOffset, processor)
}

// CallOperationIndex processes index pages to find matching IDs
func CallOperationIndex(databaseInfo models.DatabaseInfo, filePath string, tablerecord *models.TableRecord, whereClause *models.WhereClause, columnsToFind map[int]*models.SchemaColumnInfo, pageOffset int64) []string {
	processor := &pageprocessors.EqualityIndexPageProcessor{}
	return traverseIndexPages(databaseInfo, filePath, tablerecord, whereClause, columnsToFind, pageOffset, *processor)
}

// CallOperationWithIds processes table pages filtering by specific ID
func CallOperationWithIds(databaseInfo models.DatabaseInfo, filePath string, tablerecord *models.TableRecord, whereClause *models.WhereClause, columnsToFind map[int]*models.SchemaColumnInfo, pageOffset int64, idToFind int) {
	processor := &pageprocessors.IdFilterTablePageProcessor{
		IdToFind:      idToFind,
		ColumnsToFind: columnsToFind,
		Tablerecord:   tablerecord,
	}
	traverseTablePages(databaseInfo, filePath, tablerecord, whereClause, columnsToFind, pageOffset, processor)
}

// PageProcessor is a function type that processes a page and returns child page offsets to visit
type PageProcessor func(page *models.Page, childPageOffsetsToVisit *[]int64)

// traversePages is the common page traversal logic used by both table and index pages
func traversePages(databaseInfo models.DatabaseInfo, filePath string, tablerecord *models.TableRecord, whereClause *models.WhereClause, columnsToFind map[int]*models.SchemaColumnInfo, pageOffset int64, processPage PageProcessor) {
	pageVisitedMap := map[int64]bool{}
	var childPageOffsetsToVisit = []int64{pageOffset}

	for len(childPageOffsetsToVisit) > 0 {
		newPageOffset := childPageOffsetsToVisit[len(childPageOffsetsToVisit)-1]
		childPageOffsetsToVisit = childPageOffsetsToVisit[:len(childPageOffsetsToVisit)-1]

		if _, exists := pageVisitedMap[newPageOffset]; exists {
			continue
		}
		pageVisitedMap[newPageOffset] = true

		request := &infrastrcture.ReadTablePageRequest{
			FilePath:      filePath,
			DatabaseInfo:  databaseInfo,
			TableRecord:   *tablerecord,
			WhereClause:   whereClause,
			ColumnsToFind: columnsToFind,
			PageOffset:    newPageOffset,
		}
		page := infrastrcture.ReadTablePage(request)

		// Process the page using the provided processor function
		processPage(page, &childPageOffsetsToVisit)
	}
}

// traverseTablePages is the common page traversal logic for table pages
func traverseTablePages(databaseInfo models.DatabaseInfo, filePath string, tablerecord *models.TableRecord, whereClause *models.WhereClause, columnsToFind map[int]*models.SchemaColumnInfo, pageOffset int64, processor pageprocessors.TablePageProcessor) {
	processPage := func(page *models.Page, childPageOffsetsToVisit *[]int64) {
		// Process leaf cells
		for _, bTreeLeafCell := range page.BTreeLeafCells {
			processor.ProcessLeafCell(bTreeLeafCell, tablerecord, columnsToFind)
		}
		// Process interior cells and determine which child pages to visit
		processor.ProcessInteriorCells(page, databaseInfo, childPageOffsetsToVisit)
	}
	traversePages(databaseInfo, filePath, tablerecord, whereClause, columnsToFind, pageOffset, processPage)
}

// traverseIndexPages is the common page traversal logic for index pages
func traverseIndexPages(databaseInfo models.DatabaseInfo, filePath string, tablerecord *models.TableRecord, whereClause *models.WhereClause, columnsToFind map[int]*models.SchemaColumnInfo, pageOffset int64, processor pageprocessors.EqualityIndexPageProcessor) []string {
	retVal := []string{}
	processPage := func(page *models.Page, childPageOffsetsToVisit *[]int64) {
		// Process interior cells
		interiorIds, _ := processor.ProcessInteriorCells(page, databaseInfo, whereClause, childPageOffsetsToVisit)
		retVal = append(retVal, interiorIds...)
		// Process leaf cells
		leafIds := processor.ProcessLeafCells(page, whereClause)
		retVal = append(retVal, leafIds...)
	}
	traversePages(databaseInfo, filePath, tablerecord, whereClause, columnsToFind, pageOffset, processPage)
	return retVal
}
