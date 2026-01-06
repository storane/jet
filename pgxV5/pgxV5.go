package pgxV5

import (
	"context"

	"github.com/go-jet/jet/v2/internal/jet"
	"github.com/go-jet/jet/v2/postgres"
	"github.com/go-jet/jet/v2/qrm"
)

// Query executes a SELECT statement using pgx v5 and maps results into dest.
// Destination can be a pointer to struct or pointer to slice of structs.
func Query(ctx context.Context, statement postgres.Statement, pgx qrm.QueryablePgxV5, dest any) error {
	return jet.QueryWithLogging(ctx, statement, func(query string, args []interface{}) (int64, error) {
		switch statement.Type() {
		case jet.SelectJsonObjStatementType:
			return qrm.QueryJsonObjPgxV5(ctx, pgx, query, args, dest)
		case jet.SelectJsonArrStatementType:
			return qrm.QueryJsonArrPgxV5(ctx, pgx, query, args, dest)
		default:
			return qrm.QueryPgxV5(ctx, pgx, query, args, dest)
		}
	})
}

// Exec executes a statement that doesn't return rows (INSERT, UPDATE, DELETE)
// using pgx v5 and returns the number of rows affected.
func Exec(ctx context.Context, statement postgres.Statement, pgx qrm.ExecutablePgxV5) (rowsAffected int64, err error) {
	return jet.ExecWithLogging(ctx, statement, func(query string, args []interface{}) (int64, error) {
		return qrm.ExecPgxV5(ctx, pgx, query, args)
	})
}
