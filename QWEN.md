# Qwen Code Context for GoCube Development

## Project Overview

We are porting the Cube.js schema compiler to Go using Test-Driven Development (TDD). The goal is to create a Go library that can transform Cube.js schema definitions into SQL queries, maintaining compatibility with existing Cube.js schemas.

## Development Approach

We're following a TDD approach:
1. Write failing tests based on Cube.js behavior
2. Implement minimal code to pass the tests
3. Refactor and optimize while keeping tests green

## Current Focus

We're currently working on Phase 1 implementation:
- Base Query Engine
- Parameter Allocation
- PostgreSQL Adapter (MySQL and other adapters will be implemented later)
- Filter Processing
- Dimension/Measure Processing
- Time Dimensions

## Directory Structure

```
gocube/
├── go.mod
├── go.sum
├── README.md
├── internal/
│   ├── query/          # Core query processing
│   ├── adapters/       # Database adapters (PostgreSQL, MySQL, etc.)
│   ├── filters/        # Filter processing
│   ├── dimensions/     # Dimension and measure processing
│   ├── joins/          # Join processing
│   ├── preagg/         # Pre-aggregation support
│   ├── params/         # Parameter allocation
│   └── compiler/       # Schema compilation
├── pkg/
│   └── schema/         # Public schema types and definitions
├── examples/
└── tests/
```

## Key Components to Implement

Based on our analysis of the Cube.js codebase, these are the core components we need to port:

### 1. Base Query Engine (`internal/query`)
- Main query processing orchestration
- SQL generation coordination
- Core SQL generation methods:
  - `buildSqlAndParams()`
  - `buildParamAnnotatedSql()`
  - `simpleQuery()`
  - `commonQuery()`
  - SQL clause generation methods

### 2. Database Adapters (`internal/adapters`)
- Interface for database-specific SQL generation
- PostgreSQL implementation
- MySQL implementation
- Key methods:
  - `convertTz()`
  - `timeGroupedColumn()`
  - `dateBin()`
  - `sqlTemplates()`

### 3. Parameter Allocation (`internal/params`)
- SQL parameter placeholder management
- Parameter value tracking
- SQL and parameter binding
- Key methods:
  - `buildSqlAndParams()`
  - `paramPlaceHolder()`
  - `allocateParam()`

### 4. Filter Processing (`internal/filters`)
- Filter condition SQL generation
- Operator handling
- Date range filtering
- Measure filtering

### 5. Dimension and Measure Processing (`internal/dimensions`)
- Dimension SQL generation
- Measure SQL generation
- Time dimension processing
- Aggregation function handling

## Testing Strategy

1. **Unit Tests**: Individual component testing, following the patterns and coverage of the official Cube.js schema-compiler unit tests
2. **Integration Tests**: Database adapter testing
3. **SQL Comparison**: Compare generated SQL with Cube.js output
4. **Performance Tests**: Query generation performance
5. **Compatibility Tests**: Ensure SQL compatibility across databases

## Reference Implementation

The reference implementation is the Cube.js schema compiler located at:
`/Users/pierre/Sites/gocube/code/cube/packages/cubejs-schema-compiler`

Key files to reference:
- `src/adapter/BaseQuery.js` - Core query processing class
- `src/adapter/PostgresQuery.ts` - PostgreSQL adapter
- `src/adapter/ParamAllocator.ts` - Parameter allocation
- `test/unit/postgres-query.test.ts` - Testing patterns for PostgreSQL adapter
- `test/unit/*` - All unit tests in this directory should be used as reference for our TDD approach

## Next Steps

1. Create basic structure for the BaseQuery implementation
2. Implement ParamAllocator with tests, following the unit tests in the reference implementation
3. Create adapter interface and PostgreSQL implementation (MySQL and other adapters will be implemented later)
4. Implement filter processing
5. Add dimension and measure processing
6. Add time dimension support