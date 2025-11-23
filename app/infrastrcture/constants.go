package infrastrcture

// SQLite file format constants
const (
	// Database header constants
	DatabaseHeaderSize = 100 // Size of the database file header in bytes
	PageSizeOffset     = 16  // Offset to page size in database header
	EncodingOffset     = 56  // Offset to encoding in database header

	// Page header constants (relative to start of page)
	PageHeaderSize           = 8  // Size of B-tree page header
	PageHeaderSizeInterior   = 12 // Size of B-tree page header
	PageHeaderTypeOffset     = 0  // B-tree page type
	PageHeaderFirstFreeBlock = 1  // First free block offset
	PageHeaderNumCellsOffset = 3  // Number of cells offset
	PageHeaderContentStart   = 5  // Content area start offset
	PageHeaderFreeBytes      = 7  // Number of free bytes offset
	PageHeaderRightPointer   = 8  // Right pointer offset (for interior pages)

	// Page 1 special handling
	Page1DatabaseHeaderSize = 100 // Page 1 starts with database header

	// Table size offset (in first page, after database header)
	TableSizeOffset = 103 // Offset to table size in first page
)
