package protocol

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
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

// Bei einem Backend auf anderer Origin liest der Browser nur Header, die in Access-Control-Expose-Headers stehen.
func TestMiddlewareExposesHeaderForCORS(t *testing.T) {
	e := echo.New()
	e.Use(middleware.CORS(), Middleware())
	e.GET("/x", func(c echo.Context) error { return c.NoContent(http.StatusOK) })
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set("Origin", "http://localhost:4301")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if got := rec.Header().Values("Access-Control-Expose-Headers"); !slices.Contains(got, "X-Xiri-Protocol") {
		t.Errorf("Access-Control-Expose-Headers = %q, X-Xiri-Protocol fehlt", got)
	}
}
