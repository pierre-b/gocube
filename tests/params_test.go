package tests

import (
	"testing"
	"github.com/pierre/gocube/internal/cube"
	"github.com/stretchr/testify/assert"
)

func TestParamAllocator_AllocateParam(t *testing.T) {
	// Test basic parameter allocation
	allocator := cube.NewParamAllocator(nil)
	
	// Allocate a parameter
	placeholder := allocator.AllocateParam("test_value")
	
	// Should return the correct placeholder
	assert.Equal(t, "$0$", placeholder)
	
	// Should store the parameter
	params := allocator.GetParams()
	assert.Equal(t, 1, len(params))
	assert.Equal(t, "test_value", params[0])
}

func TestParamAllocator_AllocateParamsForQuestionString(t *testing.T) {
	allocator := cube.NewParamAllocator(nil)
	
	// Test replacing question marks with parameters
	sql := "SELECT * FROM table WHERE column1 = ? AND column2 = ?"
	paramArray := []interface{}{"value1", "value2"}
	
	result := allocator.AllocateParamsForQuestionString(sql, paramArray)
	
	// Should replace ? with parameter placeholders
	assert.Equal(t, "SELECT * FROM table WHERE column1 = $0$ AND column2 = $1$", result)
	
	// Should store the parameters
	params := allocator.GetParams()
	assert.Equal(t, 2, len(params))
	assert.Equal(t, "value1", params[0])
	assert.Equal(t, "value2", params[1])
}

func TestParamAllocator_HasParametersInSql(t *testing.T) {
	allocator := cube.NewParamAllocator(nil)
	
	// Test with parameters
	sqlWithParams := "SELECT * FROM table WHERE column = $0$"
	assert.True(t, allocator.HasParametersInSql(sqlWithParams))
	
	// Test without parameters
	sqlWithoutParams := "SELECT * FROM table WHERE column = 'value'"
	assert.False(t, allocator.HasParametersInSql(sqlWithoutParams))
}

func TestParamAllocator_BuildSqlAndParams(t *testing.T) {
	// Test building SQL and parameters array
	expressionParams := []interface{}{"value1", "value2", "value3"}
	allocator := cube.NewParamAllocator(expressionParams)
	
	// Annotated SQL with parameter references
	annotatedSql := "SELECT * FROM table WHERE column1 = $0$ AND column2 = $1$ AND column3 = $2$"
	
	// Build SQL and parameters
	sql, params := allocator.BuildSqlAndParams(annotatedSql, false, false)
	
	// Should return SQL with ? placeholders
	assert.Equal(t, "SELECT * FROM table WHERE column1 = ? AND column2 = ? AND column3 = ?", sql)
	
	// Should return parameters in correct order
	assert.Equal(t, 3, len(params))
	assert.Equal(t, "value1", params[0])
	assert.Equal(t, "value2", params[1])
	assert.Equal(t, "value3", params[2])
}

func TestPostgresParamAllocator_ParamPlaceHolder(t *testing.T) {
	// Test PostgreSQL-specific parameter placeholder
	allocator := cube.NewPostgresParamAllocator(nil)
	
	// Allocate a parameter
	placeholder := allocator.AllocateParam("test_value")
	
	// Should return PostgreSQL-specific placeholder ($1, $2, etc.)
	assert.Equal(t, "$1", placeholder)
	
	// Should store the parameter
	params := allocator.GetParams()
	assert.Equal(t, 1, len(params))
	assert.Equal(t, "test_value", params[0])
}

func TestParamAllocator_BuildSqlAndParamsWithReuse(t *testing.T) {
	// Test building SQL with parameter reuse
	expressionParams := []interface{}{"value1", "value2"}
	allocator := cube.NewParamAllocator(expressionParams)
	
	// Annotated SQL with repeated parameter references
	annotatedSql := "SELECT * FROM table WHERE column1 = $0$ AND column2 = $1$ AND column3 = $0$"
	
	// Build SQL and parameters with reuse enabled
	sql, params := allocator.BuildSqlAndParams(annotatedSql, false, true)
	
	// Should return SQL with ? placeholders
	assert.Equal(t, "SELECT * FROM table WHERE column1 = ? AND column2 = ? AND column3 = ?", sql)
	
	// Should return parameters in correct order with deduplication
	// Note: With reuse, we should only have 2 parameters even though $0$ is used twice
	assert.Equal(t, 2, len(params))
	assert.Equal(t, "value1", params[0])
	assert.Equal(t, "value2", params[1])
}

func TestParamAllocator_BuildSqlAndParamsExportAnnotated(t *testing.T) {
	// Test building SQL with export annotated option
	expressionParams := []interface{}{"value1", "value2"}
	allocator := cube.NewParamAllocator(expressionParams)
	
	// Annotated SQL with parameter references
	annotatedSql := "SELECT * FROM table WHERE column1 = $1$ AND column2 = $0$"
	
	// Build SQL and parameters with export annotated enabled
	sql, params := allocator.BuildSqlAndParams(annotatedSql, true, false)
	
	// Should return SQL with renumbered parameter placeholders
	assert.Equal(t, "SELECT * FROM table WHERE column1 = $0$ AND column2 = $1$", sql)
	
	// Should return parameters in the order they appear in the renumbered SQL
	assert.Equal(t, 2, len(params))
	assert.Equal(t, "value2", params[0]) // $0$ in result corresponds to $1$ in input
	assert.Equal(t, "value1", params[1]) // $1$ in result corresponds to $0$ in input
}