package e2e

import (
	json "encoding/json/v2"
	"io"
	"testing"

	"github.com/stretchr/testify/require"
)

// decodeJSON decodes a response body as T, failing the test if it does not
// parse. Decoding uses encoding/json/v2 defaults, so every assertion made
// through this helper also asserts that the response is RFC 7493 JSON: one
// complete value, no duplicate object members, valid UTF-8 throughout.
//
//declscope:shared // most e2e tests read response bodies through it
func decodeJSON[T any](t *testing.T, body io.Reader) T {
	t.Helper()

	var v T
	require.NoError(t, json.UnmarshalRead(body, &v))
	return v
}
