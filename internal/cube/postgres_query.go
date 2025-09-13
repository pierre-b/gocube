package cube

import (
)

// PostgresQuery represents a PostgreSQL-specific query
type PostgresQuery struct {
	*BaseQuery
}

// NewPostgresQuery creates a new PostgresQuery instance
func NewPostgresQuery(options *QueryOptions) *PostgresQuery {
	// Create a PostgreSQL adapter
	adapter := NewPostgresAdapter()
	
	// Handle nil options
	if options == nil {
		options = &QueryOptions{}
	}
	
	// Create a PostgreSQL-specific param allocator if needed
	var paramAllocator *PostgresParamAllocator
	if options.ExpressionParams != nil {
		paramAllocator = NewPostgresParamAllocator(options.ExpressionParams)
	} else {
		paramAllocator = NewPostgresParamAllocator(nil)
	}
	
	// Create the base query
	baseQuery := &BaseQuery{
		adapter:        adapter,
		ParamAllocator: paramAllocator.ParamAllocator, // Use the embedded ParamAllocator
		Options:        options,
	}
	
	return &PostgresQuery{
		BaseQuery: baseQuery,
	}
}

// ShouldReuseParams indicates whether parameters should be reused (PostgreSQL-specific)
func (pq *PostgresQuery) ShouldReuseParams() bool {
	return true
}

// ConvertTz converts a timestamp field to the specified timezone
func (pq *PostgresQuery) ConvertTz(field string) string {
	if pq.BaseQuery.Options != nil && pq.BaseQuery.Options.Timezone != "" {
		return pq.adapter.ConvertTz(field, pq.BaseQuery.Options.Timezone)
	}
	return field
}

// TimeGroupedColumn groups a time dimension by granularity
func (pq *PostgresQuery) TimeGroupedColumn(granularity string, dimension string) string {
	return pq.adapter.TimeGroupedColumn(granularity, dimension)
}

// DateBin floors a timestamp to intervals relative to an origin
func (pq *PostgresQuery) DateBin(interval string, source string, origin string) string {
	return pq.adapter.DateBin(interval, source, origin)
}

// HllInit initializes a HyperLogLog structure for approximate distinct count
func (pq *PostgresQuery) HllInit(sql string) string {
	return pq.adapter.HllInit(sql)
}

// HllMerge merges HyperLogLog structures
func (pq *PostgresQuery) HllMerge(sql string) string {
	return pq.adapter.HllMerge(sql)
}

// CountDistinctApprox returns an approximate distinct count
func (pq *PostgresQuery) CountDistinctApprox(sql string) string {
	return pq.adapter.CountDistinctApprox(sql)
}

// SupportGeneratedSeriesForCustomTd indicates if the adapter supports generated series for custom time dimensions
func (pq *PostgresQuery) SupportGeneratedSeriesForCustomTd() bool {
	return pq.adapter.SupportGeneratedSeriesForCustomTd()
}