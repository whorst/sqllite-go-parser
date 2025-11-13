package main

type Record struct {
	recordOffset    uint16
	serialTypeCodes []uint64
	columnInfo      []string
}

type DatabaseInfo struct {
	pageSize    uint16
	encoding    uint32
	tableAmount uint16
	records     []*Record
}
