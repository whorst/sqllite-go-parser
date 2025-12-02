package models

import "fmt"

type BTreeLeafCell struct {
	Offset              uint16
	TotalBytesOfPayload uint64
	RowId               uint64
	*RowPayload
}

type BTreeInteriorCell struct {
	Offset           uint16
	LeftChildPointer int64
	RowId            int
}
type BTreeIndexInteriorCell struct {
	LeftChildPointer               int64
	TotalNumberOfBytesOfKeyPayload int
	// We need to get the payload
	FirstOverflowPage int64
	Offset            uint16
	*RowPayload
}

type BTreeIndexLeafCell struct {
	TotalNumberOfBytesOfKeyPayload int
	// The initial portion of the payload is next
	FirstPageOfOverflow int64 // This is omitted if all payloads fit onto the b tree page
	Offset              uint16
	*RowPayload
}

// The payload of a cell is where all column values of a row live, which includes the human readable values
type RowPayload struct {
	HeaderSize             uint64
	SerialTypes            map[int]uint64 // Maps index to serial type
	RowValuesByColumnIndex map[int]*RowFieldValue
	RowValuesByColumnName  map[string]*RowFieldValue
}

func (rowPayload RowPayload) GetRowValueByColumnIndex(indexToFind int) *RowFieldValue {
	return rowPayload.RowValuesByColumnIndex[indexToFind]
}

func (rowPayload RowPayload) GetRowValueByColumnName(columnToFind string) *RowFieldValue {
	return rowPayload.RowValuesByColumnName[columnToFind]
}

func (rowPayload RowPayload) GetAllRowValuesByColumnIndex() map[int]*RowFieldValue {
	return rowPayload.RowValuesByColumnIndex
}
func (rowPayload RowPayload) GetAllRowFieldValues() string {
	retString := ""
	for key, val := range rowPayload.RowValuesByColumnName {
		retString += fmt.Sprintf("Column Name: %s, Column Value: %s\n", key, val.Value)
	}
	return retString
}

// RowFieldValue represents a single column value with its serial type
type RowFieldValue struct {
	SerialType uint64
	Value      string
	ColName    string
}

func (rfv RowFieldValue) GetString() string {
	return fmt.Sprintf("Column Name: %s, Column Value: %s", rfv.ColName, rfv.Value)
}
