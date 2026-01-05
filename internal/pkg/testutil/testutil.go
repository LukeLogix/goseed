package testutil

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func init() {
	// Set Gin to test mode
	gin.SetMode(gin.TestMode)
}

// TestRouter creates a new Gin router for testing
func TestRouter() *gin.Engine {
	return gin.New()
}

// PerformRequest performs an HTTP request and returns the response recorder
func PerformRequest(r http.Handler, method, path string, body interface{}, headers map[string]string) *httptest.ResponseRecorder {
	var reqBody *bytes.Buffer
	if body != nil {
		jsonBytes, _ := json.Marshal(body)
		reqBody = bytes.NewBuffer(jsonBytes)
	} else {
		reqBody = bytes.NewBuffer(nil)
	}

	req := httptest.NewRequest(method, path, reqBody)
	req.Header.Set("Content-Type", "application/json")

	for key, value := range headers {
		req.Header.Set(key, value)
	}

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// GET performs a GET request
func GET(r http.Handler, path string, headers map[string]string) *httptest.ResponseRecorder {
	return PerformRequest(r, http.MethodGet, path, nil, headers)
}

// POST performs a POST request
func POST(r http.Handler, path string, body interface{}, headers map[string]string) *httptest.ResponseRecorder {
	return PerformRequest(r, http.MethodPost, path, body, headers)
}

// PUT performs a PUT request
func PUT(r http.Handler, path string, body interface{}, headers map[string]string) *httptest.ResponseRecorder {
	return PerformRequest(r, http.MethodPut, path, body, headers)
}

// DELETE performs a DELETE request
func DELETE(r http.Handler, path string, headers map[string]string) *httptest.ResponseRecorder {
	return PerformRequest(r, http.MethodDelete, path, nil, headers)
}

// ParseResponse parses the response body into the given struct
func ParseResponse(t *testing.T, w *httptest.ResponseRecorder, v interface{}) {
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), v))
}

// AssertStatus asserts the response status code
func AssertStatus(t *testing.T, w *httptest.ResponseRecorder, expected int) {
	require.Equal(t, expected, w.Code, "unexpected status code: %d, body: %s", w.Code, w.Body.String())
}

// AssertJSON asserts the response is valid JSON and parses it
func AssertJSON(t *testing.T, w *httptest.ResponseRecorder, v interface{}) {
	require.Equal(t, "application/json; charset=utf-8", w.Header().Get("Content-Type"))
	ParseResponse(t, w, v)
}

// WithAuthHeader adds an authorization header to the headers map
func WithAuthHeader(token string) map[string]string {
	return map[string]string{
		"Authorization": "Bearer " + token,
	}
}

// MergeHeaders merges multiple header maps
func MergeHeaders(headerMaps ...map[string]string) map[string]string {
	result := make(map[string]string)
	for _, headers := range headerMaps {
		for k, v := range headers {
			result[k] = v
		}
	}
	return result
}
