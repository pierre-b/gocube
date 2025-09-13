package tests

import (
	"testing"

	"github.com/pierre/gocube/internal/cube"
	"github.com/stretchr/testify/assert"
)

func TestPostgresAdapter_ConvertTz(t *testing.T) {
	adapter := cube.NewPostgresAdapter()

	result := adapter.ConvertTz("created_at", "America/Los_Angeles")
	expected := "(created_at::timestamptz AT TIME ZONE 'America/Los_Angeles')"

	assert.Equal(t, expected, result)
}

func TestPostgresAdapter_TimeGroupedColumn(t *testing.T) {
	adapter := cube.NewPostgresAdapter()

	// Test with valid granularity
	result := adapter.TimeGroupedColumn("day", "created_at")
	expected := "date_trunc('day', created_at)"
	assert.Equal(t, expected, result)

	// Test with invalid granularity (should return the dimension as-is)
	result = adapter.TimeGroupedColumn("invalid", "created_at")
	expected = "created_at"
	assert.Equal(t, expected, result)
}

func TestPostgresAdapter_DateBin(t *testing.T) {
	adapter := cube.NewPostgresAdapter()

	result := adapter.DateBin("1 hour", "created_at", "2020-01-01 00:00:00")
	expected := `('2020-01-01 00:00:00'::timestamp + INTERVAL '1 hour' *
      FLOOR(
        EXTRACT(EPOCH FROM (created_at - '2020-01-01 00:00:00'::timestamp)) /
        EXTRACT(EPOCH FROM INTERVAL '1 hour')
      ))`

	assert.Equal(t, expected, result)
}

func TestPostgresAdapter_HllInit(t *testing.T) {
	adapter := cube.NewPostgresAdapter()

	result := adapter.HllInit("user_id")
	expected := "hll_add_agg(hll_hash_any(user_id))"

	assert.Equal(t, expected, result)
}

func TestPostgresAdapter_HllMerge(t *testing.T) {
	adapter := cube.NewPostgresAdapter()

	result := adapter.HllMerge("hll_column")
	expected := "round(hll_cardinality(hll_union_agg(hll_column)))"

	assert.Equal(t, expected, result)
}

func TestPostgresAdapter_CountDistinctApprox(t *testing.T) {
	adapter := cube.NewPostgresAdapter()

	result := adapter.CountDistinctApprox("user_id")
	expected := "round(hll_cardinality(hll_add_agg(hll_hash_any(user_id))))"

	assert.Equal(t, expected, result)
}

func TestPostgresAdapter_SupportGeneratedSeriesForCustomTd(t *testing.T) {
	adapter := cube.NewPostgresAdapter()

	result := adapter.SupportGeneratedSeriesForCustomTd()
	assert.True(t, result)
}

func TestPostgresAdapter_ParamPlaceHolder(t *testing.T) {
	adapter := cube.NewPostgresAdapter()

	result := adapter.ParamPlaceHolder(0)
	expected := "$1"
	assert.Equal(t, expected, result)

	result = adapter.ParamPlaceHolder(5)
	expected = "$6"
	assert.Equal(t, expected, result)
}
