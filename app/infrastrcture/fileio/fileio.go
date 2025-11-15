package fileio

import (
	"io"
	"log"
	"os"
)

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
