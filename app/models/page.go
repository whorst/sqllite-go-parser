package models

import (
	"fmt"
	"strings"
)

type Page struct {
	*PageHeader
	BTreeLeafCells          []*BTreeLeafCell
	BTreeInteriorCells      []*BTreeInteriorCell
	BTreeIndexLeafCells     []*BTreeIndexLeafCell
	BTreeIndexInteriorCells []*BTreeIndexInteriorCell
}

type PageHeader struct {
	BTreePageType     byte
	FirstFreeBlock    uint16
	NumberOfCells     uint16
	ContentAreaStart  uint16
	NumberOfFreeBytes byte
	RightPointer      uint32
}

func (pageHeader PageHeader) GetBTreePageType() byte {
	return pageHeader.BTreePageType
}

func (pageHeader PageHeader) IsInteriorPage() bool {
	return pageHeader.BTreePageType == 2 || pageHeader.BTreePageType == 5
}

func (page Page) PrintValuesOfIndexColumn(tableRecord *TableRecord) {
	for _, bTreeIndexLeafCell := range page.BTreeIndexLeafCells {
		if bTreeIndexLeafCell.RowPayload == nil {
			continue
		}
		retVal := make([]string, len(bTreeIndexLeafCell.GetAllRowValuesByColumnIndex()))
		index := 0

		for key, rowColumn := range bTreeIndexLeafCell.GetAllRowValuesByColumnIndex() {
			if key > 0 {
				retVal[key] = rowColumn.Value
			} else {
				currSchemaColumn := tableRecord.GetSchemaColumnByColumnIndex(key)
				retVal[currSchemaColumn.QueryIndexOrder] = rowColumn.Value
			}
			index++
		}
		result := strings.Join(retVal, "|")

		fmt.Println(result)
	}
}
