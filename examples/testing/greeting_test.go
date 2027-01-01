package testingexample

import (
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-golpher/golpher"
)

func TestGreeting(t *testing.T) {
	app := golpher.New()
	app.GET("/greet", func(req *golpher.Request, res *golpher.Response) error {
		name := req.Query("name")
		if name == "" {
			return res.SetStatus(http.StatusBadRequest).JSON(map[string]string{"error": "name is required"})
		}
		return res.JSON(map[string]string{"message": "Hello, " + name})
	})

	for _, tc := range []struct {
		name       string
		target     string
		wantStatus int
		wantBody   map[string]string
	}{
		{"success", "/greet?name=Gopher", http.StatusOK, map[string]string{"message": "Hello, Gopher"}},
		{"missing_name", "/greet", http.StatusBadRequest, map[string]string{"error": "name is required"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.target, nil)
			rec := httptest.NewRecorder()
			app.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tc.wantStatus)
			}
			var body map[string]string
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if !maps.Equal(body, tc.wantBody) {
				t.Errorf("body = %v, want %v", body, tc.wantBody)
			}
		})
	}
}
