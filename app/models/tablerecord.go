package models

import (
	"strconv"
)

type TableRecord struct {
	// A record, for this use case, is effectively just a table
	RecordOffset         uint16
	SerialTypeCodes      []uint64
	ColumnInfo           []string
	RootPage             *Page
	SchemaColumnsByIndex map[int]*SchemaColumnInfo
	SchemaColumnsByName  map[string]*SchemaColumnInfo
	IsIndex              bool
}

func (record TableRecord) GetTableName() string {
	return record.ColumnInfo[2]
}

func (record TableRecord) GetRootPage() int {
	r, _ := strconv.Atoi(record.ColumnInfo[3])
	return r
}

func (record TableRecord) GetCreateStatement() string {
	return record.ColumnInfo[len(record.ColumnInfo)-1]
}

// GetColumns returns all columns as a slice (for backward compatibility)
// Returns nil if columns haven't been created yet
func (record *TableRecord) GetColumns() []*SchemaColumnInfo {
	if record.SchemaColumnsByIndex == nil {
		return nil
	}
	columns := make([]*SchemaColumnInfo, 0, len(record.SchemaColumnsByIndex))
	for i := 0; i < len(record.SchemaColumnsByIndex); i++ {
		if col, exists := record.SchemaColumnsByIndex[i]; exists {
			columns = append(columns, col)
		}
	}
	return columns
}

// HasColumns returns true if columns have been set for this record
func (record *TableRecord) HasColumns() bool {
	return record.SchemaColumnsByIndex != nil && len(record.SchemaColumnsByIndex) > 0
}

// GetSchemaColumnByColumnName returns a column by name, or nil if not found
func (record *TableRecord) GetSchemaColumnByColumnName(columnToFind string) *SchemaColumnInfo {
	if record.SchemaColumnsByName == nil {
		return nil
	}
	return record.SchemaColumnsByName[columnToFind]
}

// GetSchemaColumnByColumnName returns a column by name, or nil if not found
func (record *TableRecord) GetSchemaColumnByColumnIndex(columnToFind int) *SchemaColumnInfo {
	if record.SchemaColumnsByName == nil {
		return nil
	}
	if _, exists := record.SchemaColumnsByIndex[columnToFind]; !exists {
		return nil
	}
	return record.SchemaColumnsByIndex[columnToFind]
}
