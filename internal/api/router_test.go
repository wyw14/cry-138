package api_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/wyw14/cry-138/internal/api"
	"github.com/wyw14/cry-138/internal/service"
)

func TestHealthAndControlRoutes(t *testing.T) {
	runtime, err := service.NewRuntime(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	handler := api.NewServer(runtime).Handler()
	for _, path := range []string{"/healthz", "/api/operations", "/api/equipment", "/api/interlocks", "/api/incidents"} {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Fatalf("%s returned %d: %s", path, response.Code, response.Body.String())
		}
		var payload any
		if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
			t.Fatalf("%s returned invalid JSON: %v", path, err)
		}
	}
}

func TestCreateCampaignOperation(t *testing.T) {
	runtime, err := service.NewRuntime(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/operations", strings.NewReader(`{"Kind":"start","SkidID":"skid-1"}`))
	response := httptest.NewRecorder()
	api.NewServer(runtime).Handler().ServeHTTP(response, request)
	if response.Code != http.StatusAccepted {
		t.Fatalf("unexpected response %d: %s", response.Code, response.Body.String())
	}
}
