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
	case ".dbinfo":
		readDatabaseFile(databaseFilePath, header)
		databaseInfo := getDatabaseInfo(&header)
		fmt.Printf("database page size: %v\n", databaseInfo.pageSize)
		fmt.Printf("number of tables: %v\n", databaseInfo.tableAmount)

	case ".tables":
		readDatabaseFile(databaseFilePath, header)

		databaseInfo := getDatabaseInfo(&header)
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

func readDatabaseFile(databaseFilePath string, header []byte) {
	databaseFile, err := os.Open(databaseFilePath)
	if err != nil {
		log.Fatal(err)
	}
	_, err = databaseFile.Read(header)
	if err != nil {
		log.Fatal(err)
	}
}

func getDatabaseInfo(header *[]byte) DatabaseInfo {
	databaseInfo := readFileHeader(header)
	tableAmount := readPageHeader(header)
	databaseInfo.tableAmount = tableAmount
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
