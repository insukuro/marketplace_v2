package bootstrap

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/jackc/pgx/v5"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/insukuro/marketplace_v2/internal/models"
	"github.com/insukuro/marketplace_v2/internal/pb/swagger"
)

func TestHTTPRoutes(t *testing.T) {
	t.Setenv("swaggerPath", "")
	router, err := newRouter(http.NotFoundHandler(), swagger.Orders)
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{
		"/docs/index.html": "BaseLayout",
		"/swagger.json":    `"/orders"`,
		"/health":          `"ok"`,
	} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), want) {
			t.Errorf("GET %s: %d, expected %q", path, w.Code, want)
		}
	}
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	if w.Code != http.StatusFound || w.Header().Get("Location") != "/docs/index.html" {
		t.Errorf("redirect: %v", w.Result())
	}
}

func TestSeparateSwaggerSpecs(t *testing.T) {
	t.Setenv("swaggerPath", "")
	for prefix, spec := range map[string][]byte{"/orders": swagger.Orders, "/inventory/": swagger.Inventory} {
		router, err := newRouter(http.NotFoundHandler(), spec)
		if err != nil {
			t.Fatal(err)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/swagger.json", nil))
		var doc struct{ Paths map[string]json.RawMessage }
		if err := json.Unmarshal(w.Body.Bytes(), &doc); err != nil || len(doc.Paths) == 0 {
			t.Fatalf("spec %s: %v", prefix, err)
		}
		for path := range doc.Paths {
			if !strings.HasPrefix(path, prefix) {
				t.Errorf("unexpected path %s in %s", path, prefix)
			}
		}
	}
}

func TestHTTPErrorStatus(t *testing.T) {
	for _, tc := range []struct {
		err  error
		code int
	}{
		{models.ValidationError("itemId"), http.StatusBadRequest},
		{pgx.ErrNoRows, http.StatusNotFound},
		{models.ErrNotEnoughStock, http.StatusConflict},
		{models.ErrReservationConflict, http.StatusConflict},
		{status.Error(codes.Unavailable, "Inventory"), http.StatusServiceUnavailable},
		{errors.New("database failure"), http.StatusInternalServerError},
	} {
		got := runtime.HTTPStatusFromCode(status.Code(rpcError(tc.err)))
		if got != tc.code {
			t.Errorf("%v: HTTP %d, want %d", tc.err, got, tc.code)
		}
	}
}
