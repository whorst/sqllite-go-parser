package models

import (
	"fmt"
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
	createStatementArray := strings.Split(createStatement, "\n")
	allColumns := []*Column{}

	if len(createStatementArray) < 3 {
		return nil
	}
	for index, nameAndTypeForColumn := range createStatementArray[2 : len(createStatementArray)-1] {
		nameAndTypeForColumnTrimmed := strings.TrimSpace(nameAndTypeForColumn)
		nameAndTypeForColumnTrimmed = strings.TrimRight(nameAndTypeForColumnTrimmed, ",")
		nameAndTypesArray := strings.Split(nameAndTypeForColumnTrimmed, " ")
		allColumns = append(allColumns, &Column{Name: nameAndTypesArray[0], RawInfo: nameAndTypesArray, Position: index})
	}
	record.columns = allColumns
	return allColumns
}

func (record *Record) GetColumn(columnToFind string) *Column {
	for _, curr_column := range record.GetColumns() {
		fmt.Println(">>>>>>>>>>>> columns ", curr_column)
		if curr_column.GetColumnName() == columnToFind {
			return curr_column
		}
	}
	return nil
}
