package models

import "strings"

// WhereClause represents a WHERE clause condition in a SQL query
type WhereClause struct {
	ColumnName string // ColumnName name to filter on
	Operator   string // Comparison operator (e.g., "=", "!=", ">", "<")
	Value      string // Value to compare against (quotes removed if present)
	*SchemaColumnInfo
}

func (wc WhereClause) GetWhereClausePosition() int {
	return wc.SchemaColumnInfo.Position
}

// HasWhereClause returns true if the WhereClause is valid (non-empty column)
func (wc *WhereClause) HasWhereClause() bool {
	return wc != nil && wc.ColumnName != ""
}

// parseWhereClause parses a WHERE clause string and extracts column, operator, and value
// Example: "color = 'Yellow'" -> WhereClause{SchemaColumnInfo: "color", Operator: "=", Value: "Yellow"}
func ParseWhereClause(whereClauseStr string) *WhereClause {
	whereClauseStr = strings.TrimSpace(whereClauseStr)
	if whereClauseStr == "" {
		return nil
	}

	// Find the operator (currently only supporting "=")
	// Look for " = " with spaces first, then "=" without spaces
	equalIdx := strings.Index(whereClauseStr, " = ")
	operatorLen := 3 // " = "
	if equalIdx == -1 {
		equalIdx = strings.Index(whereClauseStr, "=")
		if equalIdx == -1 {
			return nil
		}
		operatorLen = 1 // "="
	}

	// Extract column name (before the operator)
	column := strings.TrimSpace(whereClauseStr[:equalIdx])

	// Extract value (after the operator, accounting for operator length)
	valuePart := strings.TrimSpace(whereClauseStr[equalIdx+operatorLen:])

	// Remove quotes if present (single or double)
	value := valuePart
	if len(value) >= 2 {
		if (value[0] == '\'' && value[len(value)-1] == '\'') ||
			(value[0] == '"' && value[len(value)-1] == '"') {
			value = value[1 : len(value)-1]
		}
	}

	return &WhereClause{
		ColumnName: column,
		Operator:   "=",
		Value:      value,
	}
}
