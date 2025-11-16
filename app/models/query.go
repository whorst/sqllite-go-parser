package models

// WhereClause represents a WHERE clause condition in a SQL query
type WhereClause struct {
	Column   string // Column name to filter on
	Operator string // Comparison operator (e.g., "=", "!=", ">", "<")
	Value    string // Value to compare against (quotes removed if present)
}

// HasWhereClause returns true if the WhereClause is valid (non-empty column)
func (wc *WhereClause) HasWhereClause() bool {
	return wc != nil && wc.Column != ""
}

