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

func (page Page) PrintValuesOfColumn(column Column, clause *WhereClause) {
	for _, cell := range page.Cells {
		if cell.Payload == nil {
			continue
		}
		if column.Position < 0 || column.Position >= len(cell.Payload.ColumnValues) {
			continue
		}
		fmt.Println(cell.Payload.ColumnValues[column.Position].Value)
	}
}

// PrintValuesOfColumns prints values for multiple columns, separated by |
func (page Page) PrintValuesOfColumns(columns []Column, clause *WhereClause) {
	for _, cell := range page.Cells {
		if cell.Payload == nil {
			continue
		}

		values := []string{}
		for _, column := range columns {
			if column.Position < 0 || column.Position >= len(cell.Payload.ColumnValues) {
				values = append(values, "")
			} else {
				values = append(values, cell.Payload.ColumnValues[column.Position].Value)
			}
		}

		// Print all values separated by |
		for i, value := range values {
			if i > 0 {
				fmt.Print("|")
			}
			fmt.Print(value)
		}
		fmt.Println()
	}
}
