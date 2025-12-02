package pageprocessors

import (
	"fmt"
	"strings"

	"github.com/codecrafters-io/sqlite-starter-go/app/models"
)

// TablePageProcessor defines how to process table pages
type TablePageProcessor interface {
	ProcessLeafCell(cell *models.BTreeLeafCell, tablerecord *models.TableRecord, columnsToFind map[int]*models.SchemaColumnInfo)
	ProcessInteriorCells(page *models.Page, databaseInfo models.DatabaseInfo, childPageOffsetsToVisit *[]int64)
}

// idFilterTablePageProcessor processes only the leaf cell with matching ID
type IdFilterTablePageProcessor struct {
	IdToFind      int
	ColumnsToFind map[int]*models.SchemaColumnInfo
	Tablerecord   *models.TableRecord
}

func (p *IdFilterTablePageProcessor) ProcessLeafCell(cell *models.BTreeLeafCell, tablerecord *models.TableRecord, columnsToFind map[int]*models.SchemaColumnInfo) {
	if cell.RowPayload == nil {
		return
	}
	if int(cell.RowId) == p.IdToFind {
		retVal := make([]string, len(columnsToFind))
		for key, rowColumn := range cell.GetAllRowValuesByColumnIndex() {
			currSchemaColumn := tablerecord.GetSchemaColumnByColumnIndex(key)
			if currSchemaColumn != nil {
				retVal[currSchemaColumn.QueryIndexOrder] = rowColumn.Value
			}
		}
		result := strings.Join(retVal, "|")
		fmt.Println(result)
	}
}

func (p *IdFilterTablePageProcessor) ProcessInteriorCells(page *models.Page, databaseInfo models.DatabaseInfo, childPageOffsetsToVisit *[]int64) {
	// Navigate to the correct child page based on RowId
	for _, cell := range page.BTreeInteriorCells {
		if cell.RowId >= p.IdToFind {
			childPageOffset := int64(databaseInfo.PageSize) * (cell.LeftChildPointer - 1)
			*childPageOffsetsToVisit = append(*childPageOffsetsToVisit, childPageOffset)
			return
		}
	}
	// Handle rightmost pointer - visit if all interior cells have RowId < idToFind
	if page.PageHeader != nil && page.PageHeader.IsInteriorPage() && page.PageHeader.RightPointer > 0 {
		shouldVisitRightmost := false
		if len(page.BTreeInteriorCells) == 0 {
			shouldVisitRightmost = true
		} else {
			rightmostCell := page.BTreeInteriorCells[len(page.BTreeInteriorCells)-1]
			if rightmostCell.RowId < p.IdToFind {
				shouldVisitRightmost = true
			}
		}
		if shouldVisitRightmost {
			rightmostPageOffset := int64(databaseInfo.PageSize) * (int64(page.PageHeader.RightPointer) - 1)
			*childPageOffsetsToVisit = append(*childPageOffsetsToVisit, rightmostPageOffset)
		}
	}
}
