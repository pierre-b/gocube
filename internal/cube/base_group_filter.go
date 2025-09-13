package cube

import (
	"strings"
)

// BaseGroupFilter represents a group filter (AND/OR)
type BaseGroupFilter struct {
	Values   []interface{}
	Operator string
	Measure  string
	Dimension string
}

// NewBaseGroupFilter creates a new BaseGroupFilter
func NewBaseGroupFilter(filter map[string]interface{}) *BaseGroupFilter {
	bgf := &BaseGroupFilter{}
	
	if values, ok := filter["values"].([]interface{}); ok {
		bgf.Values = values
	}
	
	if op, ok := filter["operator"].(string); ok {
		bgf.Operator = op
	}
	
	if measure, ok := filter["measure"].(string); ok {
		bgf.Measure = measure
	}
	
	if dimension, ok := filter["dimension"].(string); ok {
		bgf.Dimension = dimension
	}
	
	return bgf
}

// IsDateOperator returns whether the filter is a date operator
func (bgf *BaseGroupFilter) IsDateOperator() bool {
	return false
}

// ConditionSql returns the SQL condition for the filter
func (bgf *BaseGroupFilter) ConditionSql(column string) string {
	var conditions []string
	for _, value := range bgf.Values {
		if filter, ok := value.(*BaseFilter); ok {
			conditions = append(conditions, filter.conditionSql(column))
		}
	}
	
	operator := "AND"
	if bgf.Operator == "or" {
		operator = "OR"
	}
	
	return "(\n" + strings.Join(conditions, " "+operator+" ") + "\n)"
}

// FilterToWhere returns the WHERE clause for the filter
func (bgf *BaseGroupFilter) FilterToWhere() string {
	var conditions []string
	for _, value := range bgf.Values {
		if filter, ok := value.(*BaseFilter); ok {
			sql := filter.FilterToWhere()
			if sql != "" {
				conditions = append(conditions, "("+sql+")")
			}
		} else if groupFilter, ok := value.(*BaseGroupFilter); ok {
			sql := groupFilter.FilterToWhere()
			if sql != "" {
				conditions = append(conditions, "("+sql+")")
			}
		}
	}
	
	if len(conditions) == 0 {
		return ""
	}
	
	operator := "AND"
	if bgf.Operator == "or" {
		operator = "OR"
	}
	
	return strings.Join(conditions, " "+operator+" ")
}

// FilterParams returns the filter parameters
func (bgf *BaseGroupFilter) FilterParams() []interface{} {
	var params []interface{}
	for _, value := range bgf.Values {
		if filter, ok := value.(*BaseFilter); ok {
			params = append(params, filter.filterParams()...)
		} else if groupFilter, ok := value.(*BaseGroupFilter); ok {
			params = append(params, groupFilter.FilterParams()...)
		}
	}
	return params
}

// GetMembers returns the filter members
func (bgf *BaseGroupFilter) GetMembers() []interface{} {
	var members []interface{}
	for _, value := range bgf.Values {
		if filter, ok := value.(*BaseFilter); ok {
			members = append(members, filter.GetMembers()...)
		} else if groupFilter, ok := value.(*BaseGroupFilter); ok {
			members = append(members, groupFilter.GetMembers()...)
		} else {
			members = append(members, value)
		}
	}
	return members
}