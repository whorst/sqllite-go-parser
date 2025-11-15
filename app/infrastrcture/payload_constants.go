package infrastrcture

// Serial type code constants for SQLite record format
const (
	SerialTypeNULL        = 0  // NULL value
	SerialTypeZero        = 8  // 0 (zero)
	SerialTypeOne         = 9  // 1 (one)
	SerialTypeEmptyString = 12 // Empty string
	SerialTypeEmptyBlob   = 13 // Empty blob
	SerialTypeReserved    = 10 // Reserved for internal use
	
	// Serial type calculation constants
	SerialTypeBlobBase  = 12 // BLOB: (N-12)/2 bytes (for even N >= 12)
	SerialTypeTextBase  = 13 // Text: (N-13)/2 bytes (for odd N >= 13)
	SerialTypeInt1      = 1  // 1-byte signed integer
)

