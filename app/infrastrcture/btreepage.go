package infrastrcture

import (
	"encoding/binary"
	"github.com/codecrafters-io/sqlite-starter-go/app/infrastrcture/payload"
	"github.com/codecrafters-io/sqlite-starter-go/app/models"
)

// GetBTreePage parses a B-tree page and extracts all cells with their payloads
func GetBTreePage(pageData []byte, databaseInfo models.DatabaseInfo, record models.Record) *models.Page {
	page := &models.Page{
		PageHeader: nil,
		Cells:      []*models.Cell{},
	}

	// Page 1 starts with a 100-byte database header, so the B-tree page header starts at offset 100
	// Other pages start at offset 0
	pageStartOffset := getPageStartOffset(record.GetRootPage())

	pageHeader := parseBTreePageHeader(pageData, pageStartOffset)
	page.PageHeader = pageHeader

	// The cell pointer array immediately follows the B-tree page header
	cellPointerArrayStart := pageStartOffset + PageHeaderSize
	parseCellPointers(pageData, pageHeader, cellPointerArrayStart, page, pageStartOffset)
	parseCellPayloads(pageData, databaseInfo, page)

	return page
}

// getPageStartOffset returns the offset where the B-tree page header starts
// Page 1 has a 100-byte database header before the page header
func getPageStartOffset(rootPage int) int {
	if rootPage == 1 {
		return Page1DatabaseHeaderSize
	}
	return 0
}

// parseBTreePageHeader extracts the B-tree page header from the page data
func parseBTreePageHeader(pageData []byte, startOffset int) *models.PageHeader {
	return &models.PageHeader{
		BTreePageType:     pageData[startOffset+PageHeaderTypeOffset],
		FirstFreeBlock:    readUint16(pageData, startOffset+PageHeaderFirstFreeBlock),
		NumberOfCells:     readUint16(pageData, startOffset+PageHeaderNumCellsOffset),
		ContentAreaStart:  readUint16(pageData, startOffset+PageHeaderContentStart),
		NumberOfFreeBytes: pageData[startOffset+PageHeaderFreeBytes],
		RightPointer:      readUint32(pageData, startOffset+PageHeaderRightPointer),
	}
}

// parseCellPointers reads the cell pointer array and creates Cell objects with their offsets
func parseCellPointers(pageData []byte, pageHeader *models.PageHeader, cellPointerArrayStart int, page *models.Page, pageStartOffset int) {
	cellPointerOffset := cellPointerArrayStart

	for i := uint16(0); i < pageHeader.NumberOfCells; i++ {
		// Cell pointer is a 16-bit offset relative to the start of the page
		cellRelativeOffset := readUint16(pageData, cellPointerOffset)
		// Convert to absolute offset within the pageData buffer
		cellAbsoluteOffset := uint16(pageStartOffset) + cellRelativeOffset

		page.Cells = append(page.Cells, &models.Cell{
			Offset: cellAbsoluteOffset,
		})

		cellPointerOffset += 2 // Each cell pointer is 2 bytes
	}
}

// parseCellPayloads reads and parses the payload for each cell
func parseCellPayloads(pageData []byte, databaseInfo models.DatabaseInfo, page *models.Page) {
	decoder := NewDecoder(databaseInfo.Encoding)

	for _, cell := range page.Cells {
		if cell.Offset >= uint16(len(pageData)) {
			continue // Skip invalid offsets
		}

		// Make a copy of the offset so we don't modify the original
		offset := cell.Offset
		offsetPtr := &offset

		// Read cell header: payload size (varint) and row ID (varint)
		cell.TotalBytesOfPayload, _ = GetVarInt(offsetPtr, pageData, false)
		cell.RowId, _ = GetVarInt(offsetPtr, pageData, false)

		// Parse the cell payload (record data)
		cell.Payload = payload.ParseCellPayload(offsetPtr, pageData, decoder)
	}
}

// readUint16 reads a 16-bit unsigned integer from the byte slice at the given offset (big-endian)
func readUint16(data []byte, offset int) uint16 {
	return binary.BigEndian.Uint16(data[offset : offset+2])
}

// readUint32 reads a 32-bit unsigned integer from the byte slice at the given offset (big-endian)
func readUint32(data []byte, offset int) uint32 {
	return binary.BigEndian.Uint32(data[offset : offset+4])
}
