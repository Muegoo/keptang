package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthzReturnsOK(t *testing.T) {
	router := NewRouter(Deps{})

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d ต้องการ %d", rec.Code, http.StatusOK)
	}
}

func TestUnknownPathReturns404(t *testing.T) {
	router := NewRouter(Deps{})

	req := httptest.NewRequest(http.MethodGet, "/ไม่มีเส้นทางนี้", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d ต้องการ %d", rec.Code, http.StatusNotFound)
	}
}
