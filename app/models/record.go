package models

import (
	"strconv"
)

type Record struct {
	// A record, for this use case, is effectively just a table
	RecordOffset    uint16
	SerialTypeCodes []uint64
	ColumnInfo      []string
	RootPage        *Page
	// A Column just represents
	columns []*Column
}

func (record Record) GetTableName() string {
	return record.ColumnInfo[2]
}

func (record Record) GetRootPage() int {
	r, _ := strconv.Atoi(record.ColumnInfo[3])
	return r
}

func (record Record) GetCreateStatement() string {
	return record.ColumnInfo[len(record.ColumnInfo)-1]
}

// GetColumns returns the cached columns that were created during readCellBodies
// Returns nil if columns haven't been created yet
func (record *Record) GetColumns() []*Column {
	return record.columns
}

// SetColumns sets the columns for this record
func (record *Record) SetColumns(columns []*Column) {
	record.columns = columns
}

// HasColumns returns true if columns have been set for this record
func (record *Record) HasColumns() bool {
	return len(record.columns) > 0
}

func (record *Record) GetColumn(columnToFind string) *Column {
	for _, curr_column := range record.GetColumns() {
		if curr_column.GetColumnName() == columnToFind {
			return curr_column
		}
	}
	return nil
}
