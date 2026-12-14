package e2e

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/mpyw/sql-http-proxy/internal/config"
)

// loadConfig parses the YAML config file a test sits beside.
//
//declscope:shared // every e2e test loads its own YAML config here
func loadConfig(t *testing.T, name string) config.Config {
	t.Helper()

	cfg, err := config.ParseFile(name)
	require.NoError(t, err)
	return cfg
}
