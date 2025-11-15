package models

import "fmt"

type Column struct {
	Name     string
	RawInfo  []string
	Position int
}

func (column Column) GetColumnName() string {
	return column.Name
}

func (page Page) PrintValuesOfColumn(column Column) {
	for _, cell := range page.Cells {
		if cell.Payload == nil {
			continue
		}
		if column.Position < 0 || column.Position >= len(cell.Payload.ColumnValues) {
			continue
		}
		fmt.Println(cell.Payload.ColumnValues[column.Position])
	}

}
