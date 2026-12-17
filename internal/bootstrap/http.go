package bootstrap

import (
	"net/http"
	"os"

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
	router := http.NewServeMux()
	router.Handle("/", gateway)
	router.HandleFunc("/{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/docs/", http.StatusFound)
	})
	router.HandleFunc("/docs", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/docs/", http.StatusFound)
	})
	router.HandleFunc("/swagger.json", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(spec)
	})
	router.Handle("/docs/", httpSwagger.Handler(
		httpSwagger.URL("/swagger.json"),
		httpSwagger.Layout(httpSwagger.BaseLayout),
	))
	return router, nil
}
