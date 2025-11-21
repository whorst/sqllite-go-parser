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

// PrintValuesOfColumns prints values for one or more columns
// For a single column, prints one value per line
// For multiple columns, prints values separated by | on each line
func (page Page) PrintValuesOfColumns(columns []Column, whereClause *WhereClause, record *Record) {
	for _, cell := range page.Cells {
		if cell.Payload == nil {
			continue
		}

		// Apply WHERE clause filtering if present
		if whereClause != nil && whereClause.HasWhereClause() {
			// Find the column by name to get its position
			column := record.GetColumn(whereClause.Column)
			if column == nil {
				continue
			}
			// Check if the WHERE clause column value matches
			valueOfColumn, exists := cell.Payload.ColumnValuesByIndex[column.Position]
			if !exists || valueOfColumn.Value != whereClause.Value {
				continue
			}
		}

		// For single column, use index-based lookup for efficiency
		if len(columns) == 1 {
			column := columns[0]
			colVal, exists := cell.Payload.ColumnValuesByIndex[column.Position]
			if !exists {
				continue
			}
			fmt.Println(colVal.Value)
		} else {
			// For multiple columns, collect all values and print separated by |
			values := []string{}
			for _, column := range columns {
				colVal, exists := cell.Payload.ColumnValuesByIndex[column.Position]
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
}
