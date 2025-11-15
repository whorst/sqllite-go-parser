package infrastrcture

import (
	"bytes"
	"encoding/binary"
	"github.com/codecrafters-io/sqlite-starter-go/app/infrastrcture/fileio"
	"github.com/codecrafters-io/sqlite-starter-go/app/models"
	"log"
)

// ReadDatabase reads the database file and returns database info
func ReadDatabase(filePath string) models.DatabaseInfo {
	// Read database header (first 100 bytes) to get page size
	headerBuffer := make([]byte, DatabaseHeaderSize)
	fileio.ReadFileFromStart(filePath, headerBuffer)

	var pageSize uint16
	if err := binary.Read(bytes.NewReader(headerBuffer[PageSizeOffset:PageSizeOffset+2]), binary.BigEndian, &pageSize); err != nil {
		log.Fatal("Failed to read page size:", err)
	}

	// Read full first page (needed for .dbinfo to read page header, and for other commands)
	firstPage := fileio.ReadPageAtOffset(filePath, 0, pageSize)

	return GetDatabaseInfo(&firstPage)
}

// FindTableRecord finds a table record by name
func FindTableRecord(databaseInfo models.DatabaseInfo, filePath string, tableName string) *models.Record {
	firstPage := fileio.ReadPageAtOffset(filePath, 0, databaseInfo.PageSize)

	GetRecordsOfSqlLitePage(&databaseInfo, databaseInfo.TableAmount, &firstPage)
	GetCellsOfRecords(&databaseInfo, firstPage)

	return databaseInfo.GetRecord(tableName)
}

// ReadTablePage reads a specific table's root page
func ReadTablePage(filePath string, databaseInfo models.DatabaseInfo, record models.Record) *models.Page {
	rootPage := record.GetRootPage()
	pageOffset := int64(databaseInfo.PageSize) * (int64(rootPage) - 1)

	pageData := fileio.ReadPageAtOffset(filePath, pageOffset, databaseInfo.PageSize)

	return GetBTreePage(pageData, databaseInfo, record)
}
