package e2e

import (
	"testing"

	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

// setupTestDB opens an in-memory SQLite database with a seeded users table,
// closed when the test ends.
//
//declscope:shared // every e2e test that runs SQL stands up its own DB here
func setupTestDB(t *testing.T) *sqlx.DB {
	t.Helper()

	db, err := sqlx.Open("sqlite", ":memory:")
	require.NoError(t, err)

	t.Cleanup(func() { _ = db.Close() })

	_, err = db.Exec(`
		CREATE TABLE users (
			id INTEGER PRIMARY KEY,
			first_name TEXT,
			last_name TEXT,
			email TEXT
		)
	`)
	require.NoError(t, err)

	_, err = db.Exec(`
		INSERT INTO users (id, first_name, last_name, email) VALUES
		(1, 'John', 'Doe', 'john@example.com'),
		(2, 'Jane', 'Smith', 'jane@example.com'),
		(3, 'Bob', 'Wilson', 'bob@example.com')
	`)
	require.NoError(t, err)

	return db
}
