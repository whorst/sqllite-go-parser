package commands

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/codecrafters-io/sqlite-starter-go/app/infrastrcture"
	"github.com/codecrafters-io/sqlite-starter-go/app/models"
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

func CallOperation(databaseInfo models.DatabaseInfo, filePath string, tablerecord *models.TableRecord, whereClause *models.WhereClause, columnsToFind map[int]*models.SchemaColumnInfo, pageOffset int64) {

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

		for _, bTreeLeafCell := range page.BTreeLeafCells {
			if bTreeLeafCell.RowPayload == nil {
				continue
			}
			retVal := make([]string, len(bTreeLeafCell.GetAllRowValuesByColumnIndex()))
			index := 0
			for key, rowColumn := range bTreeLeafCell.GetAllRowValuesByColumnIndex() {
				currSchemaColumn := tablerecord.GetSchemaColumnByColumnIndex(key)
				retVal[currSchemaColumn.QueryIndexOrder] = rowColumn.Value
				index++
			}
			result := strings.Join(retVal, "|")

			fmt.Println(result)
		}

		for _, cell := range page.BTreeInteriorCells {
			// LeftChildPointer is a page number, convert to byte offset
			// Page N starts at offset (N-1) * pageSize
			childPageOffset := int64(databaseInfo.PageSize) * (cell.LeftChildPointer - 1)
			childPageOffsetsToVisit = append(childPageOffsetsToVisit, childPageOffset)
		}

		if page.IsInteriorPage() {
			childPageOffsetsToVisit = append(childPageOffsetsToVisit, int64(page.RightPointer))
		}
	}

}

func CallOperationWithIds(databaseInfo models.DatabaseInfo, filePath string, tablerecord *models.TableRecord, whereClause *models.WhereClause, columnsToFind map[int]*models.SchemaColumnInfo, pageOffset int64, idToFind int) {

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

		// Process interior cells - navigate to the correct child page based on RowId
		for _, cell := range page.BTreeInteriorCells {
			// LeftChildPointer is a page number, convert to byte offset
			// Page N starts at offset (N-1) * pageSize
			if cell.RowId >= idToFind {
				childPageOffset := int64(databaseInfo.PageSize) * (cell.LeftChildPointer - 1)
				childPageOffsetsToVisit = append(childPageOffsetsToVisit, childPageOffset)
				break
			}
		}

		// Handle rightmost pointer for interior pages
		// Visit rightmost child if all interior cells have RowId < idToFind
		if page.PageHeader != nil && page.PageHeader.IsInteriorPage() && page.PageHeader.RightPointer > 0 {
			shouldVisitRightmost := false
			if len(page.BTreeInteriorCells) == 0 {
				// No interior cells, visit rightmost child
				shouldVisitRightmost = true
			} else {
				// Visit rightmost child if the last (rightmost) interior cell has RowId < idToFind
				rightmostCell := page.BTreeInteriorCells[len(page.BTreeInteriorCells)-1]
				if rightmostCell.RowId < idToFind {
					shouldVisitRightmost = true
				}
			}
			if shouldVisitRightmost {
				// Rightmost pointer is a page number, convert to byte offset
				rightmostPageOffset := int64(databaseInfo.PageSize) * (int64(page.PageHeader.RightPointer) - 1)
				childPageOffsetsToVisit = append(childPageOffsetsToVisit, rightmostPageOffset)
			}
		}

		for _, bTreeLeafCell := range page.BTreeLeafCells {
			if bTreeLeafCell.RowPayload == nil {
				continue
			}

			printString := ""
			if int(bTreeLeafCell.RowId) == idToFind {
				for _, val := range columnsToFind {
					printString += fmt.Sprintf("%s|", bTreeLeafCell.GetRowValueByColumnName(val.GetColumnName()).Value)
				}
				fmt.Println(printString[:len(printString)-1])
				break
			}
		}
	}

}

func CallOperationIndex(databaseInfo models.DatabaseInfo, filePath string, tablerecord *models.TableRecord, whereClause *models.WhereClause, columnsToFind map[int]*models.SchemaColumnInfo, pageOffset int64) []string {

	retVal := []string{}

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
		totalCellsProcessed := 0
		for _, cell := range page.BTreeIndexInteriorCells {
			childPageOffset := int64(databaseInfo.PageSize) * (cell.LeftChildPointer - 1)
			childPageOffsetsToVisit = append(childPageOffsetsToVisit, childPageOffset)
			if _, exists := cell.RowValuesByColumnName[whereClause.GetColumnName()]; !exists {
				continue
			}
			columnVal := cell.RowValuesByColumnName[whereClause.GetColumnName()]
			if columnVal.Value == whereClause.Value {
				newChildPageOffset := int64(databaseInfo.PageSize) * (cell.LeftChildPointer - 1)
				childPageOffsetsToVisit = append(childPageOffsetsToVisit, newChildPageOffset)
				retVal = append(retVal, cell.RowValuesByColumnName["id"].Value)
				//fmt.Println("Index Interior Cell: \n", cell.GetAllRowFieldValues())
			} else if columnVal.Value > whereClause.Value {
				newChildPageOffset := int64(databaseInfo.PageSize) * (cell.LeftChildPointer - 1)
				childPageOffsetsToVisit = append(childPageOffsetsToVisit, newChildPageOffset)
				break
			}
			totalCellsProcessed += 1
		}

		if page.IsInteriorPage() && totalCellsProcessed < len(page.BTreeIndexInteriorCells) {
			childPageOffsetsToVisit = append(childPageOffsetsToVisit, int64(page.RightPointer))
		}

		for _, cell := range page.BTreeIndexLeafCells {
			if _, exists := cell.RowValuesByColumnName[whereClause.GetColumnName()]; !exists {
				continue
			}
			columnVal := cell.RowValuesByColumnName[whereClause.GetColumnName()]
			if columnVal.Value == whereClause.Value {
				retVal = append(retVal, cell.RowValuesByColumnName["id"].Value)
				//fmt.Println("Index Leaf Cell: \n", cell.GetAllRowFieldValues())
			}
		}
	}
	return retVal
}
