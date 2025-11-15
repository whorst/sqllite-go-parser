package models

import (
	"strconv"
	"strings"
)

type Record struct {
	RecordOffset    uint16
	SerialTypeCodes []uint64
	ColumnInfo      []string
	RootPage        *Page
	columns         []*Column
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

func (record *Record) GetColumns() []*Column {
	if len(record.columns) > 0 || record.GetTableName() == "sqlite_sequence" {
		return record.columns
	}
	createStatement := record.GetCreateStatement()
	
	// Find the opening parenthesis
	openParen := strings.Index(createStatement, "(")
	if openParen == -1 {
		return nil
	}
	
	// Find the closing parenthesis
	closeParen := strings.LastIndex(createStatement, ")")
	if closeParen == -1 || closeParen <= openParen {
		return nil
	}
	
	// Extract the column definitions between parentheses
	columnDefs := createStatement[openParen+1 : closeParen]
	
	// Split by comma to get individual column definitions
	columnDefsArray := strings.Split(columnDefs, ",")
	allColumns := []*Column{}

	for index, columnDef := range columnDefsArray {
		columnDef = strings.TrimSpace(columnDef)
		if columnDef == "" {
			continue
		}
		// Split by space to get column name and type
		nameAndTypesArray := strings.Fields(columnDef)
		if len(nameAndTypesArray) == 0 {
			continue
		}
		allColumns = append(allColumns, &Column{Name: nameAndTypesArray[0], RawInfo: nameAndTypesArray, Position: index})
	}
	record.columns = allColumns
	return allColumns
}

func (record *Record) GetColumn(columnToFind string) *Column {
	for _, curr_column := range record.GetColumns() {
		if curr_column.GetColumnName() == columnToFind {
			return curr_column
		}
	}
	return nil
}
