package pageprocessors

import "github.com/codecrafters-io/sqlite-starter-go/app/models"

// equalityIndexPageProcessor processes index pages for equality search
type EqualityIndexPageProcessor struct{}

func (p *EqualityIndexPageProcessor) ProcessInteriorCells(page *models.Page, databaseInfo models.DatabaseInfo, whereClause *models.WhereClause, childPageOffsetsToVisit *[]int64) ([]string, bool) {
	ids := []string{}
	totalCellsProcessed := 0
	shouldContinue := true

	for _, cell := range page.BTreeIndexInteriorCells {
		childPageOffset := int64(databaseInfo.PageSize) * (cell.LeftChildPointer - 1)
		*childPageOffsetsToVisit = append(*childPageOffsetsToVisit, childPageOffset)
		if _, exists := cell.RowValuesByColumnName[whereClause.GetColumnName()]; !exists {
			totalCellsProcessed++
			continue
		}
		columnVal := cell.RowValuesByColumnName[whereClause.GetColumnName()]
		if columnVal.Value == whereClause.Value {
			newChildPageOffset := int64(databaseInfo.PageSize) * (cell.LeftChildPointer - 1)
			*childPageOffsetsToVisit = append(*childPageOffsetsToVisit, newChildPageOffset)
			ids = append(ids, cell.RowValuesByColumnName["id"].Value)
		} else if columnVal.Value > whereClause.Value {
			newChildPageOffset := int64(databaseInfo.PageSize) * (cell.LeftChildPointer - 1)
			*childPageOffsetsToVisit = append(*childPageOffsetsToVisit, newChildPageOffset)
			shouldContinue = false
			break
		}
		totalCellsProcessed++
	}

	// Handle rightmost pointer for index interior pages
	if page.PageHeader != nil && page.PageHeader.IsInteriorPage() && page.PageHeader.RightPointer > 0 && totalCellsProcessed < len(page.BTreeIndexInteriorCells) {
		rightmostPageOffset := int64(databaseInfo.PageSize) * (int64(page.PageHeader.RightPointer) - 1)
		*childPageOffsetsToVisit = append(*childPageOffsetsToVisit, rightmostPageOffset)
	}

	return ids, shouldContinue
}

func (p *EqualityIndexPageProcessor) ProcessLeafCells(page *models.Page, whereClause *models.WhereClause) []string {
	ids := []string{}
	for _, cell := range page.BTreeIndexLeafCells {
		if _, exists := cell.RowValuesByColumnName[whereClause.GetColumnName()]; !exists {
			continue
		}
		columnVal := cell.RowValuesByColumnName[whereClause.GetColumnName()]
		if columnVal.Value == whereClause.Value {
			ids = append(ids, cell.RowValuesByColumnName["id"].Value)
		}
	}
	return ids
}
