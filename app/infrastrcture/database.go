package infrastrcture

import (
	"bytes"
	"encoding/binary"
	"io"
	"log"
	"os"

	"github.com/codecrafters-io/sqlite-starter-go/app/models"
)

// ReadDatabase reads the database file and returns database info
func ReadDatabase(filePath string) models.DatabaseInfo {
	// Read database header (first 100 bytes) to get page size
	headerBuffer := make([]byte, DatabaseHeaderSize)
	ReadFileFromStart(filePath, headerBuffer)

	var pageSize uint16
	if err := binary.Read(bytes.NewReader(headerBuffer[PageSizeOffset:PageSizeOffset+2]), binary.BigEndian, &pageSize); err != nil {
		log.Fatal("Failed to read page size:", err)
	}

	// Read full first page (needed for .dbinfo to read page header, and for other commands)
	firstPage := ReadPageAtOffset(filePath, 0, pageSize)

	return ParseDatabaseInfo(&firstPage)
}

// FindTableRecord finds a table record by name
func FindTableRecord(databaseInfo *models.DatabaseInfo, filePath string, tableName string) *models.TableRecord {
	firstPage := ReadPageAtOffset(filePath, 0, databaseInfo.PageSize)

	ParseSchemaRecords(databaseInfo, databaseInfo.TableAmount, &firstPage)
	ParseSchemaRecordData(databaseInfo, firstPage)
	databaseInfo.CreateColumnNameIndexMap()

	return databaseInfo.GetRecord(tableName)
}

// ReadTablePageRequest contains all the parameters needed to read a table page
type ReadTablePageRequest struct {
	FilePath      string
	DatabaseInfo  models.DatabaseInfo
	TableRecord   models.TableRecord
	WhereClause   *models.WhereClause
	ColumnsToFind map[int]*models.SchemaColumnInfo
	PageOffset    int64
}

// ReadTablePage reads a specific table's root page
func ReadTablePage(request *ReadTablePageRequest) *models.Page {
	pageDataByteArray := ReadPageAtOffset(request.FilePath, request.PageOffset, request.DatabaseInfo.PageSize)

	parseRequest := &PageParseContextRequest{
		PageDataByteArray:   pageDataByteArray,
		DatabaseInfo:        request.DatabaseInfo,
		TableRecord:         request.TableRecord,
		WhereClause:         request.WhereClause,
		SchemaColumnsToFind: request.ColumnsToFind,
		PageStartOffset:     int(request.PageOffset),
	}

	return ParseBTreePage(parseRequest)
}

// ReadPageAtOffset reads a page of data from a specific offset in the database file
func ReadPageAtOffset(filePath string, offset int64, pageSize uint16) []byte {
	buffer := make([]byte, pageSize)
	ReadFileAtOffset(filePath, buffer, offset)
	return buffer
}

// ReadFileAtOffset reads data from a specific offset in the database file
func ReadFileAtOffset(filePath string, buffer []byte, offset int64) {
	file, err := os.Open(filePath)
	if err != nil {
		log.Fatal("Failed to open database file:", err)
	}
	defer file.Close()

	// Seek to the specified offset
	if _, err := file.Seek(offset, 0); err != nil {
		log.Fatal("Failed to seek in database file:", err)
	}

	// Read the full buffer - use io.ReadFull to ensure we read exactly len(buffer) bytes
	if _, err := io.ReadFull(file, buffer); err != nil {
		log.Fatal("Failed to read from database file:", err)
	}
}

// ReadFileFromStart reads data from the start of the database file
func ReadFileFromStart(filePath string, buffer []byte) {
	ReadFileAtOffset(filePath, buffer, 0)
}
