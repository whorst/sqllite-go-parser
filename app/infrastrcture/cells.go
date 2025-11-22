package infrastrcture

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"github.com/codecrafters-io/sqlite-starter-go/app/models"
	"strconv"
	"strings"
)

// ParseRecordCellData parses the cell data (headers and bodies) for all records in the database
func ParseRecordCellData(databaseInfo *models.DatabaseInfo, header []byte) {
	decoder := NewDecoder(databaseInfo.Encoding)

	for _, record := range databaseInfo.TableRecords {
		// Cells consist of a record size, a rowID (both VarInts) and a TableRecord in TableRecord format
		currOffset := record.RecordOffset
		readCellHeaders(&currOffset, header, record)
		readCellBodies(&currOffset, header, record, decoder)
		ParseCreateStatement(record, databaseInfo)
		CreateColumns(record, databaseInfo)
	}
}

// readCellHeaders parses the cell header (record size, row ID, header size, serial type codes)
func readCellHeaders(currOffset *uint16, header []byte, record *models.TableRecord) {
	recordSize, _ := ReadVarInt(currOffset, header, false)
	_, rowId := ReadVarInt(currOffset, header, false)

	// headerSize is in RecordFormat and specifies the number of bytes in the header. This will tell you how many
	// bytes are used to create a serial type code
	headerSize, _ := ReadVarInt(currOffset, header, false)
	var totalBytesRead uint64 = 0
	for totalBytesRead < headerSize-1 {
		// Serial type codes indicate the data type of each column
		serialTypeCode, readBytes := ReadVarInt(currOffset, header, false)
		record.SerialTypeCodes = append(record.SerialTypeCodes, serialTypeCode)
		totalBytesRead += readBytes
	}

	if false {
		fmt.Printf("TableRecord Size: %v, Row ID: %v, Header Size: %v, Serial Type Codes: %d \n\n", recordSize, rowId, headerSize, record.SerialTypeCodes)
	}
}

// readCellBodies parses the cell body (actual data) to populate ColumnInfo
func readCellBodies(currOffset *uint16, header []byte, record *models.TableRecord, decoder Decoder) {
	// Read all the data to populate ColumnInfo (including CREATE statement)
	for _, serialTypeCode := range record.SerialTypeCodes {
		switch serialTypeCode {
		case SerialTypeInt1:
			// 1-byte signed integer
			var value uint8
			if err := binary.Read(bytes.NewReader(header[*currOffset:*currOffset+1]), binary.BigEndian, &value); err != nil {
				fmt.Println("Failed to read integer:", err)
			}
			record.ColumnInfo = append(record.ColumnInfo, strconv.Itoa(int(value)))
			*currOffset += 1
		default:
			// Text or BLOB: (N-13)/2 bytes for text (odd N), (N-12)/2 bytes for BLOB (even N)
			var lengthOfDataInBytes = (uint16(serialTypeCode) - SerialTypeTextBase) / 2
			currentTextBytes := header[*currOffset : *currOffset+lengthOfDataInBytes]
			retString := decoder.Decode(currentTextBytes)
			record.ColumnInfo = append(record.ColumnInfo, retString)
			*currOffset += lengthOfDataInBytes
		}
	}
}

// ParseCreateStatement parses the CREATE statement and extracts column definitions
// Stores the parsed definitions in DatabaseInfo.ColumnDefinitions map
func ParseCreateStatement(record *models.TableRecord, databaseInfo *models.DatabaseInfo) {
	// Skip parsing if columns already exist or if this is sqlite_sequence
	if record.HasColumns() || record.GetTableName() == "sqlite_sequence" {
		return
	}

	// Get the CREATE statement
	createStatement := record.GetCreateStatement()
	if createStatement == "" {
		return
	}

	// Find the opening parenthesis
	openParen := strings.Index(createStatement, "(")
	if openParen == -1 {
		return
	}

	// Find the closing parenthesis
	closeParen := strings.LastIndex(createStatement, ")")
	if closeParen == -1 || closeParen <= openParen {
		return
	}

	// Extract the column definitions between parentheses
	columnDefs := createStatement[openParen+1 : closeParen]

	// Split by comma to get individual column definitions
	columnDefsArray := strings.Split(columnDefs, ",")

	// Trim and filter empty definitions
	parsedDefs := []string{}
	for _, columnDef := range columnDefsArray {
		columnDef = strings.TrimSpace(columnDef)
		if columnDef != "" {
			parsedDefs = append(parsedDefs, columnDef)
		}
	}

	// Store the parsed definitions in DatabaseInfo
	tableName := record.GetTableName()
	databaseInfo.ColumnDefinitions[tableName] = parsedDefs
}

// CreateColumns creates Column objects from the parsed column definitions stored in DatabaseInfo
func CreateColumns(record *models.TableRecord, databaseInfo *models.DatabaseInfo) {
	// Skip column creation if columns already exist
	if record.HasColumns() {
		return
	}

	// Get the parsed column definitions from DatabaseInfo
	tableName := record.GetTableName()
	columnDefs, exists := databaseInfo.ColumnDefinitions[tableName]
	if !exists || len(columnDefs) == 0 {
		return
	}

	// Create Column objects from the parsed column definitions
	record.ColumnsByIndex = make(map[int]*models.Column)
	record.ColumnsByName = make(map[string]*models.Column)

	for columnIndex, columnDef := range columnDefs {
		// Split by space to get column name and type
		nameAndTypesArray := strings.Fields(columnDef)
		if len(nameAndTypesArray) == 0 {
			continue
		}
		// Create column using the parsed CREATE statement information
		column := &models.Column{
			Name:     nameAndTypesArray[0],
			RawInfo:  nameAndTypesArray,
			Position: columnIndex,
		}
		record.ColumnsByIndex[columnIndex] = column
		record.ColumnsByName[column.Name] = column
	}
}
