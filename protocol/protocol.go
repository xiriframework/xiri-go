// Package protocol nennt die Version des JSON-Formats, das xiri-go ausgibt und xiri-ng rendert.
//
// Die Version steigt nur bei einem Breaking Change am JSON (Feld entfernt oder umbenannt, Bedeutung
// geändert); neue optionale Felder und neue Komponententypen erhöhen sie nicht. xiri-ng führt dieselbe
// Zahl als XIRI_PROTOCOL_VERSION und warnt im Dev-Modus, wenn der Header abweicht.
//
//	e.Use(protocol.Middleware())
package protocol

import (
	"strconv"

	"github.com/labstack/echo/v4"
)

// Version ist die aktuelle Protokollversion.
const Version = 1

// Header ist der Response-Header, über den das Backend seine Protokollversion meldet.
const Header = "X-Xiri-Protocol"

// Middleware setzt den Header auf jede Antwort, auch auf Fehlerantworten. Sie gibt ihn außerdem per
// Access-Control-Expose-Headers frei, damit der Browser ihn bei einem Backend auf anderer Origin lesen darf.
// Wer in Echos CORS-Middleware eigene ExposeHeaders setzt, muss Header dort aufnehmen: die CORS-Middleware
// überschreibt den Eintrag, wenn sie nach dieser läuft.
func Middleware() echo.MiddlewareFunc {
	value := strconv.Itoa(Version)
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			h := c.Response().Header()
			h.Set(Header, value)
			h.Add(echo.HeaderAccessControlExposeHeaders, Header)
			return next(c)
		}
	}
}
