package cube

import (
	"fmt"
	"strings"
)

// BaseFilter represents a base filter
type BaseFilter struct {
	Query     *BaseQuery
	Dimension string
	Measure   string
	Operator  string
	Values    []interface{}
}

// NewBaseFilter creates a new BaseFilter
func NewBaseFilter(query *BaseQuery, filter map[string]interface{}) *BaseFilter {
	bf := &BaseFilter{
		Query: query,
	}

	if dim, ok := filter["dimension"].(string); ok {
		bf.Dimension = dim
	}

	if measure, ok := filter["measure"].(string); ok {
		bf.Measure = measure
	}

	if op, ok := filter["operator"].(string); ok {
		bf.Operator = op
	}

	if values, ok := filter["values"].([]interface{}); ok {
		bf.Values = values
	} else if value, ok := filter["values"]; ok {
		bf.Values = []interface{}{value}
	}

	return bf
}

// FilterToWhere returns the WHERE clause for the filter
func (bf *BaseFilter) FilterToWhere() string {
	if bf.Operator == "measureFilter" {
		return bf.measureFilterToWhere()
	}

	var columnSql string
	if bf.Measure != "" {
		columnSql = bf.Query.MeasureSql(bf.Measure)
	} else {
		columnSql = bf.Query.DimensionSql(bf.Dimension)
	}

	return bf.conditionSql(columnSql)
}

// measureFilterToWhere handles measure filters
func (bf *BaseFilter) measureFilterToWhere() string {
	// Simplified implementation for now
	return ""
}

// conditionSql returns the SQL condition for the filter
func (bf *BaseFilter) conditionSql(columnSql string) string {
	operatorMethod := bf.camelizeOperator()

	switch operatorMethod {
	case "equals":
		return bf.equalsWhere(columnSql)
	case "notEquals":
		return bf.notEqualsWhere(columnSql)
	case "in":
		return bf.inWhere(columnSql)
	case "notIn":
		return bf.notInWhere(columnSql)
	case "set":
		return bf.setWhere(columnSql)
	case "notSet":
		return bf.notSetWhere(columnSql)
	case "gt":
		return bf.gtWhere(columnSql)
	case "gte":
		return bf.gteWhere(columnSql)
	case "lt":
		return bf.ltWhere(columnSql)
	case "lte":
		return bf.lteWhere(columnSql)
	case "contains":
		return bf.containsWhere(columnSql)
	case "notContains":
		return bf.notContainsWhere(columnSql)
	case "startsWith":
		return bf.startsWithWhere(columnSql)
	case "notStartsWith":
		return bf.notStartsWithWhere(columnSql)
	case "endsWith":
		return bf.endsWithWhere(columnSql)
	case "notEndsWith":
		return bf.notEndsWithWhere(columnSql)
	default:
		return "1 = 1" // Always true as fallback
	}
}

// camelizeOperator converts the operator to camel case
func (bf *BaseFilter) camelizeOperator() string {
	// Simplified implementation - in a real implementation, we would use a proper camelCase function
	switch bf.Operator {
	case "equals":
		return "equals"
	case "not_equals":
		return "notEquals"
	case "in":
		return "in"
	case "not_in":
		return "notIn"
	case "set":
		return "set"
	case "not_set":
		return "notSet"
	case "gt":
		return "gt"
	case "gte":
		return "gte"
	case "lt":
		return "lt"
	case "lte":
		return "lte"
	case "contains":
		return "contains"
	case "not_contains":
		return "notContains"
	case "starts_with":
		return "startsWith"
	case "not_starts_with":
		return "notStartsWith"
	case "ends_with":
		return "endsWith"
	case "not_ends_with":
		return "notEndsWith"
	default:
		return bf.Operator
	}
}

// filterParams returns the filter parameters
func (bf *BaseFilter) filterParams() []interface{} {
	// Simplified implementation for now
	return bf.Values
}

// equalsWhere returns the SQL for equals operator
func (bf *BaseFilter) equalsWhere(column string) string {
	if len(bf.Values) > 1 {
		return bf.inWhere(column)
	}

	if bf.valuesContainNull() {
		return bf.notSetWhere(column)
	}

	firstParam := bf.firstParameter()
	return fmt.Sprintf("%s = %s%s", column, firstParam, bf.orIsNullCheck(column, false))
}

// notEqualsWhere returns the SQL for not equals operator
func (bf *BaseFilter) notEqualsWhere(column string) string {
	if len(bf.Values) > 1 {
		return bf.notInWhere(column)
	}

	if bf.valuesContainNull() {
		return bf.setWhere(column)
	}

	firstParam := bf.firstParameter()
	return fmt.Sprintf("%s <> %s%s", column, firstParam, bf.orIsNullCheck(column, true))
}

// inWhere returns the SQL for in operator
func (bf *BaseFilter) inWhere(column string) string {
	if len(bf.Values) == 0 {
		return "1 = 1"
	}

	placeholders := bf.inPlaceholders()
	return fmt.Sprintf("%s IN %s%s", column, placeholders, bf.orIsNullCheck(column, false))
}

// notInWhere returns the SQL for not in operator
func (bf *BaseFilter) notInWhere(column string) string {
	if len(bf.Values) == 0 {
		return "1 = 1"
	}

	placeholders := bf.inPlaceholders()
	return fmt.Sprintf("%s NOT IN %s%s", column, placeholders, bf.orIsNullCheck(column, true))
}

// setWhere returns the SQL for set operator
func (bf *BaseFilter) setWhere(column string) string {
	return fmt.Sprintf("%s IS NOT NULL", column)
}

// notSetWhere returns the SQL for not set operator
func (bf *BaseFilter) notSetWhere(column string) string {
	return fmt.Sprintf("%s IS NULL", column)
}

// gtWhere returns the SQL for greater than operator
func (bf *BaseFilter) gtWhere(column string) string {
	firstParam := bf.firstParameter()
	return fmt.Sprintf("%s > %s", column, firstParam)
}

// gteWhere returns the SQL for greater than or equal operator
func (bf *BaseFilter) gteWhere(column string) string {
	firstParam := bf.firstParameter()
	return fmt.Sprintf("%s >= %s", column, firstParam)
}

// ltWhere returns the SQL for less than operator
func (bf *BaseFilter) ltWhere(column string) string {
	firstParam := bf.firstParameter()
	return fmt.Sprintf("%s < %s", column, firstParam)
}

// lteWhere returns the SQL for less than or equal operator
func (bf *BaseFilter) lteWhere(column string) string {
	firstParam := bf.firstParameter()
	return fmt.Sprintf("%s <= %s", column, firstParam)
}

// containsWhere returns the SQL for contains operator
func (bf *BaseFilter) containsWhere(column string) string {
	return bf.likeOr(column, false, "contains")
}

// notContainsWhere returns the SQL for not contains operator
func (bf *BaseFilter) notContainsWhere(column string) string {
	return bf.likeOr(column, true, "contains")
}

// startsWithWhere returns the SQL for starts with operator
func (bf *BaseFilter) startsWithWhere(column string) string {
	return bf.likeOr(column, false, "starts")
}

// notStartsWithWhere returns the SQL for not starts with operator
func (bf *BaseFilter) notStartsWithWhere(column string) string {
	return bf.likeOr(column, true, "starts")
}

// endsWithWhere returns the SQL for ends with operator
func (bf *BaseFilter) endsWithWhere(column string) string {
	return bf.likeOr(column, false, "ends")
}

// notEndsWithWhere returns the SQL for not ends with operator
func (bf *BaseFilter) notEndsWithWhere(column string) string {
	return bf.likeOr(column, true, "ends")
}

// likeOr returns SQL filter statement (union with the logical OR)
func (bf *BaseFilter) likeOr(column string, not bool, likeType string) string {
	var conditions []string
	for _, param := range bf.filterParams() {
		condition := bf.likeIgnoreCase(column, not, param, likeType)
		conditions = append(conditions, condition)
	}

	result := strings.Join(conditions, " AND ")
	if !not {
		result = strings.Join(conditions, " OR ")
	}

	return result + bf.orIsNullCheck(column, not)
}

// likeIgnoreCase returns SQL LIKE statement
func (bf *BaseFilter) likeIgnoreCase(column string, not bool, param interface{}, likeType string) string {
	var prefix, suffix string

	if likeType == "" || likeType == "contains" || likeType == "ends" {
		prefix = "'%' || "
	}

	if likeType == "" || likeType == "contains" || likeType == "starts" {
		suffix = " || '%'"
	}

	notStr := ""
	if not {
		notStr = " NOT"
	}

	allocatedParam := bf.allocateParam(param)
	return fmt.Sprintf("%s%s ILIKE %s%s%s", column, notStr, prefix, allocatedParam, suffix)
}

// orIsNullCheck returns the OR IS NULL check
func (bf *BaseFilter) orIsNullCheck(column string, not bool) string {
	if bf.shouldAddOrIsNull(not) {
		return fmt.Sprintf(" OR %s IS NULL", column)
	}
	return ""
}

// shouldAddOrIsNull determines if we should add OR IS NULL
func (bf *BaseFilter) shouldAddOrIsNull(not bool) bool {
	if not {
		return !bf.valuesContainNull()
	}
	return bf.valuesContainNull()
}

// allocateParam allocates a parameter
func (bf *BaseFilter) allocateParam(param interface{}) string {
	return bf.Query.ParamAllocator.AllocateParam(param)
}

// firstParameter returns the first parameter
func (bf *BaseFilter) firstParameter() string {
	params := bf.filterParams()
	if len(params) == 0 {
		return ""
	}
	return bf.allocateParam(params[0])
}

// inPlaceholders returns the placeholders for IN clause
func (bf *BaseFilter) inPlaceholders() string {
	var placeholders []string
	for _, param := range bf.filterParams() {
		allocatedParam := bf.allocateParam(param)
		placeholders = append(placeholders, allocatedParam)
	}
	return fmt.Sprintf("(%s)", strings.Join(placeholders, ", "))
}

// valuesContainNull checks if values contain null
func (bf *BaseFilter) valuesContainNull() bool {
	for _, value := range bf.Values {
		if value == nil {
			return true
		}
	}
	return false
}

// GetMembers returns the filter members
func (bf *BaseFilter) GetMembers() []interface{} {
	// Simplified implementation
	return []interface{}{bf}
}
