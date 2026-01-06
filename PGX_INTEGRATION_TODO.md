# pgx Integration - Planned Work

Status: Work in progress based on PR [#523](https://github.com/go-jet/jet/pull/523)

## Overview

The goal is to complete pgx v5 support for Jet, providing a fully functional alternative to the `database/sql` driver. Current implementation covers SELECT queries but is missing Exec operations and has test coverage gaps.

## High Priority - Required for Basic Functionality

### 1. ✅ Implement Exec Support (COMPLETED)
- **Status**: Done (Jan 6, 2026)
- **Changes**:
  - Added `ExecutablePgxV5` interface in `qrm/db.go`
  - Created `ExecPgxV5()` function in `qrm/qrm_pgx_v5.go`
  - Created `pgxV5.Exec()` public API
  - Added `ExecWithLogging()` helper in `internal/jet/statement.go`
  - Added 8 tests covering INSERT/UPDATE/DELETE with pool, conn, and tx

### 2. Fix SELECT_JSON_ARR Timestamp Bug
- **Goal**: Fix nil timestamp issue when using `SELECT_JSON_ARR()` with pgxV5
- **Issue**: DevX86 reported timestamps return `"0001-01-01T00:00:00Z"` (zero value) 
- **Investigation**: 
  - Check `qrm/qrm_pgx_v5.go` JSON unmarshaling path
  - Verify `qrm/scan_context.go` handles pgx rows correctly
  - Compare with working SELECT (non-JSON) queries
- **Priority**: CRITICAL - breaks JSON functionality

### 3. Test Coverage & Suite Reusability
- **Goal**: Reach 90% coverage on pgx-specific code AND run existing postgres tests against both drivers
- **Current Coverage**: 
  - `qrm/qrm_pgx_v5.go`: 57.93% (37 missing, 16 partial)
  - `qrm/qrm.go`: 73.91% (4 missing, 2 partial)
- **Approach**:
  1. Create minimal `TestDB` abstraction interface (for reusability)
  2. Update `TestMain()` to loop over both `database/sql` and pgx drivers
  3. Implement pgx transaction wrapper
  4. Add tests for:
     - All Exec operations (INSERT, UPDATE, DELETE)
     - Edge cases in scanning
     - Error handling paths
     - Transaction support with both drivers
  5. Conditionally skip Exec tests until pgx Exec support is implemented
- **Benefit**: 
  - Single test suite validates both implementations
  - Ensures coverage across both drivers
  - Catches driver-specific issues early
- **Timeline**: After Exec support is implemented
- **Priority**: HIGH - ensures reliability and compatibility

## Medium Priority - Important for Full Feature Parity

### 4. Connection Pool & Transaction Support
- **Goal**: Document and ensure seamless pgx pool and transaction support
- **Work**:
  - Validate `pgxpool.Pool` compatibility with Jet queries
  - Create transaction wrapper for pgx (`pgx.Tx`) to work with Jet
  - Add examples showing pool usage with connection/transaction lifecycle
  - Document transaction patterns (Begin/Rollback/Commit)
  - Ensure both single connections and pools work equally
- **Status**: Should work, needs validation and documentation
- **Benefit**: Production-ready setup for users
- **Priority**: MEDIUM

## Low Priority - Nice-to-Have Improvements

### 6. Statement-Level API (`stmt.QueryPgx()`)
- **Goal**: Allow `stmt.QueryPgx(ctx, db, dest)` syntax instead of `pgxV5.Query(ctx, stmt, db, dest)`
- **Work**: Add methods to statement types in `internal/jet/statement.go`
- **Trade-off**: Increases code surface area vs convenience
- **Priority**: LOW - current API is functional

### 7. Rows Iterator Support for pgx
- **Goal**: Support the `Rows()` method for pgx (currently only `database/sql`)
- **Work**:
  - Create `RowsPgxV5` type wrapping `pgx.Rows`
  - Implement scanner interface for pgx rows
  - Add to `internal/jet/statement.go`
- **Testing**: Ensure iteration works with all data types
- **Priority**: LOW - useful for advanced iteration patterns

### 8. Batch Operations Support
- **Goal**: Support pgx batch operations (`:batch*` commands from sqlc)
- **Requires**: `pgx.Batch` and `pgx.BatchResults` handling
- **Use cases**: Efficient bulk operations
- **Priority**: LOW - niche feature

### 9. Array Type Mapping in Generator
- **Goal**: Generate native Go types (`[]int32`) instead of `pq.Int32Array` for pgx
- **Status**: Can be handled via model template customization (documented)
- **Trade-off**: Generator refactoring vs user customization
- **Priority**: LOW - user customization is acceptable for now

### 10. Enhanced Error Handling
- **Goal**: Map pgx errors (`pgx.ErrNoRows`, etc.) to Jet equivalents
- **Current**: Mostly works, might need edge case handling
- **Priority**: LOW - error handling appears adequate

## Documentation Tasks

- Add pgx usage examples to README
- Create pgx quick-start guide
- Document differences from `database/sql` usage
- Add pgx section to API documentation

## Testing Strategy

1. **Unit tests**: Core pgx scanning/execution logic
2. **Integration tests**: Full statement lifecycle with pgx
3. **Compatibility tests**: Run subset of postgres tests with pgx
4. **Benchmark tests**: Compare performance vs database/sql

## Notes

- **Generator array types**: Users can customize model templates for pgx-specific types
  - Current generator produces `pq.Int32Array` (database/sql types) rather than `[]int32` (pgx-native)
  - Existing pgx tests already exclude array types, indicating known issues with NULL handling and edge cases
  - **Decision**: Handle via template customization for now; not a blocker for basic functionality
  - Future refactoring could address in generator to emit pgx types directly
- **sqlc reference**: Reviewed sqlc's pgx implementation for best practices
- **API stability**: Current `pgxV5.Query()` API is acceptable; statement-level methods are optional
- **Transaction support**: Requires wrapper until statement methods are implemented
