package infrastrcture

import (
	"fmt"
	"github.com/codecrafters-io/sqlite-starter-go/app/models"
)

func GetPayload(offset *uint16, record models.Record, header []byte, decoder Decoder, columnPosition int) {
	// Read the header size varint - this tells us total bytes in header including this varint
	headerSize, _ := getVarInt(offset, header, false)

	serialTypes := []uint64{}

	// Read serial types until we've consumed all bytes in the header (minus the size varint itself)
	var totalBytesRead uint64 = 0
	for totalBytesRead < headerSize-1 {
		serialType, readBytes := getVarInt(offset, header, false)
		serialTypes = append(serialTypes, serialType)
		totalBytesRead += readBytes
	}

	GetRecord(offset, serialTypes, header, decoder, columnPosition)
}

func GetRecord(offset *uint16, serialTypes []uint64, header []byte, decoder Decoder, columnPosition int) {

	columnValues := readPayloadSerialType(offset, header, serialTypes, decoder)

	// If columnPosition is -1, print all columns (for debugging)
	// Otherwise, only print the column at the specified position
	if columnPosition == -1 {
		for i := range columnValues {
			fmt.Printf("%s\n", columnValues[i])
		}
	} else if columnPosition >= 0 && columnPosition < len(columnValues) {
		fmt.Printf("%s\n", columnValues[columnPosition])
	}

}

func readPayloadSerialType(currOffset *uint16, header []byte, serialTypes []uint64, decoder Decoder) []string {
	ret := []string{}

	for _, currSerialTypeCode := range serialTypes {
		switch currSerialTypeCode {
		case 0, 8, 9, 12, 13:
			// Zero-byte values: NULL (0), 0 (8), 1 (9), empty string (12), empty blob (13)
			// We still append to maintain correct index mapping with column positions
			ret = append(ret, "")
		case 10:
			// Reserved for internal use - read as varint
			getVarInt(currOffset, header, false)
			ret = append(ret, "")

		default:
			if currSerialTypeCode%2 == 0 {
				// BLOB: (N-12)/2 bytes
				var lengthOfDataInBytes = (uint16(currSerialTypeCode) - 12) / 2
				if *currOffset+lengthOfDataInBytes > uint16(len(header)) {
					fmt.Printf("ERROR: Bounds check failed - offset: %d, length: %d, header len: %d, serialType: %d\n",
						*currOffset, lengthOfDataInBytes, len(header), currSerialTypeCode)
					return ret
				}
				currentTextBytes := header[*currOffset : *currOffset+lengthOfDataInBytes]
				ret = append(ret, string(currentTextBytes))
				*currOffset += lengthOfDataInBytes
			} else {
				// Text: (N-13)/2 bytes
				var lengthOfDataInBytes = (uint16(currSerialTypeCode) - 13) / 2
				if *currOffset+lengthOfDataInBytes > uint16(len(header)) {
					fmt.Printf("ERROR: Bounds check failed - offset: %d, length: %d, header len: %d, serialType: %d\n",
						*currOffset, lengthOfDataInBytes, len(header), currSerialTypeCode)
					return ret
				}
				currentTextBytes := header[*currOffset : *currOffset+lengthOfDataInBytes]
				retString := decoder.Decode(currentTextBytes)
				ret = append(ret, retString)
				*currOffset += lengthOfDataInBytes
			}
		}

	}
	return ret
}
