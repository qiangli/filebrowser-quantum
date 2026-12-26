package web

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gtsteffaniak/filebrowser/backend/pkg/settings"
)

func TestSwaggerRouteReturns404(t *testing.T) {
	origBase := settings.Config.Http.BaseURL
	settings.Config.Http.BaseURL = "/"
	t.Cleanup(func() { settings.Config.Http.BaseURL = origBase })

	mux := http.NewServeMux()
	api := http.NewServeMux()
	publicRoutes := http.NewServeMux()
	publicApi := http.NewServeMux()
	configureHTTPRouter(mux, api, publicRoutes, publicApi)

	for _, path := range []string{"/swagger/", "/swagger/index.html", "/swagger/doc.json"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Errorf("GET %s = %d; want 404", path, rec.Code)
		}
	}
}
