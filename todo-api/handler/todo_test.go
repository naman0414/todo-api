package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"todo-api/middleware"
)

// Helper to inject authenticated user ID into request context for tests
// func withAuthContext(req *http.Request, userID int64) *http.Request {
// 	ctx := context.WithValue(req.Context(), middleware.UserIDContextKey, userID)
// 	return req.WithContext(ctx)
// }
func withAuthContext(req *http.Request, userID int64) *http.Request {
	return req.WithContext(middleware.WithUserID(req.Context(), userID))
}

func TestCreateTodo_ValidationErrors(t *testing.T) {
	h := NewTodoHandler(nil)

	testCases := []struct {
		name           string
		requestBody    string
		expectedStatus int
		expectedError  string
	}{
		{
			name:           "Empty Body",
			requestBody:    "",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "request body cannot be empty",
		},
		{
			name:           "Malformed JSON",
			requestBody:    `{invalid json}`,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "invalid JSON payload",
		},
		{
			name:           "Empty Title",
			requestBody:    `{"title": "   ", "description": "some desc"}`,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "title is required and cannot be empty",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/todos", bytes.NewBufferString(tc.requestBody))
			req.Header.Set("Content-Type", "application/json")
			req = withAuthContext(req, 1) // Inject mock user ID 1

			rr := httptest.NewRecorder()
			h.Create(rr, req)

			if rr.Code != tc.expectedStatus {
				t.Fatalf("expected status code %d, got %d", tc.expectedStatus, rr.Code)
			}

			contentType := rr.Header().Get("Content-Type")
			if contentType != "application/json" {
				t.Errorf("expected Content-Type application/json, got %s", contentType)
			}

			var res map[string]string
			if err := json.NewDecoder(rr.Body).Decode(&res); err != nil {
				t.Fatalf("failed to decode response body: %v", err)
			}

			if res["error"] == "" {
				t.Errorf("expected error message in response body, got empty")
			}
		})
	}
}

func TestGetByID_InvalidID(t *testing.T) {
	h := NewTodoHandler(nil)

	testCases := []struct {
		name      string
		pathParam string
	}{
		{name: "Non-numeric ID", pathParam: "abc"},
		{name: "Negative ID", pathParam: "-5"},
		{name: "Zero ID", pathParam: "0"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/todos/"+tc.pathParam, nil)
			req.SetPathValue("id", tc.pathParam)
			req = withAuthContext(req, 1) // Inject mock user ID 1

			rr := httptest.NewRecorder()
			h.GetByID(rr, req)

			if rr.Code != http.StatusBadRequest {
				t.Errorf("expected status 400 Bad Request, got %d", rr.Code)
			}
		})
	}
}