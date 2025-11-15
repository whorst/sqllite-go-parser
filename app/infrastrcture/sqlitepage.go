package infrastrcture

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"github.com/codecrafters-io/sqlite-starter-go/app/models"
)

// GetRecordsOfSqlLitePage parses the SQLite page structure and populates records in databaseInfo
func GetRecordsOfSqlLitePage(databaseInfo *models.DatabaseInfo, numberOfCells uint16, header *[]byte) {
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
		databaseInfo.Records = append(databaseInfo.Records, &models.Record{
			RecordOffset:    offset,
			SerialTypeCodes: []uint64{},
		})
		startIndex += 2
	}
}
