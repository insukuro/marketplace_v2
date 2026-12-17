package bootstrap

import (
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	httpSwagger "github.com/swaggo/http-swagger"
)

func newRouter(gateway http.Handler, spec []byte) (http.Handler, error) {
	if path := os.Getenv("swaggerPath"); path != "" {
		var err error
		spec, err = os.ReadFile(path)
		if err != nil {
			return nil, err
		}
	}
	router := chi.NewRouter()
	redirect := http.RedirectHandler("/docs/index.html", http.StatusFound)
	router.Get("/", redirect.ServeHTTP)
	router.Get("/docs", redirect.ServeHTTP)
	router.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})
	router.Get("/swagger.json", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(spec)
	})
	router.Get("/docs/*", httpSwagger.Handler(
		httpSwagger.URL("/swagger.json"),
		httpSwagger.Layout(httpSwagger.BaseLayout),
	))
	router.Mount("/", gateway)
	return router, nil
}
