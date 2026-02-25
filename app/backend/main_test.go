package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGetSpecs(t *testing.T) {
	tests := []struct {
		name           string
		appColor       string
		appVersion     string
		expectedStatus int
		expectedBody   string
	}{
		{
			name:           "Success - Environment variables set",
			appColor:       "blue",
			appVersion:     "2.0.0",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Error - Missing APP_COLOR",
			appColor:       "",
			appVersion:     "2.0.0",
			expectedStatus: http.StatusInternalServerError,
			expectedBody:   "Environment variables APP_COLOR and APP_VERSION must be set",
		},
		{
			name:           "Error - Missing APP_VERSION",
			appColor:       "blue",
			appVersion:     "",
			expectedStatus: http.StatusInternalServerError,
			expectedBody:   "Environment variables APP_COLOR and APP_VERSION must be set",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("APP_COLOR", tt.appColor)
			t.Setenv("APP_VERSION", tt.appVersion)

			req, err := http.NewRequest("GET", "/specs", nil)
			if err != nil {
				t.Fatal(err)
			}

			rr := httptest.NewRecorder()
			handler := http.HandlerFunc(GetSpecs)

			handler.ServeHTTP(rr, req)

			if status := rr.Code; status != tt.expectedStatus {
				t.Errorf("handler returned wrong status code: got %v want %v",
					status, tt.expectedStatus)
			}

			if tt.expectedStatus == http.StatusOK {
				expectedHeaders := map[string]string{
					"Access-Control-Allow-Origin": "*",
					"Content-Type":                "application/json",
				}
				for key, value := range expectedHeaders {
					if got := rr.Header().Get(key); got != value {
						t.Errorf("handler returned wrong header %s: got %v want %v", key, got, value)
					}
				}

				var specs Specs
				if err := json.NewDecoder(rr.Body).Decode(&specs); err != nil {
					t.Fatalf("could not decode response: %v", err)
				}

				if specs.Color != tt.appColor {
					t.Errorf("handler returned unexpected color: got %v want %v", specs.Color, tt.appColor)
				}
				if specs.Version != tt.appVersion {
					t.Errorf("handler returned unexpected version: got %v want %v", specs.Version, tt.appVersion)
				}
			} else {
				if !strings.Contains(rr.Body.String(), tt.expectedBody) {
					t.Errorf("handler returned unexpected body: got %v want %v",
						rr.Body.String(), tt.expectedBody)
				}
			}
		})
	}
}
