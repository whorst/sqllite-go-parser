package infrastrcture

import (
	"encoding/binary"

	"github.com/codecrafters-io/sqlite-starter-go/app/models"
)

// PageParseContextRequest contains all the context needed for parsing a B-tree page
type PageParseContextRequest struct {
	PageDataByteArray []byte
	*models.PageHeader
	CellPointerArrayStart int
	*models.Page
	PageStartOffset int
	models.DatabaseInfo
	models.TableRecord
	*models.WhereClause
	SchemaColumnsToFind map[int]*models.SchemaColumnInfo
}

// ParseBTreePage parses a B-tree page and extracts all cells with their payloads
func ParseBTreePage(request *PageParseContextRequest) *models.Page {
	page := &models.Page{
		PageHeader:              nil,
		BTreeLeafCells:          []*models.BTreeLeafCell{},
		BTreeInteriorCells:      []*models.BTreeInteriorCell{},
		BTreeIndexLeafCells:     []*models.BTreeIndexLeafCell{},
		BTreeIndexInteriorCells: []*models.BTreeIndexInteriorCell{},
	}

	actualPageNumber := (request.PageStartOffset/int(request.DatabaseInfo.PageSize) + 1)
	pageStartOffset := getPageStartOffset(actualPageNumber) // Use actual page number, not root page!

	context := &PageParseContextRequest{
		PageDataByteArray:     request.PageDataByteArray,
		PageHeader:            nil, // Will be set by parseBTreePageHeader
		CellPointerArrayStart: pageStartOffset + PageHeaderSize,
		Page:                  page,
		PageStartOffset:       pageStartOffset,
		DatabaseInfo:          request.DatabaseInfo,
		TableRecord:           request.TableRecord,
		WhereClause:           request.WhereClause,
		SchemaColumnsToFind:   request.SchemaColumnsToFind,
	}

	parseBTreePageHeader(context)

	if context.IsInteriorPage() {
		context.CellPointerArrayStart = pageStartOffset + PageHeaderSizeInterior
	}

	page.PageHeader = context.PageHeader
	parseCellPointers(context)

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

// parseBTreePageHeader extracts the B-tree page header from the page data and populates the context
func parseBTreePageHeader(context *PageParseContextRequest) {
	header := &models.PageHeader{
		BTreePageType:     context.PageDataByteArray[context.PageStartOffset+PageHeaderTypeOffset],
		FirstFreeBlock:    readUint16(context.PageDataByteArray, context.PageStartOffset+PageHeaderFirstFreeBlock),
		NumberOfCells:     readUint16(context.PageDataByteArray, context.PageStartOffset+PageHeaderNumCellsOffset),
		ContentAreaStart:  readUint16(context.PageDataByteArray, context.PageStartOffset+PageHeaderContentStart),
		NumberOfFreeBytes: context.PageDataByteArray[context.PageStartOffset+PageHeaderFreeBytes],
	}
	//https://www.sqlite.org/fileformat.html#b_tree_pages
	if header.IsInteriorPage() {
		header.RightPointer = readUint32(context.PageDataByteArray, context.PageStartOffset+PageHeaderRightPointer)
	}

	context.PageHeader = header

}

// parseCellPointers reads the cell pointer array and creates BTreeLeafCell objects with their offsets
func parseCellPointers(context *PageParseContextRequest) {
	cellPointerOffset := context.CellPointerArrayStart

	for i := uint16(0); i < context.NumberOfCells; i++ {
		// BTreeLeafCell pointer is a 16-bit offset relative to the start of the page
		cellRelativeOffset := readUint16(context.PageDataByteArray, cellPointerOffset)
		// cellRelativeOffset is relative to the start of the page data in PageDataByteArray
		// For page 1, PageDataByteArray includes the 100-byte database header, so we need to account for it
		cellAbsoluteOffset := uint16(context.PageStartOffset) + cellRelativeOffset

		shouldIncludeInResults := true
		switch context.GetBTreePageType() {
		case 5:
			// 0x05
			bTreeInteriorCell := &models.BTreeInteriorCell{
				Offset: cellAbsoluteOffset,
			}
			parseCellPayloadsForInteriorTableBTreePage(bTreeInteriorCell, context)
			context.BTreeInteriorCells = append(context.BTreeInteriorCells, bTreeInteriorCell)
		case 13:
			// 0x0d
			cell := &models.BTreeLeafCell{
				Offset: cellAbsoluteOffset,
			}
			shouldIncludeInResults = parseCellPayloadsForLeafTableBTreePage(cell, context)
			if shouldIncludeInResults {
				context.BTreeLeafCells = append(context.BTreeLeafCells, cell)
			}
		case 2:
			// 0x02 - Index interior page
			cell := &models.BTreeIndexInteriorCell{
				Offset: cellAbsoluteOffset,
			}
			shouldIncludeInResults = parseCellPayloadsForBTreeIndexInteriorCell(cell, context)

			for _, rowFieldValue := range cell.RowValuesByColumnIndex {
				if len(context.BTreeIndexLeafCells) == 0 && rowFieldValue.ColName == context.WhereClause.ColumnName && rowFieldValue.Value >= context.WhereClause.Value {
					context.BTreeIndexInteriorCells = append(context.BTreeIndexInteriorCells, cell)
					break
				}
			}
		case 10:
			//0x05 - Index leaf page
			cell := &models.BTreeIndexLeafCell{
				TotalNumberOfBytesOfKeyPayload: 0,
				// The initial portion of the payload is next
				FirstPageOfOverflow: 0,
				Offset:              cellAbsoluteOffset,
			}
			shouldIncludeInResults = parseCellPayloadsForBTreeIndexLeafCell(cell, context)
			for _, rowFieldValue := range cell.RowValuesByColumnIndex {
				if len(context.BTreeIndexLeafCells) == 0 && rowFieldValue.ColName == context.WhereClause.ColumnName && rowFieldValue.Value >= context.WhereClause.Value {
					context.BTreeIndexLeafCells = append(context.BTreeIndexLeafCells, cell)
				}
			}
		}

		cellPointerOffset += 2 // Each cell pointer is 2 bytes
	}
}

func parseCellPayloadsForBTreeIndexInteriorCell(cell *models.BTreeIndexInteriorCell, context *PageParseContextRequest) bool {
	if cell.Offset >= uint16(len(context.PageDataByteArray)) {
		return false // Skip invalid offsets
	}

	// Make a copy of the offset so we don't modify the original
	offset := cell.Offset
	offsetPtr := &offset

	// Read left child pointer (4 bytes)
	if int(offset)+4 > len(context.PageDataByteArray) {
		return false // Not enough bytes for left child pointer
	}
	leftChildPointer := readUint32(context.PageDataByteArray, int(offset))
	offset += 4

	// Read total number of bytes of key payload (varint)
	totalNumberOfBytesOfKeyPayload, _ := ReadVarInt(offsetPtr, context.PageDataByteArray, false)

	// Parse the index cell payload
	cell.RowPayload = ParseIndexCellPayload(offsetPtr, context, int(totalNumberOfBytesOfKeyPayload))

	// The overflow page pointer is only present if the payload overflows
	// Calculate if payload overflows using SQLite formula
	U := int(context.PageSize)
	X := ((U - 12) * 64 / 255) - 23
	P := int(totalNumberOfBytesOfKeyPayload)

	var firstPageOfOverflowPageList uint32 = 0
	if P > X {
		// Payload overflows, so overflow pointer should be present
		// Check bounds before reading
		if int(offset)+4 <= len(context.PageDataByteArray) {
			firstPageOfOverflowPageList = readUint32(context.PageDataByteArray, int(offset))
		}
	}

	cell.LeftChildPointer = int64(leftChildPointer)
	cell.TotalNumberOfBytesOfKeyPayload = int(totalNumberOfBytesOfKeyPayload)
	cell.FirstOverflowPage = int64(firstPageOfOverflowPageList)

	return true
}

func parseCellPayloadsForBTreeIndexLeafCell(cell *models.BTreeIndexLeafCell, context *PageParseContextRequest) bool {
	if cell.Offset >= uint16(len(context.PageDataByteArray)) {
		return false // Skip invalid offsets
	}

	// Make a copy of the offset so we don't modify the original
	offset := cell.Offset
	offsetPtr := &offset

	// Read total number of bytes of key payload (varint)
	totalNumberOfBytesOfKeyPayload, _ := ReadVarInt(offsetPtr, context.PageDataByteArray, false)

	// Parse the index cell payload
	cell.RowPayload = ParseIndexCellPayload(offsetPtr, context, int(totalNumberOfBytesOfKeyPayload))

	// The overflow page pointer is only present if the payload overflows
	// Calculate if payload overflows using SQLite formula
	U := int(context.PageSize)
	X := ((U - 12) * 64 / 255) - 23
	P := int(totalNumberOfBytesOfKeyPayload)

	// Read overflow pointer BEFORE parsing payload (if it exists)
	var firstPageOfOverflowPageList uint32 = 0
	if P > X {
		// Payload overflows, so overflow pointer should be present
		// Check bounds before reading
		if int(*offsetPtr)+4 <= len(context.PageDataByteArray) {
			firstPageOfOverflowPageList = readUint32(context.PageDataByteArray, int(*offsetPtr))
			*offsetPtr += 4 // Advance offset past overflow pointer
		}
	}
	cell.TotalNumberOfBytesOfKeyPayload = int(totalNumberOfBytesOfKeyPayload)
	cell.FirstPageOfOverflow = int64(firstPageOfOverflowPageList)

	return true
}

// parseCellPayloads reads and parses the payload for each cell
func parseCellPayloadsForLeafTableBTreePage(cell *models.BTreeLeafCell, context *PageParseContextRequest) bool {
	if cell.Offset >= uint16(len(context.PageDataByteArray)) {
		return false // Skip invalid offsets
	}

	// Make a copy of the offset so we don't modify the original
	offset := cell.Offset
	offsetPtr := &offset

	// Read cell header: payload size (varint) and row ID (varint)
	cell.TotalBytesOfPayload, _ = ReadVarInt(offsetPtr, context.PageDataByteArray, false)
	cell.RowId, _ = ReadVarInt(offsetPtr, context.PageDataByteArray, false)

	// Parse the cell payload (record data)
	// Pass rowId so INTEGER PRIMARY KEY columns can use it
	cell.RowPayload = ParseCellPayload(offsetPtr, context, cell.RowId)

	// Apply WHERE clause filtering if present
	if context.WhereClause == nil || !context.HasWhereClause() {
		return true
	}
	// Check if the WHERE clause column exists and matches the value

	tableColumnInfo := context.GetSchemaColumnByColumnIndex(context.GetWhereClausePosition())
	if tableColumnInfo == nil || cell.GetRowValueByColumnIndex(tableColumnInfo.Position).Value != context.WhereClause.Value {
		return false
	}

	// We don't need to return any columns that aren't included in the where clause, so delete where clause columns out of the return map
	if _, whereClauseColumnInColumnsToReturn := context.SchemaColumnsToFind[context.GetWhereClausePosition()]; !whereClauseColumnInColumnsToReturn {
		delete(cell.RowPayload.RowValuesByColumnIndex, context.GetWhereClausePosition())
	}

	return true
}

func parseCellPayloadsForInteriorTableBTreePage(cell *models.BTreeInteriorCell, context *PageParseContextRequest) {
	// 0x05
	if cell.Offset >= uint16(len(context.PageDataByteArray)) {
		return
	}

	// Make a copy of the offset so we don't modify the original
	offset := cell.Offset
	offsetPtr := &offset

	// Read cell header: payload size (varint) and row ID (varint)
	leftChildPointer := readUint32(context.PageDataByteArray, int(offset))
	offset += 4
	integerKey, _ := ReadVarInt(offsetPtr, context.PageDataByteArray, false)

	cell.LeftChildPointer = int64(leftChildPointer)
	cell.IntegerKey = int(integerKey)
}

// readUint16 reads a 16-bit unsigned integer from the byte slice at the given offset (big-endian)
func readUint16(data []byte, offset int) uint16 {
	return binary.BigEndian.Uint16(data[offset : offset+2])
}

// readUint32 reads a 32-bit unsigned integer from the byte slice at the given offset (big-endian)
func readUint32(data []byte, offset int) uint32 {
	return binary.BigEndian.Uint32(data[offset : offset+4])
}
