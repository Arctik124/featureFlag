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

func initHandler() *Handler {
	repo := flag.NewMemoryRepository()
	service := flag.NewService(repo)
	return NewHandler(service)
}

func TestHandler_CreateAndGet(t *testing.T) {
	handler := initHandler()

	body := strings.NewReader(`{"key":"new-checkout","enabled":true}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/flags", body)
	rec := httptest.NewRecorder()

	handler.CreateFlag(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)
	assert.Empty(t, rec.Body)
}

func TestHandler_Create_InvalidFlag(t *testing.T) {
	handler := initHandler()

	body := strings.NewReader(`{"key":"","enabled":true}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/flags", body)
	rec := httptest.NewRecorder()

	handler.CreateFlag(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Equal(t, "invalid key\n", rec.Body.String())
}

func TestHandler_Create_DuplicateFlag(t *testing.T) {
	handler := initHandler()

	body := strings.NewReader(`{"key":"new-checkout","enabled":true}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/flags", body)
	rec := httptest.NewRecorder()

	handler.CreateFlag(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)
	assert.Empty(t, rec.Body)

	body = strings.NewReader(`{"key":"new-checkout","enabled":true}`)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/flags", body)
	rec = httptest.NewRecorder()

	handler.CreateFlag(rec, req)

	assert.Equal(t, http.StatusConflict, rec.Code)
	assert.Equal(t, "duplicate flag\n", rec.Body.String())
}

func TestHandler_Get_NotFound(t *testing.T) {
	handler := initHandler()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/flags", nil)
	rec := httptest.NewRecorder()

	handler.GetFlag(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.Equal(t, "flag not found\n", rec.Body.String())
}

func TestHandler_GetFlagList_Empty(t *testing.T) {
	handler := initHandler()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/flags", nil)
	rec := httptest.NewRecorder()

	handler.GetFlagList(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))

	var result []flag.Flag
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&result))
	assert.Empty(t, result)
}

func TestHandler_List_Multiple(t *testing.T) {
	handler := initHandler()

	flag1 := flag.Flag{
		Key:     "new-checkout",
		Enabled: true,
	}
	body := strings.NewReader(`{"key":"new-checkout","enabled":true}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/flags", body)
	rec := httptest.NewRecorder()

	handler.CreateFlag(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)
	assert.Empty(t, rec.Body)

	flag2 := flag.Flag{
		Key:     "new-checkout2",
		Enabled: true,
	}
	body = strings.NewReader(`{"key":"new-checkout2","enabled":true}`)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/flags", body)
	rec = httptest.NewRecorder()

	handler.CreateFlag(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)
	assert.Empty(t, rec.Body)

	req = httptest.NewRequest(http.MethodGet, "/api/v1/flags", nil)
	rec = httptest.NewRecorder()

	handler.GetFlagList(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))

	var result []flag.Flag
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&result))

	assert.Contains(t, result, flag1)
	assert.Contains(t, result, flag2)
}
