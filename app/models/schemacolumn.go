package models

type SchemaColumnInfo struct {
	Name     string
	RawInfo  []string
	Position int
}

func (column SchemaColumnInfo) GetColumnName() string {
	return column.Name
}
