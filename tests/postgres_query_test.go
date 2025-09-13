package tests

import (
	"testing"
	"github.com/pierre/gocube/internal/cube"
	"github.com/stretchr/testify/assert"
)

func TestPostgresQuery_NewPostgresQuery(t *testing.T) {
	// Test creating a new PostgresQuery with nil options
	postgresQuery := cube.NewPostgresQuery(nil)
	assert.NotNil(t, postgresQuery)
	assert.NotNil(t, postgresQuery.BaseQuery)
	assert.NotNil(t, postgresQuery.BaseQuery.Options)
	
	// Test creating a new PostgresQuery with options
	options := &cube.QueryOptions{
		Measures: []string{"count"},
		Dimensions: []string{"type"},
		Timezone: "America/Los_Angeles",
	}
	
	postgresQuery = cube.NewPostgresQuery(options)
	assert.NotNil(t, postgresQuery)
	assert.Equal(t, options, postgresQuery.BaseQuery.Options)
}

func TestPostgresQuery_ShouldReuseParams(t *testing.T) {
	// Test the PostgreSQL-specific ShouldReuseParams implementation
	postgresQuery := cube.NewPostgresQuery(nil)
	
	result := postgresQuery.ShouldReuseParams()
	assert.True(t, result)
}

func TestPostgresQuery_ConvertTz(t *testing.T) {
	// Test converting timezone
	options := &cube.QueryOptions{
		Timezone: "America/Los_Angeles",
	}
	
	postgresQuery := cube.NewPostgresQuery(options)
	
	result := postgresQuery.ConvertTz("created_at")
	expected := "(created_at::timestamptz AT TIME ZONE 'America/Los_Angeles')"
	assert.Equal(t, expected, result)
}

func TestPostgresQuery_TimeGroupedColumn(t *testing.T) {
	// Test time grouping
	postgresQuery := cube.NewPostgresQuery(nil)
	
	result := postgresQuery.TimeGroupedColumn("day", "created_at")
	expected := "date_trunc('day', created_at)"
	assert.Equal(t, expected, result)
}

func TestPostgresQuery_BuildSqlAndParams(t *testing.T) {
	// Test building SQL and parameters with PostgreSQL query
	options := &cube.QueryOptions{
		Measures: []string{"count"},
		Dimensions: []string{"type"},
		Timezone: "America/Los_Angeles",
	}
	
	postgresQuery := cube.NewPostgresQuery(options)
	
	// Test with exportAnnotatedSql = false
	sql, params := postgresQuery.BuildSqlAndParams(false)
	assert.Equal(t, "SELECT\n      *\n    FROM\n      dual", sql)
	assert.Equal(t, 0, len(params))
	
	// Test with exportAnnotatedSql = true
	sql, params = postgresQuery.BuildSqlAndParams(true)
	assert.Equal(t, "SELECT\n      *\n    FROM\n      dual", sql)
	assert.Equal(t, 0, len(params))
}