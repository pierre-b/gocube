package tests

import (
	"testing"
	"github.com/pierre/gocube/internal/cube"
	"github.com/stretchr/testify/assert"
)

func TestBaseQuery_NewBaseQuery(t *testing.T) {
	// Test creating a new BaseQuery with nil options
	baseQuery := cube.NewBaseQuery(nil, nil)
	assert.NotNil(t, baseQuery)
	assert.NotNil(t, baseQuery.Options)
	
	// Test creating a new BaseQuery with options
	options := &cube.QueryOptions{
		Measures: []string{"count"},
		Dimensions: []string{"type"},
		Timezone: "America/Los_Angeles",
	}
	
	baseQuery = cube.NewBaseQuery(nil, options)
	assert.NotNil(t, baseQuery)
	assert.Equal(t, options, baseQuery.Options)
}

func TestBaseQuery_BuildParamAnnotatedSql(t *testing.T) {
	// Test building parameter annotated SQL
	baseQuery := cube.NewBaseQuery(nil, nil)
	
	sql := baseQuery.BuildParamAnnotatedSql()
	assert.Equal(t, "SELECT\n      *\n    FROM\n      dual", sql)
}

func TestBaseQuery_BuildSqlAndParams(t *testing.T) {
	// Test building SQL and parameters
	options := &cube.QueryOptions{
		ExpressionParams: []interface{}{"value1", "value2"},
	}
	
	baseQuery := cube.NewBaseQuery(nil, options)
	
	// Test with exportAnnotatedSql = false
	sql, params := baseQuery.BuildSqlAndParams(false)
	assert.Equal(t, "SELECT\n      *\n    FROM\n      dual", sql)
	assert.Equal(t, 0, len(params)) // No parameters in the simple implementation
	
	// Test with exportAnnotatedSql = true
	sql, params = baseQuery.BuildSqlAndParams(true)
	assert.Equal(t, "SELECT\n      *\n    FROM\n      dual", sql)
	assert.Equal(t, 0, len(params)) // No parameters in the simple implementation
}

func TestBaseQuery_ShouldReuseParams(t *testing.T) {
	// Test the default ShouldReuseParams implementation
	baseQuery := cube.NewBaseQuery(nil, nil)
	
	result := baseQuery.ShouldReuseParams()
	assert.False(t, result)
}