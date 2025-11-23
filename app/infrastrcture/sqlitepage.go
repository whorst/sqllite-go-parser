package infrastrcture

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"github.com/codecrafters-io/sqlite-starter-go/app/models"
)

// ParseSchemaRecords parses the SQLite schema page structure and populates schema records in databaseInfo
func ParseSchemaRecords(databaseInfo *models.DatabaseInfo, numberOfCells uint16, header *[]byte) {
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
		// Initialize maps to prevent Delve debugger crashes when inspecting nil maps
		databaseInfo.TableRecords = append(databaseInfo.TableRecords, &models.TableRecord{
			RecordOffset:         offset,
			SerialTypeCodes:      []uint64{},
			SchemaColumnsByIndex: make(map[int]*models.SchemaColumnInfo),
			SchemaColumnsByName:  make(map[string]*models.SchemaColumnInfo),
		})
		startIndex += 2
	}
}
