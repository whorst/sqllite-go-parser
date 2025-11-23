package models

import (
	"fmt"
	"strings"
)

type Page struct {
	PageHeader         *PageHeader
	BTreeLeafCells     []*BTreeLeafCell
	BTreeInteriorCells []*BTreeInteriorCell
}

type PageHeader struct {
	BTreePageType     byte
	FirstFreeBlock    uint16
	NumberOfCells     uint16
	ContentAreaStart  uint16
	NumberOfFreeBytes byte
	RightPointer      uint32
}

func (pageHeader PageHeader) IsInteriorPage() bool {
	return pageHeader.BTreePageType == 2 || pageHeader.BTreePageType == 5
}

// PrintValuesOfColumns prints values for one or more columns
// For a single column, prints one value per line
// For multiple columns, prints values separated by | on each line
func (page Page) PrintValuesOfColumns() {
	for _, bTreeLeafCell := range page.BTreeLeafCells {
		if bTreeLeafCell.RowPayload == nil {
			continue
		}
		retVal := []string{}
		index := 0
		if idColumn, exists := bTreeLeafCell.RowPayload.RowValuesByColumnIndex[0]; exists {
			retVal = append(retVal, idColumn.Value)
		}
		for key, rowColumn := range bTreeLeafCell.RowPayload.RowValuesByColumnIndex {
			if key == 0 {
				//	If the key represents the id of the DB, we skip printing it since we did it above
				index++
				continue
			}
			retVal = append(retVal, rowColumn.Value)
			index++
		}
		result := strings.Join(retVal, "|")

		fmt.Println(result)
	}
}
