package models

import (
	"strconv"
)

type TableRecord struct {
	// A record, for this use case, is effectively just a table
	RecordOffset    uint16
	SerialTypeCodes []uint64
	ColumnInfo      []string
	RootPage        *Page
	ColumnsByIndex  map[int]*Column
	ColumnsByName   map[string]*Column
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
func (record *TableRecord) GetColumns() []*Column {
	if record.ColumnsByIndex == nil {
		return nil
	}
	columns := make([]*Column, 0, len(record.ColumnsByIndex))
	for i := 0; i < len(record.ColumnsByIndex); i++ {
		if col, exists := record.ColumnsByIndex[i]; exists {
			columns = append(columns, col)
		}
	}
	return columns
}

// HasColumns returns true if columns have been set for this record
func (record *TableRecord) HasColumns() bool {
	return record.ColumnsByIndex != nil && len(record.ColumnsByIndex) > 0
}

// GetColumn returns a column by name, or nil if not found
func (record *TableRecord) GetColumn(columnToFind string) *Column {
	if record.ColumnsByName == nil {
		return nil
	}
	return record.ColumnsByName[columnToFind]
}
