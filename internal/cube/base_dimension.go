package cube

// BaseDimension represents a base dimension
type BaseDimension struct {
	Query              *BaseQuery
	Dimension          interface{}
	Expression         interface{}
	ExpressionCubeName string
	ExpressionName     string
	IsMemberExpression bool
	JoinHint           []string
}

// NewBaseDimension creates a new BaseDimension
func NewBaseDimension(query *BaseQuery, dimension interface{}) *BaseDimension {
	bd := &BaseDimension{
		Query:    query,
		JoinHint: make([]string, 0),
	}

	// Handle expression dimensions
	if dimMap, ok := dimension.(map[string]interface{}); ok {
		if expr, exists := dimMap["expression"]; exists {
			bd.Expression = expr
			if cubeName, exists := dimMap["cubeName"].(string); exists {
				bd.ExpressionCubeName = cubeName
			}
			if exprName, exists := dimMap["expressionName"].(string); exists {
				bd.ExpressionName = exprName
			} else if cubeName, exists := dimMap["cubeName"].(string); exists {
				if name, exists := dimMap["name"].(string); exists {
					bd.ExpressionName = cubeName + "." + name
				}
			}
			bd.IsMemberExpression = true
		}
	} else if dimStr, ok := dimension.(string); ok {
		// Handle string dimensions
		// In a full implementation, we would parse join hints from the path
		// For now, we'll just store the dimension as is
		bd.Dimension = dimStr
	}

	return bd
}

// SelectColumns returns the SELECT columns for the dimension
func (bd *BaseDimension) SelectColumns() []string {
	dimSql := bd.DimensionSql()
	alias := bd.AliasName()

	if dimSql != "" && alias != "" {
		return []string{dimSql + " " + alias}
	}

	return []string{}
}

// HasNoRemapping checks if the dimension has no remapping
func (bd *BaseDimension) HasNoRemapping() bool {
	return bd.DimensionSql() == bd.AliasName()
}

// CumulativeSelectColumns returns the cumulative SELECT columns for the dimension
func (bd *BaseDimension) CumulativeSelectColumns() []string {
	alias := bd.AliasName()
	if alias != "" {
		return []string{alias}
	}
	return []string{}
}

// DimensionSql returns the SQL for the dimension
func (bd *BaseDimension) DimensionSql() string {
	if bd.Expression != nil {
		return bd.convertTzForRawTimeDimensionIfNeeded(func() string {
			// In a full implementation, this would evaluate the symbol SQL
			// For now, we'll return a placeholder
			return bd.ExpressionName
		})
	}

	// For segment dimensions
	if bd.isSegment() {
		return bd.wrapSegmentForDimensionSelect(bd.Query.DimensionSql(bd.Dimension.(string)))
	}

	return bd.convertTzForRawTimeDimensionIfNeeded(func() string {
		if dimStr, ok := bd.Dimension.(string); ok {
			return bd.Query.DimensionSql(dimStr)
		}
		return ""
	})
}

// convertTzForRawTimeDimensionIfNeeded converts timezone for raw time dimensions if needed
func (bd *BaseDimension) convertTzForRawTimeDimensionIfNeeded(sqlFunc func() string) string {
	// In a full implementation, we would check the query options
	// For now, we'll just call the function
	return sqlFunc()
}

// wrapSegmentForDimensionSelect wraps segment for dimension select
func (bd *BaseDimension) wrapSegmentForDimensionSelect(sql string) string {
	// In a full implementation, this would wrap the segment
	// For now, we'll just return the SQL as is
	return sql
}

// isSegment checks if the dimension is a segment
func (bd *BaseDimension) isSegment() bool {
	// In a full implementation, this would check if the dimension is a segment
	// For now, we'll return false
	return false
}

// SqlDefinition returns the SQL definition for the dimension
func (bd *BaseDimension) SqlDefinition() string {
	// In a full implementation, this would return the SQL definition
	// For now, we'll return a placeholder
	return ""
}

// GetMembers returns the members of the dimension
func (bd *BaseDimension) GetMembers() []interface{} {
	return []interface{}{bd}
}

// IsMultiStage checks if the dimension is multi-stage
func (bd *BaseDimension) IsMultiStage() bool {
	if bd.Expression != nil {
		return false
	}

	// In a full implementation, this would check the definition
	// For now, we'll return false
	return false
}

// Cube returns the cube for the dimension
func (bd *BaseDimension) Cube() map[string]interface{} {
	// In a full implementation, this would return the cube
	// For now, we'll return an empty map
	return make(map[string]interface{})
}

// DimensionDefinition returns the dimension definition
func (bd *BaseDimension) DimensionDefinition() map[string]interface{} {
	// In a full implementation, this would return the dimension definition
	// For now, we'll return an empty map
	return make(map[string]interface{})
}

// Definition returns the definition for the dimension
func (bd *BaseDimension) Definition() map[string]interface{} {
	if bd.Expression != nil {
		return map[string]interface{}{
			"sql":  bd.Expression,
			"type": "number",
		}
	}

	return bd.DimensionDefinition()
}

// AliasName returns the alias name for the dimension
func (bd *BaseDimension) AliasName() string {
	return bd.Query.EscapeColumnName(bd.UnescapedAliasName())
}

// UnescapedAliasName returns the unescaped alias name for the dimension
func (bd *BaseDimension) UnescapedAliasName() string {
	if bd.Expression != nil && bd.ExpressionName != "" {
		return bd.Query.AliasName(bd.ExpressionName)
	}

	if dimStr, ok := bd.Dimension.(string); ok {
		return bd.Query.AliasName(dimStr)
	}

	return ""
}

// DateFieldType returns the date field type for the dimension
func (bd *BaseDimension) DateFieldType() string {
	def := bd.DimensionDefinition()
	if fieldType, exists := def["fieldType"].(string); exists {
		return fieldType
	}
	return ""
}

// Path returns the path for the dimension
func (bd *BaseDimension) Path() []string {
	if bd.Expression != nil {
		return nil
	}

	// In a full implementation, this would parse the path
	// For now, we'll return an empty slice
	return make([]string, 0)
}

// ExpressionPath returns the expression path for the dimension
func (bd *BaseDimension) ExpressionPath() string {
	if bd.Expression != nil {
		return "expr:" + bd.ExpressionName
	}

	// path := bd.Path()
	// In a full implementation, this would convert the path to a string
	// For now, we'll return a placeholder
	return "dimension_path"
}
