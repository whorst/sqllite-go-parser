package infrastrcture

import (
	"encoding/binary"
	"fmt"
	"unicode/utf16"
)

const (
	SQLITE_UTF8    = 1
	SQLITE_UTF16LE = 2
	SQLITE_UTF16BE = 3
)

// Decoder handles decoding of text data based on SQLite encoding
type Decoder struct {
	Encoding uint32
}

// NewDecoder creates a new decoder for the specified encoding
func NewDecoder(encoding uint32) Decoder {
	return Decoder{Encoding: encoding}
}

func (decoder Decoder) Decode(rawValues []byte) string {
	switch decoder.Encoding {
	case SQLITE_UTF8:
		// UTF-8: Direct conversion from bytes to string
		decoded := string(rawValues)
		return decoded

	case SQLITE_UTF16LE:
		// UTF-16 Little Endian: Convert bytes to uint16 array (little-endian), then decode UTF-16
		if len(rawValues)%2 != 0 {
			fmt.Println("Invalid UTF-16LE: odd number of bytes")
			return ""
		}
		runes := make([]uint16, len(rawValues)/2)
		for i := 0; i < len(runes); i++ {
			runes[i] = binary.LittleEndian.Uint16(rawValues[i*2:])
		}
		decoded := string(utf16.Decode(runes))
		return decoded

	case SQLITE_UTF16BE:
		// UTF-16 Big Endian: Convert bytes to uint16 array (big-endian), then decode UTF-16
		if len(rawValues)%2 != 0 {
			fmt.Println("Invalid UTF-16BE: odd number of bytes")
			return ""
		}
		runes := make([]uint16, len(rawValues)/2)
		for i := 0; i < len(runes); i++ {
			runes[i] = binary.BigEndian.Uint16(rawValues[i*2:])
		}
		decoded := string(utf16.Decode(runes))
		return decoded
	}
	return ""
}
