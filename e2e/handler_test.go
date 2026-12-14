package e2e

import (
	"net/http"
	"testing"

	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/require"

	"github.com/mpyw/sql-http-proxy/internal/config"
	"github.com/mpyw/sql-http-proxy/internal/server"
)

// createHandler builds the handler for the config's first query.
//
//declscope:shared // the query, mock and transform e2e tests serve through it
func createHandler(t *testing.T, db *sqlx.DB, cfg config.Config) http.Handler {
	t.Helper()

	require.NotEmpty(t, cfg.Queries)

	handler, err := server.NewQueryHandler(db, cfg.Queries[0])
	require.NoError(t, err)
	return handler
}

// createMutationHandler builds the handler for the config's first mutation.
//
//declscope:shared // the mutation and content-type e2e tests serve through it
func createMutationHandler(t *testing.T, db *sqlx.DB, cfg config.Config) http.Handler {
	t.Helper()

	require.NotEmpty(t, cfg.Mutations)

	handler, err := server.NewMutationHandler(db, cfg.Mutations[0])
	require.NoError(t, err)
	return handler
}
