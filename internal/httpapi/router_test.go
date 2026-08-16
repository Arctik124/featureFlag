package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/arctik12/featureflags/internal/flag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func initRouter() http.Handler {
	return NewRouter(initHandler())
}

func TestRouter_CreateAndGet(t *testing.T) {
	router := initRouter()

	dummyFlag := flag.Flag{
		Key:     "new-checkout",
		Enabled: true,
	}
	body := strings.NewReader(`{"key":"new-checkout","enabled":true}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/flags", body)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)
	assert.Empty(t, rec.Body)

	req = httptest.NewRequest(http.MethodGet, "/api/v1/flags/new-checkout", nil)
	rec = httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var actual flag.Flag
	err := json.Unmarshal(rec.Body.Bytes(), &actual)
	require.NoError(t, err)
	assert.Equal(t, actual, dummyFlag)
}

func TestRouter_GetFlag(t *testing.T) {
	router := initRouter()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/flags/missing", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestRouter_GetList(t *testing.T) {
	router := initRouter()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/flags", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "[]", rec.Body.String())
}
