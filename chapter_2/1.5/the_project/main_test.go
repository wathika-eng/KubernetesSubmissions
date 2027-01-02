package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/go-playground/assert/v2"
	"github.com/stretchr/testify/require"
)

func TestRouter(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := router()
	req := httptest.NewRequest("GET", "/", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)

	assert.Equal(t, 200, rec.Code)
}
