package postgres

import (
	"context"

	"github.com/go-jet/jet/v2/pgxV5"
	"github.com/go-jet/jet/v2/postgres"
	"github.com/go-jet/jet/v2/qrm"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TestDB provides a unified interface for running Jet queries against either
// database/sql or pgx v5 native connections. This enables running the same
// test logic against both drivers.
type TestDB interface {
	// Query executes a SELECT statement and scans results into dest
	Query(ctx context.Context, stmt postgres.Statement, dest any) error

	// Exec executes a statement that doesn't return rows (INSERT, UPDATE, DELETE)
	Exec(ctx context.Context, stmt postgres.Statement) (rowsAffected int64, err error)

	// Name returns a descriptive name for the driver (for test output)
	Name() string
}

// SqlTestDB wraps a database/sql connection for use with TestDB interface
type SqlTestDB struct {
	db   qrm.DB
	name string
}

// NewSqlTestDB creates a TestDB from a database/sql connection
func NewSqlTestDB(db qrm.DB) *SqlTestDB {
	return &SqlTestDB{db: db, name: "database/sql"}
}

func (s *SqlTestDB) Query(ctx context.Context, stmt postgres.Statement, dest any) error {
	return stmt.QueryContext(ctx, s.db, dest)
}

func (s *SqlTestDB) Exec(ctx context.Context, stmt postgres.Statement) (int64, error) {
	result, err := stmt.ExecContext(ctx, s.db)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

func (s *SqlTestDB) Name() string {
	return s.name
}

// PgxConnTestDB wraps a pgx v5 connection for use with TestDB interface
type PgxConnTestDB struct {
	conn *pgx.Conn
}

// NewPgxConnTestDB creates a TestDB from a pgx v5 Conn
func NewPgxConnTestDB(conn *pgx.Conn) *PgxConnTestDB {
	return &PgxConnTestDB{conn: conn}
}

func (p *PgxConnTestDB) Query(ctx context.Context, stmt postgres.Statement, dest any) error {
	return pgxV5.Query(ctx, stmt, p.conn, dest)
}

func (p *PgxConnTestDB) Exec(ctx context.Context, stmt postgres.Statement) (int64, error) {
	return pgxV5.Exec(ctx, stmt, p.conn)
}

func (p *PgxConnTestDB) Name() string {
	return "pgx/v5 (Conn)"
}

// PgxPoolTestDB wraps a pgx v5 pool for use with TestDB interface
type PgxPoolTestDB struct {
	pool *pgxpool.Pool
}

// NewPgxPoolTestDB creates a TestDB from a pgx v5 Pool
func NewPgxPoolTestDB(pool *pgxpool.Pool) *PgxPoolTestDB {
	return &PgxPoolTestDB{pool: pool}
}

func (p *PgxPoolTestDB) Query(ctx context.Context, stmt postgres.Statement, dest any) error {
	return pgxV5.Query(ctx, stmt, p.pool, dest)
}

func (p *PgxPoolTestDB) Exec(ctx context.Context, stmt postgres.Statement) (int64, error) {
	return pgxV5.Exec(ctx, stmt, p.pool)
}

func (p *PgxPoolTestDB) Name() string {
	return "pgx/v5 (Pool)"
}

// PgxTxTestDB wraps a pgx v5 transaction for use with TestDB interface
type PgxTxTestDB struct {
	tx pgx.Tx
}

// NewPgxTxTestDB creates a TestDB from a pgx v5 Tx
func NewPgxTxTestDB(tx pgx.Tx) *PgxTxTestDB {
	return &PgxTxTestDB{tx: tx}
}

func (p *PgxTxTestDB) Query(ctx context.Context, stmt postgres.Statement, dest any) error {
	return pgxV5.Query(ctx, stmt, p.tx, dest)
}

func (p *PgxTxTestDB) Exec(ctx context.Context, stmt postgres.Statement) (int64, error) {
	return pgxV5.Exec(ctx, stmt, p.tx)
}

func (p *PgxTxTestDB) Name() string {
	return "pgx/v5 (Tx)"
}

// testDB is the global query executor used by tests.
// It is set by TestMain and can be either database/sql or pgx.
var testDB TestDB

// usePgxDriver returns true if the current test run is using pgx driver
func usePgxDriver() bool {
	if testDB == nil {
		return false
	}
	switch testDB.(type) {
	case *PgxConnTestDB, *PgxPoolTestDB, *PgxTxTestDB:
		return true
	}
	return false
}

// query executes a SELECT statement using the current testDB driver.
// This should be used instead of stmt.Query(db, dest) for dual-driver tests.
func query(stmt postgres.Statement, dest any) error {
	return testDB.Query(context.Background(), stmt, dest)
}

// queryContext executes a SELECT statement with context using the current testDB driver.
func queryContext(ctx context.Context, stmt postgres.Statement, dest any) error {
	return testDB.Query(ctx, stmt, dest)
}

// execute executes a statement (INSERT, UPDATE, DELETE) using the current testDB driver.
func execute(stmt postgres.Statement) (int64, error) {
	return testDB.Exec(context.Background(), stmt)
}

// executeContext executes a statement with context using the current testDB driver.
func executeContext(ctx context.Context, stmt postgres.Statement) (int64, error) {
	return testDB.Exec(ctx, stmt)
}




