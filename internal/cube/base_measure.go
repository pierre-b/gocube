package cube

// BaseMeasure represents a base measure
type BaseMeasure struct {
	Query              *BaseQuery
	Measure            interface{}
	Expression         interface{}
	ExpressionCubeName string
	ExpressionName     string
	IsMemberExpression bool
	PatchedMeasure     map[string]interface{}
	JoinHint           []string
}

// NewBaseMeasure creates a new BaseMeasure
func NewBaseMeasure(query *BaseQuery, measure interface{}) *BaseMeasure {
	bm := &BaseMeasure{
		Query:    query,
		JoinHint: make([]string, 0),
	}

	// Handle expression measures
	if measureMap, ok := measure.(map[string]interface{}); ok {
		if expr, exists := measureMap["expression"]; exists {
			bm.Expression = expr
			if cubeName, exists := measureMap["cubeName"].(string); exists {
				bm.ExpressionCubeName = cubeName
			}
			if exprName, exists := measureMap["expressionName"].(string); exists {
				bm.ExpressionName = exprName
			} else if cubeName, exists := measureMap["cubeName"].(string); exists {
				if name, exists := measureMap["name"].(string); exists {
					bm.ExpressionName = cubeName + "." + name
				}
			}
			bm.IsMemberExpression = true

			// Handle patched measures
			if exprMap, ok := expr.(map[string]interface{}); ok {
				if exprType, exists := exprMap["type"].(string); exists && exprType == "PatchMeasure" {
					bm.PatchedMeasure = bm.preparePatchedMeasure(
						exprMap["sourceMeasure"].(string),
						exprMap["replaceAggregationType"],
						exprMap["addFilters"],
					)
				}
			}
		}
	} else if measureStr, ok := measure.(string); ok {
		// Handle string measures
		// In a full implementation, we would parse join hints from the path
		// For now, we'll just store the measure as is
		bm.Measure = measureStr
	}

	return bm
}

// preparePatchedMeasure prepares a patched measure
func (bm *BaseMeasure) preparePatchedMeasure(sourceMeasure string, newMeasureType interface{}, addFilters interface{}) map[string]interface{} {
	// In a full implementation, this would prepare a patched measure
	// For now, we'll return an empty map
	return make(map[string]interface{})
}

// GetMembers returns the members of the measure
func (bm *BaseMeasure) GetMembers() []interface{} {
	return []interface{}{bm}
}

// SelectColumns returns the SELECT columns for the measure
func (bm *BaseMeasure) SelectColumns() []string {
	measureSql := bm.MeasureSql()
	alias := bm.AliasName()

	if measureSql != "" && alias != "" {
		return []string{measureSql + " " + alias}
	}

	return []string{}
}

// HasNoRemapping checks if the measure has no remapping
func (bm *BaseMeasure) HasNoRemapping() bool {
	return bm.MeasureSql() == bm.AliasName()
}

// CumulativeSelectColumns returns the cumulative SELECT columns for the measure
func (bm *BaseMeasure) CumulativeSelectColumns() []string {
	cumulativeSql := bm.CumulativeMeasureSql()
	alias := bm.AliasName()

	if cumulativeSql != "" && alias != "" {
		return []string{cumulativeSql + " " + alias}
	}

	return []string{}
}

// CumulativeMeasureSql returns the cumulative SQL for the measure
func (bm *BaseMeasure) CumulativeMeasureSql() string {
	// In a full implementation, this would evaluate the symbol SQL with context
	// For now, we'll just return the measure SQL
	return bm.MeasureSql()
}

// MeasureSql returns the SQL for the measure
func (bm *BaseMeasure) MeasureSql() string {
	if bm.Expression != nil {
		return bm.convertTzForRawTimeDimensionIfNeeded(func() string {
			// In a full implementation, this would evaluate the symbol SQL
			// For now, we'll return a placeholder
			return bm.ExpressionName
		})
	}

	// For regular measures
	return bm.Query.MeasureSql(bm.Measure.(string))
}

// convertTzForRawTimeDimensionIfNeeded converts timezone for raw time dimensions if needed
func (bm *BaseMeasure) convertTzForRawTimeDimensionIfNeeded(sqlFunc func() string) string {
	// In a full implementation, we would check the query options
	// For now, we'll just call the function
	return sqlFunc()
}

// Cube returns the cube for the measure
func (bm *BaseMeasure) Cube() map[string]interface{} {
	// In a full implementation, this would return the cube
	// For now, we'll return an empty map
	return make(map[string]interface{})
}

// MeasureDefinition returns the measure definition
func (bm *BaseMeasure) MeasureDefinition() map[string]interface{} {
	if bm.PatchedMeasure != nil {
		return bm.PatchedMeasure
	}

	// In a full implementation, this would return the measure definition
	// For now, we'll return an empty map
	return make(map[string]interface{})
}

// Definition returns the definition for the measure
func (bm *BaseMeasure) Definition() map[string]interface{} {
	if bm.PatchedMeasure != nil {
		return bm.PatchedMeasure
	}

	if bm.Expression != nil {
		return map[string]interface{}{
			"sql":  bm.Expression,
			"type": "number",
		}
	}

	return bm.MeasureDefinition()
}

// AliasName returns the alias name for the measure
func (bm *BaseMeasure) AliasName() string {
	return bm.Query.EscapeColumnName(bm.UnescapedAliasName())
}

// UnescapedAliasName returns the unescaped alias name for the measure
func (bm *BaseMeasure) UnescapedAliasName() string {
	if bm.Expression != nil && bm.ExpressionName != "" {
		return bm.Query.AliasName(bm.ExpressionName)
	}

	if measureStr, ok := bm.Measure.(string); ok {
		return bm.Query.AliasName(measureStr)
	}

	return ""
}

// IsCumulative checks if the measure is cumulative
func (bm *BaseMeasure) IsCumulative() bool {
	if bm.Expression != nil {
		return false
	}

	// In a full implementation, this would check the definition
	// For now, we'll return false
	return false
}

// IsMultiStage checks if the measure is multi-stage
func (bm *BaseMeasure) IsMultiStage() bool {
	if bm.Expression != nil {
		return false
	}

	def := bm.Definition()
	if multiStage, exists := def["multiStage"].(bool); exists {
		return multiStage
	}

	return false
}

// IsAdditive checks if the measure is additive
func (bm *BaseMeasure) IsAdditive() bool {
	if bm.Expression != nil {
		return false
	}

	def := bm.MeasureDefinition()
	if multiStage, exists := def["multiStage"].(bool); exists && multiStage {
		return false
	}

	if measureType, exists := def["type"].(string); exists {
		return measureType == "sum" || measureType == "count" || measureType == "countDistinctApprox" ||
			measureType == "min" || measureType == "max"
	}

	return false
}

// StaticIsCumulative checks if a definition is cumulative
func (bm *BaseMeasure) StaticIsCumulative(definition map[string]interface{}) bool {
	if measureType, exists := definition["type"].(string); exists {
		return measureType == "runningTotal" || definition["rollingWindow"] != nil
	}
	return false
}

// RollingWindowDefinition returns the rolling window definition
func (bm *BaseMeasure) RollingWindowDefinition() map[string]interface{} {
	def := bm.MeasureDefinition()
	if measureType, exists := def["type"].(string); exists && measureType == "runningTotal" {
		// In a full implementation, this would throw an error
		// For now, we'll return an empty map
		return make(map[string]interface{})
	}

	if rollingWindow, exists := def["rollingWindow"]; exists {
		if rwMap, ok := rollingWindow.(map[string]interface{}); ok {
			if rwType, exists := rwMap["type"].(string); exists && rwType != "" && rwType != "fixed" {
				// In a full implementation, this would throw an error
				// For now, we'll return the rolling window
				return rwMap
			}
			return rwMap
		}
	}

	return make(map[string]interface{})
}

// DateJoinCondition returns the date join condition
func (bm *BaseMeasure) DateJoinCondition() interface{} {
	def := bm.MeasureDefinition()
	if measureType, exists := def["type"].(string); exists && measureType == "runningTotal" {
		// In a full implementation, this would return the running total date join condition
		// For now, we'll return nil
		return nil
	}

	if rollingWindow, exists := def["rollingWindow"]; exists {
		if rwMap, ok := rollingWindow.(map[string]interface{}); ok {
			if rwType, exists := rwMap["type"].(string); exists && rwType == "to_date" {
				// In a full implementation, this would return the rolling window to date join condition
				// For now, we'll return nil
				return nil
			}

			// In a full implementation, this would return the rolling window date join condition
			// For now, we'll return nil
			return nil
		}
	}

	return nil
}

// WindowGranularity returns the window granularity
func (bm *BaseMeasure) WindowGranularity() string {
	def := bm.MeasureDefinition()
	if rollingWindow, exists := def["rollingWindow"]; exists {
		if _, ok := rollingWindow.(map[string]interface{}); ok {
			// In a full implementation, this would calculate the minimum granularity
			// For now, we'll return an empty string
			return ""
		}
	}

	return ""
}

// MinGranularity returns the minimum granularity
func (bm *BaseMeasure) MinGranularity(granularityA string, granularityB string) string {
	// In a full implementation, this would calculate the minimum granularity
	// For now, we'll return an empty string
	return ""
}

// GranularityFromInterval returns the granularity from an interval
func (bm *BaseMeasure) GranularityFromInterval(interval string) string {
	if interval == "" {
		return ""
	}

	// In a full implementation, this would parse the interval
	// For now, we'll return a placeholder
	if len(interval) > 3 {
		return interval[:3]
	}

	return interval
}

// ShouldUngroupForCumulative checks if the measure should be ungrouped for cumulative
func (bm *BaseMeasure) ShouldUngroupForCumulative() bool {
	def := bm.MeasureDefinition()
	if rollingWindow, exists := def["rollingWindow"]; exists {
		// In a full implementation, this would also check if the measure is additive
		// For now, we'll just check if rollingWindow exists
		return rollingWindow != nil
	}

	return false
}

// SqlDefinition returns the SQL definition for the measure
func (bm *BaseMeasure) SqlDefinition() string {
	def := bm.MeasureDefinition()
	if sql, exists := def["sql"].(string); exists {
		return sql
	}
	return ""
}

// Path returns the path for the measure
func (bm *BaseMeasure) Path() []string {
	if bm.Expression != nil {
		return nil
	}

	// In a full implementation, this would parse the path
	// For now, we'll return an empty slice
	return make([]string, 0)
}

// ExpressionPath returns the expression path for the measure
func (bm *BaseMeasure) ExpressionPath() string {
	if bm.Expression != nil {
		return "expr:" + bm.ExpressionName
	}

	// path := bm.Path()
	// In a full implementation, this would convert the path to a string
	// For now, we'll return a placeholder
	return "measure_path"
}
