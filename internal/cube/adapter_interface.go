package cube

// AdapterInterface defines the interface for database adapters
type AdapterInterface interface {
	// ConvertTz converts a timestamp field to the specified timezone
	ConvertTz(field string, timezone string) string

	// TimeGroupedColumn groups a time dimension by granularity
	TimeGroupedColumn(granularity string, dimension string) string

	// DateBin floors a timestamp to intervals relative to an origin
	DateBin(interval string, source string, origin string) string

	// HllInit initializes a HyperLogLog structure for approximate distinct count
	HllInit(sql string) string

	// HllMerge merges HyperLogLog structures
	HllMerge(sql string) string

	// CountDistinctApprox returns an approximate distinct count
	CountDistinctApprox(sql string) string

	// SupportGeneratedSeriesForCustomTd indicates if the adapter supports generated series for custom time dimensions
	SupportGeneratedSeriesForCustomTd() bool

	// ParamPlaceHolder returns the parameter placeholder for the adapter
	ParamPlaceHolder(paramIndex int) string
}