package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"github.com/codecrafters-io/sqlite-starter-go/app/infrastrcture"
	"github.com/codecrafters-io/sqlite-starter-go/app/models"
	"io"
	"log"
	"os"
	"strings"
	// Available if you need it!
	// "github.com/xwb1989/sqlparser"
)

// Usage: your_program.sh sample.db .dbinfo
func main() {
	defer recover()
	
	if len(os.Args) < 3 {
		log.Fatal("Usage: program <database_file> <command>")
	}
	
	databaseFilePath := os.Args[1]
	command := parseCommand(os.Args[2])

	// Read database header to get page size, then read first page
	databaseInfo := readDatabase(databaseFilePath)

	switch command {
	case ".dbinfo":
		handleDatabaseInfo(databaseInfo)

	case ".tables":
		handleListTables(databaseInfo, databaseFilePath)

	case "query_count":
		handleCountQuery(databaseInfo, databaseFilePath, os.Args[2])

	case "query_column":
		handleColumnQuery(databaseInfo, databaseFilePath, os.Args[2])

	default:
		fmt.Println("Unknown command", command)
		os.Exit(1)
	}
}

// parseCommand determines the command type from the user input
func parseCommand(input string) string {
	words := strings.Fields(input)
	if len(words) >= 4 {
		if strings.ToLower(words[1]) == "count(*)" {
			return "query_count"
		}
		return "query_column"
	}
	return input
}

// readDatabase reads the database file and returns database info
func readDatabase(filePath string) models.DatabaseInfo {
	// Read database header (first 100 bytes) to get page size
	headerBuffer := make([]byte, infrastrcture.DatabaseHeaderSize)
	readDatabaseFile(filePath, headerBuffer)
	
	var pageSize uint16
	if err := binary.Read(bytes.NewReader(headerBuffer[infrastrcture.PageSizeOffset:infrastrcture.PageSizeOffset+2]), binary.BigEndian, &pageSize); err != nil {
		log.Fatal("Failed to read page size:", err)
	}
	
	// Read full first page (needed for .dbinfo to read page header, and for other commands)
	firstPage := make([]byte, pageSize)
	readDatabaseFile(filePath, firstPage)
	
	return infrastrcture.GetDatabaseInfo(&firstPage)
}

// handleDatabaseInfo prints database metadata
func handleDatabaseInfo(databaseInfo models.DatabaseInfo) {
	fmt.Printf("database page size: %v\n", databaseInfo.PageSize)
	fmt.Printf("number of tables: %v\n", databaseInfo.TableAmount)
}

// handleListTables lists all tables in the database
func handleListTables(databaseInfo models.DatabaseInfo, filePath string) {
	firstPage := make([]byte, databaseInfo.PageSize)
	readDatabaseFile(filePath, firstPage)
	
	infrastrcture.ReadSqlLitePage(&databaseInfo, databaseInfo.TableAmount, &firstPage)
	infrastrcture.ReadCells(&databaseInfo, firstPage)
	
	for _, record := range databaseInfo.Records {
		tableName := record.ColumnInfo[2]
		if tableName != "sqlite_sequence" {
			fmt.Printf("%s ", tableName)
		}
	}
	fmt.Println()
}

// handleCountQuery handles SELECT COUNT(*) queries
func handleCountQuery(databaseInfo models.DatabaseInfo, filePath string, query string) {
	words := strings.Fields(query)
	if len(words) < 4 {
		return
	}
	tableName := words[3]
	
	record := findTableRecord(databaseInfo, filePath, tableName)
	if record == nil {
		return
	}
	
	page := readTablePage(filePath, databaseInfo, *record)
	fmt.Println(len(page.Cells))
}

// handleColumnQuery handles SELECT column FROM table queries
func handleColumnQuery(databaseInfo models.DatabaseInfo, filePath string, query string) {
	words := strings.Fields(query)
	if len(words) < 4 {
		return
	}
	
	tableName := words[3]
	columnName := words[1]
	
	record := findTableRecord(databaseInfo, filePath, tableName)
	if record == nil {
		return
	}
	
	column := record.GetColumn(columnName)
	if column == nil {
		return
	}
	
	page := readTablePage(filePath, databaseInfo, *record)
	page.PrintValuesOfColumn(*column)
}

// findTableRecord finds a table record by name
func findTableRecord(databaseInfo models.DatabaseInfo, filePath string, tableName string) *models.Record {
	firstPage := make([]byte, databaseInfo.PageSize)
	readDatabaseFile(filePath, firstPage)
	
	infrastrcture.ReadSqlLitePage(&databaseInfo, databaseInfo.TableAmount, &firstPage)
	infrastrcture.ReadCells(&databaseInfo, firstPage)
	
	return databaseInfo.GetRecord(tableName)
}

// readTablePage reads a specific table's root page
func readTablePage(filePath string, databaseInfo models.DatabaseInfo, record models.Record) *models.Page {
	rootPage := record.GetRootPage()
	pageOffset := int64(databaseInfo.PageSize) * (int64(rootPage) - 1)
	
	pageData := make([]byte, databaseInfo.PageSize)
	readDatabaseFileAtOffset(filePath, pageData, pageOffset)
	
	return infrastrcture.GetBTreePage(pageData, databaseInfo, record)
}

// readDatabaseFile reads data from the start of the database file
func readDatabaseFile(filePath string, buffer []byte) {
	readDatabaseFileAtOffset(filePath, buffer, 0)
}

// readDatabaseFileAtOffset reads data from a specific offset in the database file
func readDatabaseFileAtOffset(filePath string, buffer []byte, offset int64) {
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
