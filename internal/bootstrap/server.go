package bootstrap

import (
	"context"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	httpSwagger "github.com/swaggo/http-swagger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const (
	readHeaderTimeout = 5 * time.Second
	shutdownTimeout   = 5 * time.Second
)

type registerGateway func(context.Context, *runtime.ServeMux, string, []grpc.DialOption) error

func newRouter(gateway http.Handler, spec []byte) (http.Handler, error) {
	if path := os.Getenv("swaggerPath"); path != "" {
		var err error
		spec, err = os.ReadFile(path)
		if err != nil {
			return nil, err
		}
	}

	router := http.NewServeMux()
	router.HandleFunc("/{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/docs/", http.StatusFound)
	})
	router.HandleFunc("/docs", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/docs/", http.StatusFound)
	})
	router.HandleFunc("/swagger.json", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(spec)
	})
	router.Handle("/docs/", httpSwagger.Handler(
		httpSwagger.URL("/swagger.json"),
		httpSwagger.Layout(httpSwagger.BaseLayout),
	))
	router.Handle("/", gateway)
	return router, nil
}

func serve(ctx context.Context, server *grpc.Server, grpcAddr, gatewayAddr string, spec []byte, register registerGateway) error {
	listener, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		return err
	}
	defer listener.Close()

	gatewayCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	defer cancel()
	gateway := runtime.NewServeMux()
	options := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
	endpoint := grpcAddr
	if strings.HasPrefix(endpoint, ":") {
		endpoint = "localhost" + endpoint
	}
	if err := register(gatewayCtx, gateway, endpoint, options); err != nil {
		return err
	}
	router, err := newRouter(gateway, spec)
	if err != nil {
		return err
	}
	gatewayServer := &http.Server{Addr: gatewayAddr, Handler: router, ReadHeaderTimeout: readHeaderTimeout}
	log.Printf("gRPC %s, Swagger gRPC-Gateway %s/docs/", grpcAddr, gatewayAddr)
	return runServers(ctx, listener, server, gatewayServer)
}

func runServers(ctx context.Context, listener net.Listener, server *grpc.Server, gatewayServer *http.Server) error {
	failures := make(chan error, 2)
	go runGRPCServer(listener, server, failures)
	go runGatewayServer(gatewayServer, failures)

	var err error
	select {
	case <-ctx.Done():
	case err = <-failures:
	}

	shutdown, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if shutdownErr := gatewayServer.Shutdown(shutdown); shutdownErr != nil {
		gatewayServer.Close()
	}
	stop := context.AfterFunc(shutdown, server.Stop)
	server.GracefulStop()
	stop()
	return err
}

func runGRPCServer(listener net.Listener, server *grpc.Server, failures chan<- error) {
	failures <- server.Serve(listener)
}

func runGatewayServer(gatewayServer *http.Server, failures chan<- error) {
	failures <- gatewayServer.ListenAndServe()
}
