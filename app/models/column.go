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
		// Skip if this row should not be included in results
		if !cell.Payload.ShouldIncludeInResults {
			continue
		}
		// Check if column exists by index
		colVal, exists := cell.Payload.ColumnValuesByIndex[column.Position]
		if !exists {
			continue
		}
		fmt.Println(colVal.Value)
	}
}

// PrintValuesOfColumns prints values for multiple columns, separated by |
func (page Page) PrintValuesOfColumns(columns []Column) {
	for _, cell := range page.Cells {
		if cell.Payload == nil {
			continue
		}
		// Skip if this row should not be included in results
		if !cell.Payload.ShouldIncludeInResults {
			continue
		}

		values := []string{}
		for _, column := range columns {
			colVal, exists := cell.Payload.ColumnValues[column.Name]
			if !exists {
				values = append(values, "")
			} else {
				values = append(values, colVal.Value)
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
