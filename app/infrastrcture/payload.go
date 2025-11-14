package infrastrcture

import (
	"fmt"
	"github.com/codecrafters-io/sqlite-starter-go/app/models"
)

func GetPayload(offset *uint16, record models.Record, header []byte, decoder Decoder) {
	// A record contains a header and a body, in that order. The header begins with a single varint which determines
	// the total number of bytes in the header. The varint value is the size of the header in bytes including the size
	// varint itself.
	getVarInt(offset, header, false)

	serialTypes := []uint64{}

	// Following the size varint are one or more additional varints, one per column. These additional
	// varints are called "serial type" numbers and determine the datatype of each column
	for range len(record.GetColumns()) {
		serialType, _ := getVarInt(offset, header, false)
		serialTypes = append(serialTypes, serialType)
	}
	//fmt.Println(serialTypes)
	//The values for each column in the record immediately follow the header. For serial types 0, 8, 9, 12, and 13, the
	//value is zero bytes in length. If all columns are of these types then the body section of the record is empty.
	GetRecord(offset, serialTypes, header, decoder)
}

func GetRecord(offset *uint16, serialTypes []uint64, header []byte, decoder Decoder) {

	columnValues := readPayloadSerialType(offset, header, serialTypes, decoder)

	for i := range columnValues {
		fmt.Printf("%+v, %s, \n", serialTypes[i], columnValues[i])
		fmt.Println(">>>>>>>>>>>>>>>>>")
	}

}

func readPayloadSerialType(currOffset *uint16, header []byte, serialTypes []uint64, decoder Decoder) []string {
	ret := []string{}

	for _, currSerialTypeCode := range serialTypes {
		switch currSerialTypeCode {
		case 9:
			*currOffset += 0
			ret = append(ret, "")

		case 10:
			// This adds to currOffset itself
			getVarInt(currOffset, header, false)
			ret = append(ret, "")

		default:
			if currSerialTypeCode%2 == 0 {
				var lengthOfDataInBytes = (uint16(currSerialTypeCode) - 12) / 2
				currentTextBytes := header[*currOffset : *currOffset+lengthOfDataInBytes]
				ret = append(ret, string(currentTextBytes))
				*currOffset += lengthOfDataInBytes
			} else {
				var lengthOfDataInBytes = (uint16(currSerialTypeCode) - 13) / 2
				currentTextBytes := header[*currOffset : *currOffset+lengthOfDataInBytes]
				retString := decoder.Decode(currentTextBytes)
				ret = append(ret, retString)
				*currOffset += lengthOfDataInBytes
			}
		}

	}
	return ret
}
