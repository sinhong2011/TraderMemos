package api_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCrowdIsOffWithoutAKey(t *testing.T) {
	s := testServer(t)
	tok := registerAndLogin(t, s, "crowd@example.com")

	rec := do(s, http.MethodGet, "/api/v1/crowd?symbol=AAPL&instrument_type=stock", "", tok)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.JSONEq(t, `{"configured":false,"days":[],"message":""}`, rec.Body.String())

	require.Equal(t, http.StatusBadRequest, do(s, http.MethodGet, "/api/v1/crowd", "", tok).Code)
	require.Equal(t, http.StatusUnauthorized, do(s, http.MethodGet, "/api/v1/crowd?symbol=AAPL", "", "").Code)
}
