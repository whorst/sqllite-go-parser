package models

func (databaseInfo DatabaseInfo) GetRecord(tableToFind string) *Record {
	for _, curr_record := range databaseInfo.Records {
		if curr_record.GetTableName() == tableToFind {
			return curr_record
		}
	}
	return nil
}

type DatabaseInfo struct {
	PageSize          uint16
	Encoding          uint32
	TableAmount       uint16
	Records           []*Record
	ColumnDefinitions map[string][]string // Maps table name to parsed column definitions
}
