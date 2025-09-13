package tests

import (
	"testing"

	"github.com/pierre/gocube/internal/cube"
	"github.com/stretchr/testify/assert"
)

func TestGranularity_NewGranularity(t *testing.T) {
	// Test creating a new Granularity with predefined granularity
	timezone := "America/Los_Angeles"

	timeDimension := map[string]interface{}{
		"dimension":   "users.created_at",
		"granularity": "day",
	}

	granularity := cube.NewGranularity(timezone, timeDimension)
	assert.NotNil(t, granularity)
	assert.Equal(t, "day", granularity.Granularity)
	assert.True(t, granularity.IsPredefined())
}

func TestGranularity_NewGranularityWithCustom(t *testing.T) {
	// Test creating a new Granularity with custom granularity
	timezone := "America/Los_Angeles"

	timeDimension := map[string]interface{}{
		"dimension":   "users.created_at",
		"granularity": "fiscal_year",
	}

	granularity := cube.NewGranularity(timezone, timeDimension)
	assert.NotNil(t, granularity)
	assert.Equal(t, "fiscal_year", granularity.Granularity)
}

func TestGranularity_MinGranularity(t *testing.T) {
	// Test minimum granularity
	timezone := "America/Los_Angeles"

	timeDimension := map[string]interface{}{
		"dimension":   "users.created_at",
		"granularity": "day",
	}

	granularity := cube.NewGranularity(timezone, timeDimension)
	minGranularity := granularity.MinGranularity()
	assert.Equal(t, "day", minGranularity)
}

func TestGranularity_IsPredefined(t *testing.T) {
	// Test if granularity is predefined
	timezone := "America/Los_Angeles"

	// Test predefined granularity
	timeDimension := map[string]interface{}{
		"dimension":   "users.created_at",
		"granularity": "day",
	}

	granularity := cube.NewGranularity(timezone, timeDimension)
	assert.True(t, granularity.IsPredefined())

	// Test custom granularity
	timeDimension = map[string]interface{}{
		"dimension":   "users.created_at",
		"granularity": "fiscal_year",
	}

	granularity = cube.NewGranularity(timezone, timeDimension)
	assert.False(t, granularity.IsPredefined())
}

func TestBaseTimeDimension_NewBaseTimeDimension(t *testing.T) {
	// Test creating a new BaseTimeDimension
	timezone := "America/Los_Angeles"
	memberToAlias := make(map[string]string)

	timeDimension := map[string]interface{}{
		"dimension":   "users.created_at",
		"granularity": "day",
		"dateRange":   []string{"2020-01-01", "2020-12-31"},
	}

	timeDim := cube.NewBaseTimeDimension(timezone, memberToAlias, timeDimension)
	assert.NotNil(t, timeDim)
	assert.Equal(t, "day", timeDim.Granularity())
	assert.Equal(t, []string{"2020-01-01", "2020-12-31"}, timeDim.DateRange)
}

func TestBaseTimeDimension_NewBaseTimeDimensionWithoutGranularity(t *testing.T) {
	// Test creating a new BaseTimeDimension without granularity
	timezone := "America/Los_Angeles"
	memberToAlias := make(map[string]string)

	timeDimension := map[string]interface{}{
		"dimension": "users.created_at",
		"dateRange": []string{"2020-01-01", "2020-12-31"},
	}

	timeDim := cube.NewBaseTimeDimension(timezone, memberToAlias, timeDimension)
	assert.NotNil(t, timeDim)
	assert.Equal(t, "", timeDim.Granularity())
	assert.Equal(t, []string{"2020-01-01", "2020-12-31"}, timeDim.DateRange)
}

func TestBaseTimeDimension_Granularity(t *testing.T) {
	// Test getting granularity
	timezone := "America/Los_Angeles"
	memberToAlias := make(map[string]string)

	// Test with granularity
	timeDimension := map[string]interface{}{
		"dimension":   "users.created_at",
		"granularity": "day",
		"dateRange":   []string{"2020-01-01", "2020-12-31"},
	}

	timeDim := cube.NewBaseTimeDimension(timezone, memberToAlias, timeDimension)
	assert.Equal(t, "day", timeDim.Granularity())

	// Test without granularity
	timeDimension = map[string]interface{}{
		"dimension": "users.created_at",
		"dateRange": []string{"2020-01-01", "2020-12-31"},
	}

	timeDim = cube.NewBaseTimeDimension(timezone, memberToAlias, timeDimension)
	assert.Equal(t, "", timeDim.Granularity())
}

func TestBaseTimeDimension_AliasName(t *testing.T) {
	// Test alias name
	timezone := "America/Los_Angeles"
	memberToAlias := make(map[string]string)

	timeDimension := map[string]interface{}{
		"dimension":   "users.created_at",
		"granularity": "day",
		"dateRange":   []string{"2020-01-01", "2020-12-31"},
	}

	timeDim := cube.NewBaseTimeDimension(timezone, memberToAlias, timeDimension)
	alias := timeDim.AliasName()
	assert.Equal(t, "\"users.created_at_day\"", alias)
}

func TestBaseTimeDimension_DateSeriesAliasName(t *testing.T) {
	// Test date series alias name
	timezone := "America/Los_Angeles"
	memberToAlias := make(map[string]string)

	timeDimension := map[string]interface{}{
		"dimension":   "users.created_at",
		"granularity": "day",
		"dateRange":   []string{"2020-01-01", "2020-12-31"},
	}

	timeDim := cube.NewBaseTimeDimension(timezone, memberToAlias, timeDimension)
	alias := timeDim.DateSeriesAliasName()
	assert.Equal(t, "\"users.created_at_series\"", alias)
}

func TestBaseTimeDimension_TimeSeries(t *testing.T) {
	// Test time series
	timezone := "America/Los_Angeles"
	memberToAlias := make(map[string]string)

	timeDimension := map[string]interface{}{
		"dimension":   "users.created_at",
		"granularity": "day",
		"dateRange":   []string{"2020-01-01", "2020-12-31"},
	}

	timeDim := cube.NewBaseTimeDimension(timezone, memberToAlias, timeDimension)
	series := timeDim.TimeSeries()
	assert.Equal(t, 1, len(series))
	assert.Equal(t, []string{"2020-01-01", "2020-12-31"}, series[0])
}

func TestBaseTimeDimension_ResolvedGranularity(t *testing.T) {
	// Test resolved granularity
	timezone := "America/Los_Angeles"
	memberToAlias := make(map[string]string)

	timeDimension := map[string]interface{}{
		"dimension":   "users.created_at",
		"granularity": "day",
		"dateRange":   []string{"2020-01-01", "2020-12-31"},
	}

	timeDim := cube.NewBaseTimeDimension(timezone, memberToAlias, timeDimension)
	resolved := timeDim.ResolvedGranularity()
	assert.Equal(t, "day", resolved)
}
