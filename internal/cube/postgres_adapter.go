package cube

import (
	"fmt"
)

// GRANULARITY_TO_INTERVAL maps Cube.js granularities to PostgreSQL intervals
var GRANULARITY_TO_INTERVAL = map[string]string{
	"day":     "day",
	"week":    "week",
	"hour":    "hour",
	"minute":  "minute",
	"second":  "second",
	"month":   "month",
	"quarter": "quarter",
	"year":    "year",
}

// PostgresAdapter implements the AdapterInterface for PostgreSQL
type PostgresAdapter struct{}

// NewPostgresAdapter creates a new PostgresAdapter
func NewPostgresAdapter() *PostgresAdapter {
	return &PostgresAdapter{}
}

// ConvertTz converts a timestamp field to the specified timezone
func (p *PostgresAdapter) ConvertTz(field string, timezone string) string {
	return fmt.Sprintf("(%s::timestamptz AT TIME ZONE '%s')", field, timezone)
}

// TimeGroupedColumn groups a time dimension by granularity
func (p *PostgresAdapter) TimeGroupedColumn(granularity string, dimension string) string {
	if interval, exists := GRANULARITY_TO_INTERVAL[granularity]; exists {
		return fmt.Sprintf("date_trunc('%s', %s)", interval, dimension)
	}
	return dimension
}

// DateBin floors a timestamp to intervals relative to an origin
func (p *PostgresAdapter) DateBin(interval string, source string, origin string) string {
	return fmt.Sprintf("('%s'::timestamp + INTERVAL '%s' *\n      FLOOR(\n        EXTRACT(EPOCH FROM (%s - '%s'::timestamp)) /\n        EXTRACT(EPOCH FROM INTERVAL '%s')\n      ))", origin, interval, source, origin, interval)
}

// HllInit initializes a HyperLogLog structure for approximate distinct count
func (p *PostgresAdapter) HllInit(sql string) string {
	return fmt.Sprintf("hll_add_agg(hll_hash_any(%s))", sql)
}

// HllMerge merges HyperLogLog structures
func (p *PostgresAdapter) HllMerge(sql string) string {
	return fmt.Sprintf("round(hll_cardinality(hll_union_agg(%s)))", sql)
}

// CountDistinctApprox returns an approximate distinct count
func (p *PostgresAdapter) CountDistinctApprox(sql string) string {
	return fmt.Sprintf("round(hll_cardinality(hll_add_agg(hll_hash_any(%s))))", sql)
}

// SupportGeneratedSeriesForCustomTd indicates if the adapter supports generated series for custom time dimensions
func (p *PostgresAdapter) SupportGeneratedSeriesForCustomTd() bool {
	return true
}

// ParamPlaceHolder returns the PostgreSQL parameter placeholder
func (p *PostgresAdapter) ParamPlaceHolder(paramIndex int) string {
	return fmt.Sprintf("$%d", paramIndex+1)
}