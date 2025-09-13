package cube

import (
	"time"
)

// Granularity represents a time granularity
type Granularity struct {
	Granularity         string
	GranularityInterval string
	QueryTimezone       string
	GranularityOffset   string
	Origin              time.Time
	PredefinedGranularity bool
}

// NewGranularity creates a new Granularity
func NewGranularity(timezone string, timeDimension map[string]interface{}) *Granularity {
	g := &Granularity{}
	
	if granularity, exists := timeDimension["granularity"].(string); exists {
		g.Granularity = granularity
		g.PredefinedGranularity = g.isPredefinedGranularity(granularity)
		g.QueryTimezone = timezone
		if g.QueryTimezone == "" {
			g.QueryTimezone = "UTC"
		}
		
		// Set default origin to start of current year
		now := time.Now()
		g.Origin = time.Date(now.Year(), 1, 1, 0, 0, 0, 0, time.UTC)
		
		if g.PredefinedGranularity {
			g.GranularityInterval = "1 " + granularity
		} else {
			// In a full implementation, we would handle custom granularities
			// For now, we'll just set a default interval
			g.GranularityInterval = "1 " + granularity
		}
	}
	
	return g
}

// isPredefinedGranularity checks if a granularity is predefined
func (g *Granularity) isPredefinedGranularity(granularity string) bool {
	predefined := []string{"second", "minute", "hour", "day", "week", "month", "quarter", "year"}
	for _, p := range predefined {
		if p == granularity {
			return true
		}
	}
	return false
}

// IsPredefined checks if the granularity is predefined
func (g *Granularity) IsPredefined() bool {
	return g.PredefinedGranularity
}

// OriginLocalFormatted returns the origin date string in query timezone
func (g *Granularity) OriginLocalFormatted() string {
	// In a full implementation, we would format the time properly
	// For now, we'll return a placeholder
	return "2020-01-01T00:00:00.000"
}

// OriginUtcFormatted returns the origin date string in UTC timezone
func (g *Granularity) OriginUtcFormatted() string {
	// In a full implementation, we would format the time properly
	// For now, we'll return a placeholder
	return "2020-01-01T00:00:00.000Z"
}

// MinGranularity returns the minimum granularity
func (g *Granularity) MinGranularity() string {
	if g.PredefinedGranularity {
		return g.Granularity
	}
	
	if g.GranularityOffset != "" {
		// In a full implementation, we would calculate the minimum granularity
		// For now, we'll return the granularity from interval
		return g.GranularityFromInterval()
	}
	
	if !g.Origin.IsZero() {
		// In a full implementation, we would calculate the minimum granularity
		// For now, we'll return the granularity from interval
		return g.GranularityFromInterval()
	}
	
	return g.GranularityFromInterval()
}

// TimeSeriesForInterval returns time series for an interval
func (g *Granularity) TimeSeriesForInterval(dateRange []string, options map[string]interface{}) [][]string {
	if g.PredefinedGranularity {
		// In a full implementation, we would generate the time series
		// For now, we'll return a placeholder
		return [][]string{{dateRange[0], dateRange[1]}}
	}
	
	// In a full implementation, we would generate the time series for custom intervals
	// For now, we'll return a placeholder
	return [][]string{{dateRange[0], dateRange[1]}}
}

// ResolvedGranularity returns the resolved granularity
func (g *Granularity) ResolvedGranularity() string {
	if g.PredefinedGranularity {
		return g.Granularity
	}
	
	return g.GranularityFromInterval()
}

// GranularityFromInterval returns the granularity from interval
func (g *Granularity) GranularityFromInterval() string {
	return g.granularityFromIntervalString(g.GranularityInterval)
}

// GranularityFromOffset returns the granularity from offset
func (g *Granularity) GranularityFromOffset() string {
	if g.GranularityOffset != "" {
		return g.granularityFromIntervalString(g.GranularityOffset)
	}
	return ""
}

// granularityFromIntervalString returns the granularity from interval string
func (g *Granularity) granularityFromIntervalString(interval string) string {
	// In a full implementation, we would parse the interval string
	// For now, we'll return a placeholder
	if len(interval) > 2 {
		return interval[2:]
	}
	return interval
}

// IsAlignedWithDateRange checks if the granularity is aligned with a date range
func (g *Granularity) IsAlignedWithDateRange(dateRange []string) bool {
	// In a full implementation, we would check alignment
	// For now, we'll return true
	return true
}

// IsNaturalAligned checks if the granularity is naturally aligned
func (g *Granularity) IsNaturalAligned() bool {
	// In a full implementation, we would check natural alignment
	// For now, we'll return true
	return true
}