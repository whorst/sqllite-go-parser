package infrastrcture

import (
	"bytes"
	"encoding/binary"
	"fmt"

	"github.com/codecrafters-io/sqlite-starter-go/app/models"
)

// ParseDatabaseInfo parses the database header and first page header to extract database metadata
func ParseDatabaseInfo(header *[]byte) models.DatabaseInfo {
	databaseInfo := readDatabaseFileHeader(header)
	tableAmount := readTableCountFromFirstPage(header)
	databaseInfo.TableAmount = tableAmount
	return databaseInfo
}

// readTableCountFromFirstPage reads the number of tables from the first page header
// The table size is located at offset 103-105 (after the 100-byte database header)
func readTableCountFromFirstPage(header *[]byte) uint16 {
	var tableSize uint16
	if err := binary.Read(bytes.NewReader((*header)[TableSizeOffset:TableSizeOffset+2]), binary.BigEndian, &tableSize); err != nil {
		fmt.Println("Failed to read table size:", err)
		return 0
	}
	return tableSize
}

// readDatabaseFileHeader reads the database file header (first 100 bytes)
// Extracts page size and text encoding
func readDatabaseFileHeader(header *[]byte) models.DatabaseInfo {
	pageSize := readUint16FromBytes(*header, PageSizeOffset)
	encoding := readUint32FromBytes(*header, EncodingOffset)

	return models.DatabaseInfo{
		PageSize:          pageSize,
		Encoding:          encoding,
		TableAmount:       0,
		TableRecords:      []*models.TableRecord{},
		ColumnDefinitions: make(map[string][]string),
	}
}

// readUint16FromBytes reads a 16-bit unsigned integer from bytes at the given offset
func readUint16FromBytes(data []byte, offset int) uint16 {
	var value uint16
	if err := binary.Read(bytes.NewReader(data[offset:offset+2]), binary.BigEndian, &value); err != nil {
		fmt.Println("Failed to read uint16:", err)
		return 0
	}
	return value
}

func readInt16FromBytes(data []byte, offset int) uint16 {
	var value uint16
	if err := binary.Read(bytes.NewReader(data[offset:offset+2]), binary.BigEndian, &value); err != nil {
		fmt.Println("Failed to read uint16:", err)
		return 0
	}
	return value
}

func readInt24FromBytes(data []byte, offset int) uint32 {
	// Check bounds before reading
	if offset < 0 || offset+3 > len(data) {
		fmt.Println("Failed to read uint24: bounds check failed")
		return 0
	}
	// Read 3 bytes and construct 24-bit value manually
	// Big-endian: first byte is most significant
	var value uint32
	value = uint32(data[offset]) << 16
	value |= uint32(data[offset+1]) << 8
	value |= uint32(data[offset+2])
	return value
}

// readUint32FromBytes reads a 32-bit unsigned integer from bytes at the given offset
func readUint32FromBytes(data []byte, offset int) uint32 {
	var value uint32
	if err := binary.Read(bytes.NewReader(data[offset:offset+4]), binary.BigEndian, &value); err != nil {
		fmt.Println("Failed to read uint32:", err)
		return 0
	}
	return value
}
