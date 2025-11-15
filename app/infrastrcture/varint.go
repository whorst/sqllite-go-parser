package infrastrcture

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

// ReadVarInt reads a variable-length integer from the byte slice at the given offset
// Returns the parsed value and the number of bytes read
func ReadVarInt(offset *uint16, header []byte, shouldLog bool) (uint64, uint64) {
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
