package tests

import (
	"testing"
	"github.com/pierre/gocube/internal/cube"
	"github.com/stretchr/testify/assert"
)

func TestBaseFilter_NewBaseFilter(t *testing.T) {
	// Test creating a new BaseFilter
	query := cube.NewBaseQuery(nil, nil)
	
	filterMap := map[string]interface{}{
		"dimension": "type",
		"operator":  "equals",
		"values":    []interface{}{"value1", "value2"},
	}
	
	filter := cube.NewBaseFilter(query, filterMap)
	assert.NotNil(t, filter)
	assert.Equal(t, "type", filter.Dimension)
	assert.Equal(t, "equals", filter.Operator)
	assert.Equal(t, 2, len(filter.Values))
}

func TestBaseFilter_FilterToWhere(t *testing.T) {
	// Test filter to WHERE clause conversion
	query := cube.NewBaseQuery(nil, nil)
	
	// Test equals filter
	filterMap := map[string]interface{}{
		"dimension": "type",
		"operator":  "equals",
		"values":    []interface{}{"value1"},
	}
	
	filter := cube.NewBaseFilter(query, filterMap)
	whereClause := filter.FilterToWhere()
	assert.Contains(t, whereClause, "type =")
	
	// Test in filter
	filterMap = map[string]interface{}{
		"dimension": "type",
		"operator":  "in",
		"values":    []interface{}{"value1", "value2"},
	}
	
	filter = cube.NewBaseFilter(query, filterMap)
	whereClause = filter.FilterToWhere()
	assert.Contains(t, whereClause, "type IN")
	
	// Test set filter
	filterMap = map[string]interface{}{
		"dimension": "type",
		"operator":  "set",
		"values":    []interface{}{},
	}
	
	filter = cube.NewBaseFilter(query, filterMap)
	whereClause = filter.FilterToWhere()
	assert.Equal(t, "type IS NOT NULL", whereClause)
	
	// Test not set filter
	filterMap = map[string]interface{}{
		"dimension": "type",
		"operator":  "notSet",
		"values":    []interface{}{},
	}
	
	filter = cube.NewBaseFilter(query, filterMap)
	whereClause = filter.FilterToWhere()
	assert.Equal(t, "type IS NULL", whereClause)
}

func TestBaseFilter_EqualsWhere(t *testing.T) {
	// Test equals filter
	query := cube.NewBaseQuery(nil, nil)
	
	filterMap := map[string]interface{}{
		"dimension": "type",
		"operator":  "equals",
		"values":    []interface{}{"value1"},
	}
	
	filter := cube.NewBaseFilter(query, filterMap)
	whereClause := filter.FilterToWhere()
	assert.Contains(t, whereClause, "type =")
}

func TestBaseFilter_InWhere(t *testing.T) {
	// Test in filter
	query := cube.NewBaseQuery(nil, nil)
	
	filterMap := map[string]interface{}{
		"dimension": "type",
		"operator":  "in",
		"values":    []interface{}{"value1", "value2"},
	}
	
	filter := cube.NewBaseFilter(query, filterMap)
	whereClause := filter.FilterToWhere()
	assert.Contains(t, whereClause, "type IN")
	// The values are replaced with parameter placeholders, so we check for placeholders instead
	assert.Contains(t, whereClause, "$0$")
	assert.Contains(t, whereClause, "$1$")
}

func TestBaseGroupFilter_NewBaseGroupFilter(t *testing.T) {
	// Test creating a new BaseGroupFilter
	filterMap := map[string]interface{}{
		"operator": "and",
		"values":   []interface{}{},
	}
	
	filter := cube.NewBaseGroupFilter(filterMap)
	assert.NotNil(t, filter)
	assert.Equal(t, "and", filter.Operator)
}

func TestBaseGroupFilter_FilterToWhere(t *testing.T) {
	// Test group filter to WHERE clause conversion
	query := cube.NewBaseQuery(nil, nil)
	
	// Create individual filters
	filterMap1 := map[string]interface{}{
		"dimension": "type",
		"operator":  "equals",
		"values":    []interface{}{"value1"},
	}
	
	filter1 := cube.NewBaseFilter(query, filterMap1)
	
	filterMap2 := map[string]interface{}{
		"dimension": "status",
		"operator":  "equals",
		"values":    []interface{}{"active"},
	}
	
	filter2 := cube.NewBaseFilter(query, filterMap2)
	
	// Create group filter
	groupFilterMap := map[string]interface{}{
		"operator": "and",
		"values":   []interface{}{filter1, filter2},
	}
	
	groupFilter := cube.NewBaseGroupFilter(groupFilterMap)
	whereClause := groupFilter.FilterToWhere()
	assert.Contains(t, whereClause, "AND")
}