package models

type SchemaColumnInfo struct {
	Name            string
	RawInfo         []string
	Position        int
	QueryIndexOrder int
}

func (column SchemaColumnInfo) GetColumnName() string {
	return column.Name
}
