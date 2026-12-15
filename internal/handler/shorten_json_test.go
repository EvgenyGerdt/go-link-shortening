package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/EvgenyGerdt/go-link-shortening.git/internal/model"
	"github.com/gin-gonic/gin"
)

func TestShortenURLJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name            string
		body            string
		serviceID       string
		serviceErr      error
		expectedStatus  int
		expectedResult  string
		expectedURL     string
		wantServiceCall bool
	}{
		{
			name:           "invalid JSON",
			body:           `{"url":`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "invalid URL",
			body:           `{"url":"%"}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "URL without scheme",
			body:           `{"url":"example.com/path"}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "unsupported URL scheme",
			body:           `{"url":"ftp://example.com"}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "URL without hostname",
			body:           `{"url":"https:///path"}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:            "service error",
			body:            `{"url":"https://example.com"}`,
			serviceErr:      errors.New("service error"),
			expectedStatus:  http.StatusBadRequest,
			expectedURL:     "https://example.com",
			wantServiceCall: true,
		},
		{
			name:            "successful shortening",
			body:            `{"url":"https://example.com/path"}`,
			serviceID:       "abc123",
			expectedStatus:  http.StatusCreated,
			expectedResult:  "http://localhost:8080/abc123",
			expectedURL:     "https://example.com/path",
			wantServiceCall: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			serviceCalled := false
			var actualURL string

			mock := &mockURLService{
				shortenURL: func(url string) (string, error) {
					serviceCalled = true
					actualURL = url

					return tt.serviceID, tt.serviceErr
				},
			}

			h := &Handler{
				service: mock,
				baseURL: "http://localhost:8080",
			}

			router := gin.New()
			router.POST("/", h.ShortenURLJSON)

			req := httptest.NewRequest(
				http.MethodPost,
				"/",
				strings.NewReader(tt.body),
			)
			req.Header.Set("Content-Type", "application/json")

			recorder := httptest.NewRecorder()

			router.ServeHTTP(recorder, req)

			if recorder.Code != tt.expectedStatus {
				t.Errorf(
					"expected status %d, got %d",
					tt.expectedStatus,
					recorder.Code,
				)
			}

			if serviceCalled != tt.wantServiceCall {
				t.Errorf(
					"expected service called: %v, got: %v",
					tt.wantServiceCall,
					serviceCalled,
				)
			}

			if tt.wantServiceCall && actualURL != tt.expectedURL {
				t.Errorf(
					"expected URL %q, got %q",
					tt.expectedURL,
					actualURL,
				)
			}

			if tt.expectedStatus == http.StatusCreated {
				var response model.ShortenResponse

				if err := recorder.Result().Body.Close(); err != nil {
					t.Fatal(err)
				}

				if err := json.Unmarshal(
					recorder.Body.Bytes(),
					&response,
				); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}

				if response.Result != tt.expectedResult {
					t.Errorf(
						"expected result %q, got %q",
						tt.expectedResult,
						response.Result,
					)
				}

				if contentType := recorder.Header().Get("Content-Type"); contentType != "application/json; charset=utf-8" {
					t.Errorf(
						"expected Content-Type application/json; charset=utf-8, got %q",
						contentType,
					)
				}
			}
		})
	}
}
