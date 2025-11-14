package models

type Page struct {
	PageHeader *PageHeader
	Cells      []*Cell
}

type Cell struct {
	Offset              uint16
	TotalBytesOfPayload uint64
	RowId               uint64
}

type PageHeader struct {
	BTreePageType     byte
	FirstFreeBlock    uint16
	NumberOfCells     uint16
	ContentAreaStart  uint16
	NumberOfFreeBytes byte
	RightPointer      uint32
}

type Record struct {
	RecordOffset    uint16
	SerialTypeCodes []uint64
	ColumnInfo      []string
	RootPage        *Page
}

type DatabaseInfo struct {
	PageSize    uint16
	Encoding    uint32
	TableAmount uint16
	Records     []*Record
}
