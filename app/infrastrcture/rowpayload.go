package infrastrcture

import (
	"fmt"
	"strconv"

	"github.com/codecrafters-io/sqlite-starter-go/app/models"
)

// Serial type code constants for SQLite record format
const (
	SerialTypeNULL                   = 0  // NULL value
	SerialType16BitTwosComplementInt = 2  // Reserved for internal use
	SerialType24BitTwosComplementInt = 3  // Reserved for internal use
	SerialTypeZero                   = 8  // 0 (zero)
	SerialTypeOne                    = 9  // 1 (one)
	SerialTypeEmptyString            = 12 // Empty string
	SerialTypeEmptyBlob              = 13 // Empty blob
	SerialTypeReserved               = 10 // Reserved for internal use

	// Serial type calculation constants
	SerialTypeBlobBase = 12 // BLOB: (N-12)/2 bytes (for even N >= 12)
	SerialTypeTextBase = 13 // Text: (N-13)/2 bytes (for odd N >= 13)
	SerialTypeInt1     = 1  // 1-byte signed integer
)

// ParseCellPayload parses a cell's payload (record data) from the page data
// Returns a RowPayload struct containing the column values and metadata
// rowId is the rowid from the cell header (used for INTEGER PRIMARY KEY columns)
func ParseCellPayload(offset *uint16, context *PageParseContextRequest, rowId uint64) *models.RowPayload {
	payload := &models.RowPayload{}
	decoder := NewDecoder(context.Encoding)

	// Read the header size varint - this tells us total bytes in header including this varint
	headerSize, _ := ReadVarInt(offset, context.PageDataByteArray, false)
	payload.HeaderSize = headerSize

	// Read all serial type codes from the header and populate payload
	parseSerialTypes(offset, context, payload)

	// Parse the actual column values based on the serial types and populate payload
	parseColumnValues(offset, context, payload, decoder, rowId)

	return payload
}

// ParseIndexCellPayload parses an index cell's payload (record data) from the page data
// Index cells use the same record format as table cells, but without a rowId in the header
// totalBytes is the total number of bytes in the key payload (for validation)
// Returns a RowPayload struct containing the indexed column values and metadata
func ParseIndexCellPayload(offset *uint16, context *PageParseContextRequest, totalBytes int) *models.RowPayload {
	payload := &models.RowPayload{}
	decoder := NewDecoder(context.Encoding)

	// Read the header size varint - this tells us total bytes in header including this varint
	headerSize, _ := ReadVarInt(offset, context.PageDataByteArray, false)
	payload.HeaderSize = headerSize

	// Read all serial type codes from the header and populate payload
	parseSerialTypes(offset, context, payload)

	// Parse the actual column values based on the serial types and populate payload
	// Index cells don't have rowId, so we parse all values normally (no INTEGER PRIMARY KEY special case)
	parseColumnValues(offset, context, payload, decoder, 69696)

	result := []string{}
	printthis := totalBytes == -699

	for _, v := range payload.RowValuesByColumnIndex {
		//if v.ColName == "id" {
		//	printthis = true
		//}
		aaaaa := v
		_ = aaaaa
		result = append(result, fmt.Sprintf("%s: %s,", v.ColName, v.Value))
	}

	if printthis {
		fmt.Printf("Record Values: %+v \n\n", result)
	}
	return payload
}

// parseSerialTypes reads all serial type codes from the record header and populates the payload
func parseSerialTypes(offset *uint16, context *PageParseContextRequest, payload *models.RowPayload) {
	// Initialize the map
	payload.SerialTypes = make(map[int]uint64)

	var totalBytesRead uint64 = 0
	index := 0

	if payload.HeaderSize == 0 {
		return
	}
	// Read serial types until we've consumed all bytes in the header (minus the size varint itself)
	for totalBytesRead < payload.HeaderSize-1 {
		serialType, readBytes := ReadVarInt(offset, context.PageDataByteArray, false)
		payload.SerialTypes[index] = serialType
		totalBytesRead += readBytes
		index++
	}
}

// parseColumnValues parses the actual column values based on their serial types and populates the payload
// rowId is used for INTEGER PRIMARY KEY columns (which have serial type 0 at index 0)
func parseColumnValues(offset *uint16, context *PageParseContextRequest, payload *models.RowPayload, decoder Decoder, rowId uint64) {
	// Initialize maps once before the loop
	payload.RowValuesByColumnIndex = make(map[int]*models.RowFieldValue)
	payload.RowValuesByColumnName = make(map[string]*models.RowFieldValue)

	// Iterate over serial types map in order (keys are indices)
	for index := 0; index < len(payload.SerialTypes); index++ {
		serialType, exists := payload.SerialTypes[index]
		if !exists {
			continue
		}

		// Check if this is an INTEGER PRIMARY KEY column (index 0 with serial type 0)
		// In SQLite, INTEGER PRIMARY KEY columns are stored as rowid, not in the payload
		// The payload has serial type 0 (NULL) for such columns
		var value string
		if index == 0 && serialType == 0 {
			// Check if the first column is likely an INTEGER PRIMARY KEY
			// If serial type is 0 at index 0, use rowId as the value
			value = fmt.Sprintf("%d", rowId)
		} else {
			value = parseValueBySerialType(offset, context.PageDataByteArray, serialType, decoder)
		}

		isCurrColumnWhereClauseColumn := false

		if context.WhereClause != nil && context.HasWhereClause() && index == context.GetWhereClausePosition() {
			isCurrColumnWhereClauseColumn = true
		}
		_, isWantedColumn := context.SchemaColumnsToFind[index]

		isColumnNeeded := isCurrColumnWhereClauseColumn || isWantedColumn

		if !isColumnNeeded {
			continue
		}

		// Get column by index from the map
		schemaColumn := context.GetSchemaColumnByColumnIndex(index)
		if schemaColumn == nil && !context.TableRecord.IsIndex {
			continue
		}

		var colName string

		if schemaColumn == nil && context.TableRecord.IsIndex {
			colName = "id"
		} else {
			colName = schemaColumn.Name
		}

		colVal := &models.RowFieldValue{
			ColName:    colName,
			SerialType: serialType,
			Value:      value,
		}

		payload.RowValuesByColumnIndex[index] = colVal
		payload.RowValuesByColumnName[colName] = colVal
	}
}

// parseValueBySerialType parses a single value based on its serial type code
func parseValueBySerialType(offset *uint16, pageDataByteArray []byte, serialType uint64, decoder Decoder) string {
	switch serialType {
	case SerialTypeNULL, SerialTypeZero, SerialTypeOne, SerialTypeEmptyString, SerialTypeEmptyBlob:
		// Zero-byte values: NULL, 0, 1, empty string, empty blob
		// We append empty string to maintain correct index mapping with column positions
		return ""

	case SerialType16BitTwosComplementInt:
		intVal := readInt16FromBytes(pageDataByteArray, int(*offset))
		*offset += 2
		return strconv.FormatUint(uint64(intVal), 10)
	case SerialType24BitTwosComplementInt:
		// Check bounds before reading
		if int(*offset)+3 > len(pageDataByteArray) {
			return ""
		}
		intVal := readInt24FromBytes(pageDataByteArray, int(*offset))
		*offset += 3
		return strconv.FormatUint(uint64(intVal), 10)

	case SerialTypeReserved:
		// Reserved for internal use - read as varint but don't use the value
		ReadVarInt(offset, pageDataByteArray, false)
		return ""

	default:
		return parseVariableLengthValue(offset, pageDataByteArray, serialType, decoder)
	}
}

// parseVariableLengthValue parses BLOB or text values based on serial type
func parseVariableLengthValue(offset *uint16, pageDataByteArray []byte, serialType uint64, decoder Decoder) string {
	var dataLength uint16
	var isText bool

	if serialType%2 == 0 {
		// BLOB: (N-12)/2 bytes
		dataLength = (uint16(serialType) - SerialTypeBlobBase) / 2
		isText = false
	} else {
		// Text: (N-13)/2 bytes
		dataLength = (uint16(serialType) - SerialTypeTextBase) / 2
		isText = true
	}

	// Bounds check
	if *offset >= uint16(len(pageDataByteArray)) || *offset+dataLength > uint16(len(pageDataByteArray)) {
		// Bounds check failed - return empty string to maintain array length
		return ""
	}

	// Extract the data bytes
	dataBytes := pageDataByteArray[*offset : *offset+dataLength]
	*offset += dataLength

	// Decode if it's text, otherwise return as raw string
	if isText {
		return decoder.Decode(dataBytes)
	}
	return string(dataBytes)
}
