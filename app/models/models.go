package models

type Page struct {
	PageHeader *PageHeader
	Cells      []*Cell
}

type Cell struct {
	Offset              uint16
	TotalBytesOfPayload uint64
	RowId               uint64
	RowPayload          *RowPayload
}

// The payload of a cell is where all column values of a row live, which includes the human readable values
type RowPayload struct {
	HeaderSize          uint64
	SerialTypes         map[int]uint64 // Maps index to serial type
	ColumnValuesByIndex map[int]*ColumnValue
}

// ColumnValue represents a single column value with its serial type
type ColumnValue struct {
	SerialType uint64
	Value      string
	ColName    string
}

type PageHeader struct {
	BTreePageType     byte
	FirstFreeBlock    uint16
	NumberOfCells     uint16
	ContentAreaStart  uint16
	NumberOfFreeBytes byte
	RightPointer      uint32
}
