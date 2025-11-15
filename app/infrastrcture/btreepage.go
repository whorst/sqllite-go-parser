package infrastrcture

import (
	"encoding/binary"
	"fmt"
	"github.com/codecrafters-io/sqlite-starter-go/app/models"
)

func GetBTreePage(pageHeader []byte, databaseInfo models.DatabaseInfo, record models.Record) *models.Page {
	BTreePage := &models.Page{PageHeader: nil, Cells: []*models.Cell{}}

	// Page 1 starts with a 100-byte database header, so the B-tree page header starts at offset 100
	// Other pages start at offset 0
	rootPage := record.GetRootPage()
	start := 0
	if rootPage == 1 {
		start = 100 // Skip the database header on page 1
	}

	bTreePageHeader := getBTreeHeader(pageHeader, start)
	BTreePage.PageHeader = bTreePageHeader

	//fmt.Printf("Page Header - Type: %d, FirstFreeBlock: %d, Cells: %d, ContentStart: %d, FreeBytes: %d, RightPtr: %d \n",
	//	bTreePageHeader.BTreePageType, bTreePageHeader.FirstFreeBlock, bTreePageHeader.NumberOfCells, bTreePageHeader.ContentAreaStart, bTreePageHeader.NumberOfFreeBytes, bTreePageHeader.RightPointer)

	cellPointerArrayIndex := start + 8
	//The cell pointer array of the b tree immediately follows the b tree page header
	getBTreeCells(pageHeader, bTreePageHeader, cellPointerArrayIndex, BTreePage, start)
	GetBtreeCellsPayload(pageHeader, databaseInfo, BTreePage)
	return BTreePage
}

func GetBtreeCellsPayload(pageHeader []byte, databaseInfo models.DatabaseInfo, BTreePage *models.Page) {
	for i, currCell := range BTreePage.Cells {
		// Make a copy of the offset so we don't modify the original stored offset
		offset := currCell.Offset
		if offset >= uint16(len(pageHeader)) {
			fmt.Printf("DEBUG: Cell %d - offset %d out of bounds (len=%d)\n", i, offset, len(pageHeader))
			continue
		}
		offsetPtr := &offset
		// A varint which is the total number of bytes of payload, including any overflow
		totalByteOfPayload, _ := getVarInt(offsetPtr, pageHeader, false)
		rowId, _ := getVarInt(offsetPtr, pageHeader, false)
		currCell.TotalBytesOfPayload = totalByteOfPayload
		currCell.RowId = rowId

		decoder := Decoder{Encoding: databaseInfo.Encoding}
		payload := GetPayloadOfCell(offsetPtr, pageHeader, decoder)
		currCell.Payload = payload
		if payload == nil {
			fmt.Printf("DEBUG: Cell %d - payload is nil after GetPayloadOfCell\n", i)
		} else {
			fmt.Printf("DEBUG: Cell %d - payload has %d column values\n", i, len(payload.ColumnValues))
		}
	}
}

func getBTreeCells(pageHeader []byte, bTreePageHeader *models.PageHeader, cellPointerArrayIndex int, BTreePage *models.Page, pageStart int) {
	for range bTreePageHeader.NumberOfCells {
		// Cell pointer offset is relative to the start of the page, so we need to add pageStart
		// to make it absolute within the pageHeader buffer
		currCellContentOffset := readUint16(pageHeader, cellPointerArrayIndex)
		absoluteOffset := uint16(pageStart) + currCellContentOffset
		newCell := &models.Cell{
			Offset: absoluteOffset,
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
