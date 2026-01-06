package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"testing"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/go-jet/jet/v2/qrm"
	"github.com/go-jet/jet/v2/stmtcache"
	"github.com/go-jet/jet/v2/tests/dbconfig"
	"github.com/go-jet/jet/v2/tests/internal/utils/repo"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	_ "github.com/lib/pq"
	"github.com/pkg/profile"
	"github.com/stretchr/testify/require"
)

var ctx = context.Background()

var db *stmtcache.DB
var testRoot string

var source string
var withStatementCaching bool

const CockroachDB = "COCKROACH_DB"

func init() {
	source = os.Getenv("PG_SOURCE")
	withStatementCaching = os.Getenv("JET_TESTS_WITH_STMT_CACHE") == "true"
	testRoot = repo.GetTestsDirPath()
}

func sourceIsCockroachDB() bool {
	return source == CockroachDB
}

func skipForCockroachDB(t *testing.T) {
	if sourceIsCockroachDB() {
		t.SkipNow()
	}
}

func TestMain(m *testing.M) {
	defer profile.Start().Stop()

	qrm.GlobalConfig.StrictScan = true

	// Open database/sql connection that stays open for both test runs
	sqlDB, err := sql.Open("postgres", getConnectionString())
	if err != nil {
		fmt.Println(err.Error())
		panic("Failed to connect to test db")
	}
	db = stmtcache.New(sqlDB).SetCaching(withStatementCaching)
	defer func(db *stmtcache.DB) {
		err := db.Close()
		if err != nil {
			fmt.Printf("ERROR: Failed to close db connection, %v", err)
		}
	}(db)

	// Run with database/sql driver
	fmt.Printf("\nRunning postgres tests for driver: database/sql, caching enabled: %t \n", withStatementCaching)
	testDB = NewSqlTestDB(db)

	for i := 0; i < runCount(withStatementCaching); i++ {
		ret := m.Run()
		if ret != 0 {
			fmt.Printf("\nFAIL: Running postgres tests failed for driver: database/sql, caching enabled: %t \n", withStatementCaching)
			os.Exit(ret)
		}
	}

	// Run with pgx v5 driver (native, not through database/sql)
	if os.Getenv("JET_TESTS_SKIP_PGX") != "true" {
		fmt.Printf("\nRunning postgres tests for driver: pgx/v5 (native) \n")

		config, err := pgxpool.ParseConfig(getConnectionString())
		if err != nil {
			fmt.Println(err.Error())
			panic("Failed to parse pgx connection string")
		}

		// Register custom types after connection is established
		config.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
			// Load custom types from the database (like enums)
			dataTypeNames := []string{
				"dvds.mpaa_rating",
				"test_sample.mood",
				"tsvector", // full text search
			}

			for _, typeName := range dataTypeNames {
				dataType, err := conn.LoadType(ctx, typeName)
				if err != nil {
					// Type might not exist in all test databases, skip if not found
					continue
				}
				conn.TypeMap().RegisterType(dataType)
			}
			return nil
		}

		pool, err := pgxpool.NewWithConfig(ctx, config)
		if err != nil {
			fmt.Println(err.Error())
			panic("Failed to connect to test db with pgx")
		}
		defer pool.Close()

		// Set global testDB to pgx pool
		testDB = NewPgxPoolTestDB(pool)

		ret := m.Run()
		if ret != 0 {
			fmt.Printf("\nFAIL: Running postgres tests failed for driver: pgx/v5 (native) \n")
			os.Exit(ret)
		}
	}
}

func runCount(stmtCaching bool) int {
	if stmtCaching {
		return 2
	}

	return 1
}

func getConnectionString() string {
	if sourceIsCockroachDB() {
		return dbconfig.CockroachConnectString
	}

	return dbconfig.PostgresConnectString
}

func allowUnusedColumns(f func()) {
	defer func() {
		qrm.GlobalConfig.StrictScan = true
	}()

	qrm.GlobalConfig.StrictScan = false

	f()
}

func useJsonUnmarshalFunc(unmarshalJson func(data []byte, v any) error, f func()) {
	defer func() {
		qrm.GlobalConfig.JsonUnmarshalFunc = json.Unmarshal
	}()

	qrm.GlobalConfig.JsonUnmarshalFunc = unmarshalJson

	f()
}

var loggedSQL string
var loggedSQLArgs []interface{}
var loggedDebugSQL string

var queryInfo postgres.QueryInfo
var callerFile string
var callerLine int
var callerFunction string

func init() {
	postgres.SetLogger(func(ctx context.Context, statement postgres.PrintableStatement) {
		loggedSQL, loggedSQLArgs = statement.Sql()
		loggedDebugSQL = statement.DebugSql()
	})

	postgres.SetQueryLogger(func(ctx context.Context, info postgres.QueryInfo) {
		queryInfo = info
		callerFile, callerLine, callerFunction = info.Caller()
	})
}

func requireLogged(t require.TestingT, statement postgres.Statement) {
	if _, ok := t.(*testing.B); ok {
		return // skip assert for benchmarks
	}

	query, args := statement.Sql()
	require.Equal(t, loggedSQL, query)
	require.Equal(t, loggedSQLArgs, args)
	require.Equal(t, loggedDebugSQL, statement.DebugSql())
}

func requireQueryLogged(t require.TestingT, statement postgres.Statement, rowsProcessed int64) {
	if _, ok := t.(*testing.B); ok {
		return // skip assert for benchmarks
	}

	query, args := statement.Sql()
	queryLogged, argsLogged := queryInfo.Statement.Sql()

	require.Equal(t, query, queryLogged)
	require.Equal(t, args, argsLogged)
	require.Equal(t, queryInfo.RowsProcessed, rowsProcessed)

	pc, file, _, _ := runtime.Caller(1)
	funcDetails := runtime.FuncForPC(pc)
	require.Equal(t, file, callerFile)
	require.NotEmpty(t, callerLine)
	require.Equal(t, funcDetails.Name(), callerFunction)
}

func skipForPgxDriver(t *testing.T) {
	if isPgxDriver() {
		t.SkipNow()
	}
}

func isPgxDriver() bool {
	if testDB == nil {
		return false
	}
	switch testDB.(type) {
	case *PgxConnTestDB, *PgxPoolTestDB:
		return true
	}
	return false
}
