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
type Payload struct {
	HeaderSize uint64
	// There should be a one to one pairing of serial types and column values
	SerialTypes  []uint64
	ColumnValues []string
}

type PageHeader struct {
	BTreePageType     byte
	FirstFreeBlock    uint16
	NumberOfCells     uint16
	ContentAreaStart  uint16
	NumberOfFreeBytes byte
	RightPointer      uint32
}
