package models

type Record struct {
	RecordOffset    uint16
	SerialTypeCodes []uint64
	ColumnInfo      []string
}

type DatabaseInfo struct {
	PageSize    uint16
	Encoding    uint32
	TableAmount uint16
	Records     []*Record
}
