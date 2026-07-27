package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealth(t *testing.T) {

	req := httptest.NewRequest(
		http.MethodGet,
		"/health",
		nil,
	)

	rr := httptest.NewRecorder()

	Health(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 got %d", rr.Code)
	}

	expected := `{"status":"UP"}` + "\n"

	if rr.Body.String() != expected {
		t.Fatalf(
			"unexpected response: %s",
			rr.Body.String(),
		)
	}
}
