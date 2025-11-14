package models

import "fmt"

func (databaseInfo DatabaseInfo) GetRecord(tableToFind string) *Record {
	for _, curr_record := range databaseInfo.Records {
		fmt.Println(">>>>>>>> record ", curr_record.GetTableName())
		if curr_record.GetTableName() == tableToFind {
			return curr_record
		}
	}
	return nil
}

type DatabaseInfo struct {
	PageSize    uint16
	Encoding    uint32
	TableAmount uint16
	Records     []*Record
}
