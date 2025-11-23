package infrastrcture

import (
	"encoding/binary"

	"github.com/codecrafters-io/sqlite-starter-go/app/models"
)

// PageParseContextRequest contains all the context needed for parsing a B-tree page
type PageParseContextRequest struct {
	PageData              []byte
	PageHeader            *models.PageHeader
	CellPointerArrayStart int
	Page                  *models.Page
	PageStartOffset       int
	DatabaseInfo          models.DatabaseInfo
	TableRecord           models.TableRecord
	WhereClause           *models.WhereClause
	ColumnsToFind         map[int]*models.SchemaColumnInfo
}

// ParseBTreePage parses a B-tree page and extracts all cells with their payloads
func ParseBTreePage(pageData []byte, databaseInfo models.DatabaseInfo, record models.TableRecord, whereClause *models.WhereClause, columnsToFind map[int]*models.SchemaColumnInfo, pageOffset int64) *models.Page {
	page := &models.Page{
		PageHeader:         nil,
		BTreeLeafCells:     []*models.BTreeLeafCell{},
		BTreeInteriorCells: []*models.BTreeInteriorCell{},
	}

	actualPageNumber := int((pageOffset / int64(databaseInfo.PageSize)) + 1)
	pageStartOffset := getPageStartOffset(actualPageNumber) // Use actual page number, not root page!

	context := &PageParseContextRequest{
		PageData:              pageData,
		PageHeader:            nil, // Will be set by parseBTreePageHeader
		CellPointerArrayStart: pageStartOffset + PageHeaderSize,
		Page:                  page,
		PageStartOffset:       pageStartOffset,
		DatabaseInfo:          databaseInfo,
		TableRecord:           record,
		WhereClause:           whereClause,
		ColumnsToFind:         columnsToFind,
	}

	// The cell pointer array immediately follows the B-tree page header

	parseBTreePageHeader(context)

	if context.PageHeader.IsInteriorPage() {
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
		BTreePageType:     context.PageData[context.PageStartOffset+PageHeaderTypeOffset],
		FirstFreeBlock:    readUint16(context.PageData, context.PageStartOffset+PageHeaderFirstFreeBlock),
		NumberOfCells:     readUint16(context.PageData, context.PageStartOffset+PageHeaderNumCellsOffset),
		ContentAreaStart:  readUint16(context.PageData, context.PageStartOffset+PageHeaderContentStart),
		NumberOfFreeBytes: context.PageData[context.PageStartOffset+PageHeaderFreeBytes],
	}
	//https://www.sqlite.org/fileformat.html#b_tree_pages
	if header.IsInteriorPage() {
		header.RightPointer = readUint32(context.PageData, context.PageStartOffset+PageHeaderRightPointer)
	}

	context.PageHeader = header

}

// parseCellPointers reads the cell pointer array and creates BTreeLeafCell objects with their offsets
func parseCellPointers(context *PageParseContextRequest) {
	cellPointerOffset := context.CellPointerArrayStart

	for i := uint16(0); i < context.PageHeader.NumberOfCells; i++ {
		// BTreeLeafCell pointer is a 16-bit offset relative to the start of the page
		cellRelativeOffset := readUint16(context.PageData, cellPointerOffset)
		// Convert to absolute offset within the pageData buffer
		cellAbsoluteOffset := uint16(context.PageStartOffset) + cellRelativeOffset

		shouldIncludeInResults := true
		switch context.PageHeader.BTreePageType {
		case 5:
			// 0x05
			bTreeInteriorCell := &models.BTreeInteriorCell{
				Offset: cellAbsoluteOffset,
			}
			parseCellPayloadsForInteriorTableBTreePage(bTreeInteriorCell, context)
			context.Page.BTreeInteriorCells = append(context.Page.BTreeInteriorCells, bTreeInteriorCell)
		case 13:
			// 0x0d
			cell := &models.BTreeLeafCell{
				Offset: cellAbsoluteOffset,
			}
			shouldIncludeInResults = parseCellPayloadsForLeafTableBTreePage(cell, context)
			if shouldIncludeInResults {
				context.Page.BTreeLeafCells = append(context.Page.BTreeLeafCells, cell)
			}
		}
		cellPointerOffset += 2 // Each cell pointer is 2 bytes
	}
}

// parseCellPayloads reads and parses the payload for each cell
func parseCellPayloadsForLeafTableBTreePage(cell *models.BTreeLeafCell, context *PageParseContextRequest) bool {
	if cell.Offset >= uint16(len(context.PageData)) {
		return false // Skip invalid offsets
	}

	// Make a copy of the offset so we don't modify the original
	offset := cell.Offset
	offsetPtr := &offset

	// Read cell header: payload size (varint) and row ID (varint)
	cell.TotalBytesOfPayload, _ = ReadVarInt(offsetPtr, context.PageData, false)
	cell.RowId, _ = ReadVarInt(offsetPtr, context.PageData, false)

	// Parse the cell payload (record data)
	// Pass rowId so INTEGER PRIMARY KEY columns can use it
	cell.RowPayload = ParseCellPayload(offsetPtr, context, cell.RowId)

	// Apply WHERE clause filtering if present
	if context.WhereClause == nil || !context.WhereClause.HasWhereClause() {
		return true
	}
	// Check if the WHERE clause column exists and matches the value

	tableColumnInfo, exists := context.TableRecord.SchemaColumnsByName[context.WhereClause.ColumnName]
	if !exists || cell.RowPayload.RowValuesByColumnIndex[tableColumnInfo.Position].Value != context.WhereClause.Value {
		return false
	}

	// We don't need to return any columns that aren't included in the where clause, so delete where clause columns out of the return map
	if _, whereClauseColumnInColumnsToReturn := context.ColumnsToFind[context.WhereClause.Position]; !whereClauseColumnInColumnsToReturn {
		delete(cell.RowPayload.RowValuesByColumnIndex, context.WhereClause.Position)
	}

	return true
}

func parseCellPayloadsForInteriorTableBTreePage(cell *models.BTreeInteriorCell, context *PageParseContextRequest) {
	// 0x05
	if cell.Offset >= uint16(len(context.PageData)) {
		return
	}

	// Make a copy of the offset so we don't modify the original
	offset := cell.Offset
	offsetPtr := &offset

	// Read cell header: payload size (varint) and row ID (varint)
	leftChildPointer := readUint32(context.PageData, int(offset))
	offset += 4
	integerKey, _ := ReadVarInt(offsetPtr, context.PageData, false)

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
