package models

import (
	"fmt"
	"strings"
)

type DatabaseInfo struct {
	PageSize          uint16
	Encoding          uint32
	TableAmount       uint16
	TableRecords      []*TableRecord
	ColumnDefinitions map[string][]string // Maps table name to parsed column definitions
	ColumnIndexes     map[string]*TableRecord
}

func (databaseInfo DatabaseInfo) GetRecord(tableToFind string) *TableRecord {
	for _, curr_record := range databaseInfo.TableRecords {
		if curr_record.GetTableName() == tableToFind {
			return curr_record
		}
	}
	return nil
}

func (databaseInfo *DatabaseInfo) CreateColumnNameIndexMap() {
	if databaseInfo.ColumnIndexes != nil {
		return
	}

	databaseInfo.ColumnIndexes = make(map[string]*TableRecord)

	for _, curr_record := range databaseInfo.TableRecords {
		if curr_record.ColumnInfo[0] == "index" {
			columnName, _ := extractContentInParens(curr_record.ColumnInfo[len(curr_record.ColumnInfo)-1])
			databaseInfo.ColumnIndexes[columnName] = curr_record
		}
	}

}

func extractContentInParens(s string) (string, error) {
	// 1. Find the index of the first opening parenthesis
	startIndex := strings.Index(s, "(")
	if startIndex == -1 {
		return "", fmt.Errorf("opening parenthesis '(' not found in string: %s", s)
	}

	// 2. Find the index of the first closing parenthesis AFTER the opening one
	// We start the search one character after the opening parenthesis to ensure we find the closing one.
	endIndex := strings.Index(s[startIndex+1:], ")")

	if endIndex == -1 {
		return "", fmt.Errorf("closing parenthesis ')' not found after index %d in string: %s", startIndex, s)
	}

	// 3. Adjust endIndex: since we searched the substring s[startIndex+1:],
	// we must add (startIndex + 1) to get the correct absolute index in the original string 's'.
	absoluteEndIndex := startIndex + 1 + endIndex

	// 4. Extract and return the content
	// We slice the original string from (startIndex + 1) up to (but not including) absoluteEndIndex.
	content := s[startIndex+1 : absoluteEndIndex]

	return content, nil
}
