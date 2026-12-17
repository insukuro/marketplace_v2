package bootstrap

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	httpSwagger "github.com/swaggo/http-swagger"
	"golang.org/x/sync/errgroup"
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

func serve(ctx context.Context, server *grpc.Server, grpcAddr, gatewayAddr string, spec []byte, register registerGateway, componentErr <-chan error) error {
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
	return runServers(ctx, listener, server, gatewayServer, componentErr)
}

func runServers(ctx context.Context, listener net.Listener, server *grpc.Server, gatewayServer *http.Server, componentErr <-chan error) error {
	group, groupCtx := errgroup.WithContext(ctx)
	group.Go(func() error {
		err := server.Serve(listener)
		if errors.Is(err, grpc.ErrServerStopped) {
			return nil
		}
		return err
	})
	group.Go(func() error {
		err := gatewayServer.ListenAndServe()
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	})

	wait := make(chan error, 1)
	go func() {
		wait <- group.Wait()
	}()

	var result error
	waitCompleted := false
	select {
	case <-ctx.Done():
	case <-groupCtx.Done():
	case result = <-wait:
		waitCompleted = true
	case err := <-componentErr:
		if err != nil {
			result = err
		}
	}

	shutdown, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if shutdownErr := gatewayServer.Shutdown(shutdown); shutdownErr != nil {
		gatewayServer.Close()
	}
	stop := context.AfterFunc(shutdown, server.Stop)
	server.GracefulStop()
	stop()
	if !waitCompleted {
		waitErr := <-wait
		if result == nil {
			result = waitErr
		}
	}
	return result
}
