package bootstrap

import (
	"context"
	"log"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const (
	readHeaderTimeout = 5 * time.Second
	shutdownTimeout   = 5 * time.Second
)

type registerGateway func(context.Context, *runtime.ServeMux, string, []grpc.DialOption) error

func serve(ctx context.Context, server *grpc.Server, grpcAddr, httpAddr string, spec []byte, register registerGateway) error {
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
	httpServer := &http.Server{Addr: httpAddr, Handler: router, ReadHeaderTimeout: readHeaderTimeout}
	log.Printf("gRPC %s, HTTP %s, Swagger %s/docs/", grpcAddr, httpAddr, httpAddr)
	return runServers(ctx, listener, server, httpServer)
}

func runServers(ctx context.Context, listener net.Listener, server *grpc.Server, httpServer *http.Server) error {
	failures := make(chan error, 2)
	go func() { failures <- server.Serve(listener) }()
	go func() { failures <- httpServer.ListenAndServe() }()

	var err error
	select {
	case <-ctx.Done():
	case err = <-failures:
	}

	shutdown, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if shutdownErr := httpServer.Shutdown(shutdown); shutdownErr != nil {
		httpServer.Close()
	}
	stop := context.AfterFunc(shutdown, server.Stop)
	server.GracefulStop()
	stop()
	return err
}
