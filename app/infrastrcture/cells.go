package infrastrcture

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"github.com/codecrafters-io/sqlite-starter-go/app/models"
	"strconv"
)

// readCells processes all cells (records) in the database
func ReadCells(databaseInfo *models.DatabaseInfo, header []byte) {
	decoder := Decoder{Encoding: databaseInfo.Encoding}

	for _, record := range databaseInfo.Records {
		//Cells consist of a record size, a rowID (both VarInts) and a Record in Record format
		var currOffset = record.RecordOffset
		readCellHeaders(&currOffset, header, record)
		readCellBodies(&currOffset, header, record, decoder)
	}
}

// readCellHeaders parses the cell header (record size, row ID, header size, serial type codes)
func readCellHeaders(currOffset *uint16, header []byte, record *models.Record) {
	recordSize, _ := getVarInt(currOffset, header, false)
	rowId, _ := getVarInt(currOffset, header, false)

	// headerSize is in RecordFormat and specifies the number of bytes in the header. This will tell you how many
	// bytes are used to create a serial type code
	headerSize, _ := getVarInt(currOffset, header, false)
	var totalBytesRead uint64 = 0
	for totalBytesRead < headerSize-1 {
		// Serial type codes indicate the data type of each column
		serialTypeCode, readBytes := getVarInt(currOffset, header, false)
		record.SerialTypeCodes = append(record.SerialTypeCodes, serialTypeCode)
		totalBytesRead += readBytes
	}

	if false {
		fmt.Printf("Record Size: %v, Row ID: %v, Header Size: %v, Serial Type Codes: %d \n\n", recordSize, rowId, headerSize, record.SerialTypeCodes)
	}
}

// readCellBodies parses the cell body (actual data)
func readCellBodies(currOffset *uint16, header []byte, record *models.Record, decoder Decoder) {
	for _, currSerialTypeCode := range record.SerialTypeCodes {
		switch currSerialTypeCode {
		case 1:
			var twosComplement uint8
			if err := binary.Read(bytes.NewReader(header[*currOffset:*currOffset+1]), binary.BigEndian, &twosComplement); err != nil {
				fmt.Println("Failed to read integer:", err)
			}
			twoComplementString := strconv.Itoa(int(twosComplement))
			record.ColumnInfo = append(record.ColumnInfo, twoComplementString)
			*currOffset += 1
		default:
			var lengthOfDataInBytes = (uint16(currSerialTypeCode) - 13) / 2
			currentTextBytes := header[*currOffset : *currOffset+lengthOfDataInBytes]
			retString := decoder.Decode(currentTextBytes)
			record.ColumnInfo = append(record.ColumnInfo, retString)
			*currOffset += lengthOfDataInBytes
		}
	}
}

// getVarInt reads a variable-length integer from the header
func getVarInt(offset *uint16, header []byte, shouldLog bool) (uint64, uint64) {
	var headerSize byte
	mostSignificantBit := 1
	var total uint64 = 0
	var numberOfBytesRead uint64 = 0

	for mostSignificantBit >= 1 {
		if err := binary.Read(bytes.NewReader(header[*offset:]), binary.BigEndian, &headerSize); err != nil {
			fmt.Println("Failed to read integer:", err)
			return 0, 0
		}
		// Most significant bit is a flag that checks if there's another byte to consume after this, 1 means yes and 0 means no
		mostSignificantBit = int(headerSize & byte(0x80))
		// These are the value bits that we add to total. We accomplish this by shifting left total and doing an or operations
		// on the value bits
		valueBits := uint64(headerSize & byte(0x7f))
		total = total<<7 | valueBits
		if shouldLog {
			fmt.Printf("most significant bit: %v, value bits: %b, \n", mostSignificantBit, valueBits)
		}
		*offset += 1
		numberOfBytesRead += 1
	}
	return total, numberOfBytesRead
}
