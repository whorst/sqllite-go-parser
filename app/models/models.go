package models

type Page struct {
	PageHeader *PageHeader
	Cells      []*Cell
}

type Cell struct {
	Offset              uint16
	TotalBytesOfPayload uint64
	RowId               uint64
	Payload             *Payload
}

// The payload of a cell is where all column values of a row live, which includes the human readable values
type Payload struct {
	HeaderSize             uint64
	SerialTypes            []uint64
	ColumnValues           map[string]*ColumnValue
	ColumnValuesByIndex    map[int]*ColumnValue
	ShouldIncludeInResults bool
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
