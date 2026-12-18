package protocol

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
)

func serve(t *testing.T, h echo.HandlerFunc) *httptest.ResponseRecorder {
	t.Helper()
	e := echo.New()
	e.Use(Middleware())
	e.GET("/x", h)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/x", nil))
	return rec
}

func TestMiddlewareSetsHeader(t *testing.T) {
	rec := serve(t, func(c echo.Context) error { return c.JSON(http.StatusOK, []int{1}) })
	if got := rec.Header().Get("X-Xiri-Protocol"); got != "1" {
		t.Errorf("X-Xiri-Protocol = %q, want 1", got)
	}
	if rec.Body.String() != "[1]\n" {
		t.Errorf("Body verändert: %q", rec.Body.String())
	}
}

func TestMiddlewareOnError(t *testing.T) {
	rec := serve(t, func(c echo.Context) error { return echo.NewHTTPError(http.StatusBadRequest) })
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("Status = %d", rec.Code)
	}
	if got := rec.Header().Get("X-Xiri-Protocol"); got != "1" {
		t.Errorf("X-Xiri-Protocol bei Fehler = %q, want 1", got)
	}
}
