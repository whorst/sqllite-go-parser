package infrastrcture

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"github.com/codecrafters-io/sqlite-starter-go/app/infrastrcture/payload"
	"github.com/codecrafters-io/sqlite-starter-go/app/models"
	"strconv"
)

// GetCellsOfRecords processes all cells (records) in the database
func GetCellsOfRecords(databaseInfo *models.DatabaseInfo, header []byte) {
	decoder := NewDecoder(databaseInfo.Encoding)

	for _, record := range databaseInfo.Records {
		// Cells consist of a record size, a rowID (both VarInts) and a Record in Record format
		currOffset := record.RecordOffset
		readCellHeaders(&currOffset, header, record)
		readCellBodies(&currOffset, header, record, decoder)
	}
}

// readCellHeaders parses the cell header (record size, row ID, header size, serial type codes)
func readCellHeaders(currOffset *uint16, header []byte, record *models.Record) {
	recordSize, _ := GetVarInt(currOffset, header, false)
	rowId, _ := GetVarInt(currOffset, header, false)

	// headerSize is in RecordFormat and specifies the number of bytes in the header. This will tell you how many
	// bytes are used to create a serial type code
	headerSize, _ := GetVarInt(currOffset, header, false)
	var totalBytesRead uint64 = 0
	for totalBytesRead < headerSize-1 {
		// Serial type codes indicate the data type of each column
		serialTypeCode, readBytes := GetVarInt(currOffset, header, false)
		record.SerialTypeCodes = append(record.SerialTypeCodes, serialTypeCode)
		totalBytesRead += readBytes
	}

	if false {
		fmt.Printf("Record Size: %v, Row ID: %v, Header Size: %v, Serial Type Codes: %d \n\n", recordSize, rowId, headerSize, record.SerialTypeCodes)
	}
}

// readCellBodies parses the cell body (actual data)
func readCellBodies(currOffset *uint16, header []byte, record *models.Record, decoder Decoder) {
	for _, serialTypeCode := range record.SerialTypeCodes {
		switch serialTypeCode {
		case payload.SerialTypeInt1:
			// 1-byte signed integer
			var value uint8
			if err := binary.Read(bytes.NewReader(header[*currOffset:*currOffset+1]), binary.BigEndian, &value); err != nil {
				fmt.Println("Failed to read integer:", err)
			}
			record.ColumnInfo = append(record.ColumnInfo, strconv.Itoa(int(value)))
			*currOffset += 1
		default:
			// Text or BLOB: (N-13)/2 bytes for text (odd N), (N-12)/2 bytes for BLOB (even N)
			var lengthOfDataInBytes = (uint16(serialTypeCode) - payload.SerialTypeTextBase) / 2
			currentTextBytes := header[*currOffset : *currOffset+lengthOfDataInBytes]
			retString := decoder.Decode(currentTextBytes)
			record.ColumnInfo = append(record.ColumnInfo, retString)
			*currOffset += lengthOfDataInBytes
		}
	}
}
