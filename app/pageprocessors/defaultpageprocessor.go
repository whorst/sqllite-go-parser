package pageprocessors

import (
	"fmt"
	"strings"

	"github.com/codecrafters-io/sqlite-starter-go/app/models"
)

// defaultTablePageProcessor processes all matching leaf cells
type DefaultTablePageProcessor struct {
	WhereClause   *models.WhereClause
	ColumnsToFind map[int]*models.SchemaColumnInfo
	Tablerecord   *models.TableRecord
}

func (p *DefaultTablePageProcessor) ProcessLeafCell(cell *models.BTreeLeafCell, tablerecord *models.TableRecord, columnsToFind map[int]*models.SchemaColumnInfo) {
	if cell.RowPayload == nil {
		return
	}
	retVal := make([]string, len(cell.GetAllRowValuesByColumnIndex()))
	for key, rowColumn := range cell.GetAllRowValuesByColumnIndex() {
		currSchemaColumn := tablerecord.GetSchemaColumnByColumnIndex(key)
		retVal[currSchemaColumn.QueryIndexOrder] = rowColumn.Value
	}
	result := strings.Join(retVal, "|")
	fmt.Println(result)
}

func (p *DefaultTablePageProcessor) ProcessInteriorCells(page *models.Page, databaseInfo models.DatabaseInfo, childPageOffsetsToVisit *[]int64) {
	// Visit all left children
	for _, cell := range page.BTreeInteriorCells {
		childPageOffset := int64(databaseInfo.PageSize) * (cell.LeftChildPointer - 1)
		*childPageOffsetsToVisit = append(*childPageOffsetsToVisit, childPageOffset)
	}
	// Handle rightmost pointer
	if page.PageHeader != nil && page.PageHeader.IsInteriorPage() && page.PageHeader.RightPointer > 0 {
		rightmostPageOffset := int64(databaseInfo.PageSize) * (int64(page.PageHeader.RightPointer) - 1)
		*childPageOffsetsToVisit = append(*childPageOffsetsToVisit, rightmostPageOffset)
	}
}
