package models

import "fmt"

type Page struct {
	PageHeader *PageHeader
	Cells      []*Cell
}

type PageHeader struct {
	BTreePageType     byte
	FirstFreeBlock    uint16
	NumberOfCells     uint16
	ContentAreaStart  uint16
	NumberOfFreeBytes byte
	RightPointer      uint32
}

// PrintValuesOfColumns prints values for one or more columns
// For a single column, prints one value per line
// For multiple columns, prints values separated by | on each line
func (page Page) PrintValuesOfColumns() {
	for _, cell := range page.Cells {
		if cell.RowPayload == nil {
			continue
		}

		index := 0
		for _, rowColumn := range cell.RowPayload.RowValuesByColumnIndex {
			if index > 0 {
				fmt.Printf("|%s", rowColumn.Value)
				continue
			} else {
				fmt.Printf("%s", rowColumn.Value)
			}
			index++
		}
		fmt.Println()
	}
}
