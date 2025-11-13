package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"log"
	"os"
	// Available if you need it!
	// "github.com/xwb1989/sqlparser"
)

// Usage: your_program.sh sample.db .dbinfo
func main() {
	databaseFilePath := os.Args[1]
	command := os.Args[2]
	header := make([]byte, 4096)

	switch command {
	case ".tables":
		databaseFile, err := os.Open(databaseFilePath)
		if err != nil {
			log.Fatal(err)
		}
		_, err = databaseFile.Read(header)
		if err != nil {
			log.Fatal(err)
		}

		databaseInfo := getDatabaseInfo(&header)
		fmt.Printf("database page size: %v\n", databaseInfo.pageSize)
		fmt.Printf("number of tables: %v\n", databaseInfo.tableAmount)

	case ".dbinfo":
		databaseFile, err := os.Open(databaseFilePath)
		if err != nil {
			log.Fatal(err)
		}
		_, err = databaseFile.Read(header)
		if err != nil {
			log.Fatal(err)
		}

		databaseInfo := getDatabaseInfo(&header)
		fmt.Printf("database page size: %v\n", databaseInfo.pageSize)
		fmt.Printf("number of tables: %v\n", databaseInfo.tableAmount)

		readSqlLitePage(&databaseInfo, databaseInfo.tableAmount, &header)
		readCells(&databaseInfo, header)
		for index := range databaseInfo.records {
			if databaseInfo.records[index].columnInfo[2] == "sqlite_sequence" {
				continue
			}
			fmt.Printf("%s ", databaseInfo.records[index].columnInfo[2])
		}

	default:
		fmt.Println("Unknown command", command)
		os.Exit(1)
	}
}

func getDatabaseInfo(header *[]byte) DatabaseInfo {
	databaseInfo := readFileHeader(header)
	tableAmount := readPageHeader(header)
	databaseInfo.tableAmount = tableAmount
	return databaseInfo
}

func readCells(databaseInfo *DatabaseInfo, header []byte) {

	decoder := Decoder{encoding: databaseInfo.encoding}

	for _, record := range databaseInfo.records {

		//Cells consist of a record size, a rowID (both VarInts) and a Record in Record format
		var currOffset = record.recordOffset
		readCellHeaders(&currOffset, header, record)
		readCellBodies(&currOffset, header, record, decoder)
	}

}

func readCellBodies(currOffset *uint16, header []byte, record *Record, decoder Decoder) {
	for _, currSerialTypeCode := range record.serialTypeCodes {
		switch currSerialTypeCode {
		case 1:
			var lengthOfDataInBytes uint16 = 1
			var twosComplement uint8
			if err := binary.Read(bytes.NewReader(header[16:18]), binary.BigEndian, &twosComplement); err != nil {
				fmt.Println("Failed to read integer:", err)
			}
			record.columnInfo = append(record.columnInfo, string(twosComplement))
			*currOffset += lengthOfDataInBytes
		default:
			var lengthOfDataInBytes = (uint16(currSerialTypeCode) - 13) / 2
			currentTextBytes := header[*currOffset : *currOffset+lengthOfDataInBytes]
			retString := decoder.decode(currentTextBytes)
			record.columnInfo = append(record.columnInfo, retString)
			*currOffset += lengthOfDataInBytes
		}
	}
}

func readCellHeaders(currOffset *uint16, header []byte, record *Record) {
	recordSize, _ := getVarInt(currOffset, header, false)
	rowId, _ := getVarInt(currOffset, header, false)

	// headerSize is in RecordFormat and specifies the number of bytes in the header. This will tell you how many
	// bytes are used to create a serial type code
	headerSize, _ := getVarInt(currOffset, header, false)
	var totalBytesRead uint64 = 0
	for totalBytesRead < headerSize-1 {
		// Serial type codes indicate the data type of each column
		serialTypeCode, readBytes := getVarInt(currOffset, header, false)
		record.serialTypeCodes = append(record.serialTypeCodes, serialTypeCode)
		totalBytesRead += readBytes
	}

	if false {
		fmt.Printf("Record Size: %v, Row ID: %v, Header Size: %v, Serial Type Codes: %d \n\n", recordSize, rowId, headerSize, record.serialTypeCodes)
	}
}

func readSqlLitePage(databaseInfo *DatabaseInfo, numberOfCells uint16, header *[]byte) {
	// How many bytes? Starting at 108
	retVal := make([]uint16, 0)
	var offset uint16
	startIndex := 108
	// We subtract 1 because we don't count the SQLLite Schema
	for range numberOfCells {
		if err := binary.Read(bytes.NewReader((*header)[startIndex:startIndex+2]), binary.BigEndian, &offset); err != nil {
			fmt.Println("Failed to read integer:", err)
		}

		retVal = append(retVal, offset)
		databaseInfo.records = append(databaseInfo.records, &Record{
			recordOffset:    offset,
			serialTypeCodes: []uint64{},
		})
		startIndex += 2
	}

}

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

func readPageHeader(header *[]byte) uint16 {
	// 8-12 bytes after the file header starting at 100
	var tableSize uint16
	if err := binary.Read(bytes.NewReader((*header)[103:105]), binary.BigEndian, &tableSize); err != nil {
		fmt.Println("Failed to read integer:", err)
		return 0
	}
	return tableSize
}

func readFileHeader(header *[]byte) DatabaseInfo {
	// First 100 Bytes
	var pageSize uint16
	if err := binary.Read(bytes.NewReader((*header)[16:18]), binary.BigEndian, &pageSize); err != nil {
		fmt.Println("Failed to read integer:", err)
		return DatabaseInfo{}
	}

	var encoding uint32
	if err := binary.Read(bytes.NewReader((*header)[56:60]), binary.BigEndian, &encoding); err != nil {
		fmt.Println("Failed to read integer:", err)
		return DatabaseInfo{}
	}
	return DatabaseInfo{pageSize, encoding, 0, []*Record{}}
}
