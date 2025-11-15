package models

import (
	"fmt"
	"os"
)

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

type Column struct {
	Name     string
	RawInfo  []string
	Position int
}

func (column Column) GetColumnName() string {
	return column.Name
}

func (page Page) PrintValuesOfColumn(column Column) {
	for i, cell := range page.Cells {
		if cell.Payload == nil {
			fmt.Fprintf(os.Stderr, "DEBUG: Cell %d has nil payload\n", i)
			continue
		}
		if column.Position < 0 || column.Position >= len(cell.Payload.ColumnValues) {
			fmt.Fprintf(os.Stderr, "DEBUG: Cell %d - column position %d out of bounds (len=%d)\n", i, column.Position, len(cell.Payload.ColumnValues))
			continue
		}
		fmt.Println(cell.Payload.ColumnValues[column.Position])
	}

}
