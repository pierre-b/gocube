package cube

import "fmt"

// PostgresParamAllocator is a PostgreSQL-specific parameter allocator
type PostgresParamAllocator struct {
	*ParamAllocator
}

// NewPostgresParamAllocator creates a new PostgresParamAllocator
func NewPostgresParamAllocator(expressionParams []interface{}) *PostgresParamAllocator {
	return &PostgresParamAllocator{
		ParamAllocator: NewParamAllocator(expressionParams),
	}
}

// AllocateParam allocates a new parameter and returns its PostgreSQL-specific placeholder
func (pa *PostgresParamAllocator) AllocateParam(param interface{}) string {
	paramIndex := len(pa.params)
	pa.params = append(pa.params, param)
	return fmt.Sprintf("$%d", paramIndex+1)
}

// paramPlaceHolder returns the PostgreSQL-specific parameter placeholder
func (pa *PostgresParamAllocator) paramPlaceHolder(paramIndex int) string {
	return fmt.Sprintf("$%d", paramIndex+1)
}