package cube

import (
	"fmt"
	"regexp"
)

// ParamAllocator manages SQL parameter placeholders and values
type ParamAllocator struct {
	params []interface{}
}

// NewParamAllocator creates a new ParamAllocator
func NewParamAllocator(expressionParams []interface{}) *ParamAllocator {
	if expressionParams == nil {
		expressionParams = make([]interface{}, 0)
	}
	return &ParamAllocator{
		params: expressionParams,
	}
}

// AllocateParamsForQuestionString replaces question marks in SQL with parameter placeholders
func (pa *ParamAllocator) AllocateParamsForQuestionString(sql string, paramArray []interface{}) string {
	paramIndex := 0
	// Replace all ? with allocated parameters
	result := regexp.MustCompile(`\?`).ReplaceAllStringFunc(sql, func(s string) string {
		if paramIndex < len(paramArray) {
			result := pa.AllocateParam(paramArray[paramIndex])
			paramIndex++
			return result
		}
		return s
	})
	return result
}

// HasParametersInSql checks if SQL contains parameter placeholders
func (pa *ParamAllocator) HasParametersInSql(sql string) bool {
	matched, _ := regexp.MatchString(`\$\d+\$`, sql)
	return matched
}

// BuildSqlAndParams builds SQL and parameters array from annotated SQL
func (pa *ParamAllocator) BuildSqlAndParams(annotatedSql string, exportAnnotatedSql bool, shouldReuseParams bool) (string, []interface{}) {
	paramsInSqlOrder := make([]interface{}, 0)
	paramIndexMap := make(map[string]int)

	// Regular expression to match parameter placeholders like $1$, $2$, etc.
	re := regexp.MustCompile(`\$(\d+)\$`)
	
	if shouldReuseParams {
		result := re.ReplaceAllStringFunc(annotatedSql, func(match string) string {
			// Extract the parameter index
			submatch := re.FindStringSubmatch(match)
			if len(submatch) < 2 {
				return match
			}
			
			paramIndex := submatch[1]
			
			// Check if we already have this parameter
			newIndex, exists := paramIndexMap[paramIndex]
			if !exists {
				newIndex = len(paramsInSqlOrder)
				paramIndexMap[paramIndex] = newIndex
				indexInt := 0
				fmt.Sscanf(paramIndex, "%d", &indexInt)
				if indexInt < len(pa.params) {
					paramsInSqlOrder = append(paramsInSqlOrder, pa.params[indexInt])
				}
			}
			
			if exportAnnotatedSql {
				return fmt.Sprintf("$%d$", newIndex)
			}
			return pa.paramPlaceHolder(newIndex)
		})
		return result, paramsInSqlOrder
	}

	result := re.ReplaceAllStringFunc(annotatedSql, func(match string) string {
		// Extract the parameter index
		submatch := re.FindStringSubmatch(match)
		if len(submatch) < 2 {
			return match
		}
		
		paramIndex := submatch[1]
		indexInt := 0
		fmt.Sscanf(paramIndex, "%d", &indexInt)
		
		if indexInt < len(pa.params) {
			paramsInSqlOrder = append(paramsInSqlOrder, pa.params[indexInt])
		}
		
		if exportAnnotatedSql {
			return fmt.Sprintf("$%d$", len(paramsInSqlOrder)-1)
		}
		return pa.paramPlaceHolder(len(paramsInSqlOrder) - 1)
	})
	
	return result, paramsInSqlOrder
}

// AllocateParam allocates a new parameter and returns its placeholder
func (pa *ParamAllocator) AllocateParam(param interface{}) string {
	paramIndex := len(pa.params)
	pa.params = append(pa.params, param)
	return fmt.Sprintf("$%d$", paramIndex)
}

// GetParams returns all allocated parameters
func (pa *ParamAllocator) GetParams() []interface{} {
	return pa.params
}

// paramPlaceHolder returns the placeholder for a parameter at the given index
// This is the base implementation that returns '?' - it will be overridden by database-specific allocators
func (pa *ParamAllocator) paramPlaceHolder(paramIndex int) string {
	return "?"
}