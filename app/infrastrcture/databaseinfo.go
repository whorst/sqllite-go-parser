package infrastrcture

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"github.com/codecrafters-io/sqlite-starter-go/app/models"
)

func GetDatabaseInfo(header *[]byte) models.DatabaseInfo {
	databaseInfo := readFileHeader(header)
	tableAmount := readPageHeader(header)
	databaseInfo.TableAmount = tableAmount
	return databaseInfo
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

func readFileHeader(header *[]byte) models.DatabaseInfo {
	// First 100 Bytes
	var pageSize uint16
	if err := binary.Read(bytes.NewReader((*header)[16:18]), binary.BigEndian, &pageSize); err != nil {
		fmt.Println("Failed to read integer:", err)
		return models.DatabaseInfo{}
	}

	var encoding uint32
	if err := binary.Read(bytes.NewReader((*header)[56:60]), binary.BigEndian, &encoding); err != nil {
		fmt.Println("Failed to read integer:", err)
		return models.DatabaseInfo{}
	}
	return models.DatabaseInfo{pageSize, encoding, 0, []*models.Record{}}
}
