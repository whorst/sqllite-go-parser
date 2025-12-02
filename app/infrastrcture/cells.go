package infrastrcture

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"strconv"
	"strings"

	"github.com/codecrafters-io/sqlite-starter-go/app/models"
)

// ParseSchemaRecordData parses the schema record data (headers and bodies) for all table definitions
// This extracts table schema information from the sqlite_master table
func ParseSchemaRecordData(databaseInfo *models.DatabaseInfo, header []byte) {
	decoder := NewDecoder(databaseInfo.Encoding)

	for _, record := range databaseInfo.TableRecords {
		// Schema records consist of: record size, rowID (both VarInts), and data in Record format
		currentOffset := record.RecordOffset
		readSchemaRecordHeader(&currentOffset, header, record)
		readSchemaRecordBody(&currentOffset, header, record, decoder)
		ExtractColumnDefinitions(record, databaseInfo)
		BuildColumnObjects(record, databaseInfo)
	}
}

// readSchemaRecordHeader reads the schema record header to extract serial type codes
// Reads: record size, row ID, header size, and all serial type codes
func readSchemaRecordHeader(currentOffset *uint16, header []byte, record *models.TableRecord) {
	recordSize, _ := ReadVarInt(currentOffset, header, false)
	_, rowId := ReadVarInt(currentOffset, header, false)

	// Header size specifies the total number of bytes in the header (including this varint)
	// This tells us how many bytes are used for serial type codes
	headerSize, _ := ReadVarInt(currentOffset, header, false)
	totalBytesRead := uint64(0)

	// Read all serial type codes until we've consumed the entire header
	for totalBytesRead < headerSize-1 {
		// Serial type codes indicate the data type of each field in the schema record
		serialTypeCode, bytesRead := ReadVarInt(currentOffset, header, false)
		record.SerialTypeCodes = append(record.SerialTypeCodes, serialTypeCode)
		totalBytesRead += bytesRead
	}

	if false {
		fmt.Printf("TableRecord Size: %v, Row ID: %v, Header Size: %v, Serial Type Codes: %d \n\n", recordSize, rowId, headerSize, record.SerialTypeCodes)
	}
}

// readSchemaRecordBody reads the schema record body data to populate ColumnInfo
// This extracts the actual values: table type, table name, root page number, and CREATE statement
func readSchemaRecordBody(currentOffset *uint16, header []byte, record *models.TableRecord, decoder Decoder) {
	// Read all field values based on the serial type codes extracted in the header
	for _, serialTypeCode := range record.SerialTypeCodes {
		switch serialTypeCode {
		case SerialType24BitTwosComplementInt:
			intVal := readInt24FromBytes(header, int(*currentOffset))
			record.ColumnInfo = append(record.ColumnInfo, strconv.Itoa(int(intVal)))
			*currentOffset += 3
		case SerialTypeInt1:
			// 1-byte signed integer (used for root page numbers)
			var integerValue uint8
			if err := binary.Read(bytes.NewReader(header[*currentOffset:*currentOffset+1]), binary.BigEndian, &integerValue); err != nil {
				fmt.Println("Failed to read integer:", err)
			}
			record.ColumnInfo = append(record.ColumnInfo, strconv.Itoa(int(integerValue)))
			*currentOffset += 1
		default:
			// Text or BLOB: (N-13)/2 bytes for text (odd N), (N-12)/2 bytes for BLOB (even N)
			dataLength := (int16(serialTypeCode) - SerialTypeTextBase) / 2
			fmt.Println(">>>>>>>>>>>> ", int(dataLength), serialTypeCode)
			dataBytes := header[int(*currentOffset) : int(*currentOffset)+int(dataLength)]
			decodedValue := decoder.Decode(dataBytes)
			record.ColumnInfo = append(record.ColumnInfo, decodedValue)
			*currentOffset += uint16(dataLength)
		}
	}
}

// ExtractColumnDefinitions extracts column definitions from the CREATE TABLE statement
// Parses the column definitions and stores them in DatabaseInfo.ColumnDefinitions map
func ExtractColumnDefinitions(record *models.TableRecord, databaseInfo *models.DatabaseInfo) {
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

// BuildColumnObjects creates SchemaColumnInfo objects from the parsed column definitions
// Initializes the SchemaColumnsByIndex and SchemaColumnsByName maps for the table record
func BuildColumnObjects(record *models.TableRecord, databaseInfo *models.DatabaseInfo) {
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

	// Create SchemaColumnInfo objects from the parsed column definitions
	record.SchemaColumnsByIndex = make(map[int]*models.SchemaColumnInfo)
	record.SchemaColumnsByName = make(map[string]*models.SchemaColumnInfo)

	for columnIndex, columnDef := range columnDefs {
		// Split by space to get column name and type
		nameAndTypesArray := strings.Fields(columnDef)
		if len(nameAndTypesArray) == 0 {
			continue
		}
		// Create column using the parsed CREATE statement information
		column := &models.SchemaColumnInfo{
			Name:     nameAndTypesArray[0],
			RawInfo:  nameAndTypesArray,
			Position: columnIndex,
		}
		record.SchemaColumnsByIndex[columnIndex] = column
		record.SchemaColumnsByName[column.Name] = column
	}
}
