package infrastrcture

import (
	"encoding/binary"
	"fmt"
	"github.com/codecrafters-io/sqlite-starter-go/app/models"
)

func GetBTreePage(pageHeader []byte, databaseInfo models.DatabaseInfo, record models.Record) *models.Page {
	BTreePage := &models.Page{PageHeader: nil, Cells: []*models.Cell{}}

	start := int(databaseInfo.PageSize) * (record.GetRootPage() - 1)

	bTreePageHeader := getBTreeHeader(pageHeader, start)
	BTreePage.PageHeader = bTreePageHeader

	fmt.Printf("Page Header - Type: %d, FirstFreeBlock: %d, Cells: %d, ContentStart: %d, FreeBytes: %d, RightPtr: %d \n",
		bTreePageHeader.BTreePageType, bTreePageHeader.FirstFreeBlock, bTreePageHeader.NumberOfCells, bTreePageHeader.ContentAreaStart, bTreePageHeader.NumberOfFreeBytes, bTreePageHeader.RightPointer)

	cellPointerArrayIndex := start + 8
	//The cell pointer array of the b tree immediately follows the b tree page header
	getBTreeCells(pageHeader, bTreePageHeader, cellPointerArrayIndex, BTreePage)

	for _, currCell := range BTreePage.Cells {
		offsetCopy := &currCell.Offset
		// A varint which is the total number of bytes of payload, including any overflow
		totalByteOfPayload, _ := getVarInt(offsetCopy, pageHeader, false)
		rowId, _ := getVarInt(offsetCopy, pageHeader, false)
		currCell.TotalBytesOfPayload = totalByteOfPayload
		currCell.RowId = rowId

		decoder := Decoder{Encoding: databaseInfo.Encoding}

		GetPayload(offsetCopy, record, pageHeader, decoder)

	}
	return BTreePage
}

func getBTreeCells(pageHeader []byte, bTreePageHeader *models.PageHeader, cellPointerArrayIndex int, BTreePage *models.Page) {
	for range bTreePageHeader.NumberOfCells {
		currCellContentOffset := readUint16(pageHeader, cellPointerArrayIndex)
		newCell := &models.Cell{
			Offset: currCellContentOffset,
		}
		BTreePage.Cells = append(BTreePage.Cells, newCell)
		cellPointerArrayIndex += 2
	}
}

func getBTreeHeader(pageHeader []byte, start int) *models.PageHeader {
	// This is the B-TRee Header
	bTreePageType := pageHeader[start]
	firstFreeBlock := readUint16(pageHeader, start+1)
	numberOfCells := readUint16(pageHeader, start+3)
	contentAreaStart := readUint16(pageHeader, start+5)
	numberOfFreeBytes := pageHeader[start+7]
	rightPointer := readUint32(pageHeader, start+8)

	bTreePageHeader := &models.PageHeader{
		BTreePageType:     bTreePageType,
		FirstFreeBlock:    firstFreeBlock,
		NumberOfCells:     numberOfCells,
		ContentAreaStart:  contentAreaStart,
		NumberOfFreeBytes: numberOfFreeBytes,
		RightPointer:      rightPointer,
	}
	return bTreePageHeader
}

func readUint16(data []byte, offset int) uint16 {
	return binary.BigEndian.Uint16(data[offset : offset+2])
}

func readUint32(data []byte, offset int) uint32 {
	return binary.BigEndian.Uint32(data[offset : offset+4])
}
