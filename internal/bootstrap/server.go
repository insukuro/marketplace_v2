package bootstrap

import (
	"context"
	"log"
	"net"
	"net/http"
	"os"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	httpSwagger "github.com/swaggo/http-swagger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type registerGateway func(context.Context, *runtime.ServeMux, string, []grpc.DialOption) error

func serve(parent context.Context, server *grpc.Server, grpcAddr, httpAddr, swaggerFile string, register registerGateway) error {
	listener, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		return err
	}
	defer listener.Close()

	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	gateway := runtime.NewServeMux()
	options := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
	endpoint := grpcAddr
	if strings.HasPrefix(endpoint, ":") {
		endpoint = "localhost" + endpoint
	}
	if err := register(ctx, gateway, endpoint, options); err != nil {
		return err
	}

	if path := os.Getenv("swaggerPath"); path != "" {
		swaggerFile = path
	}
	if _, err := os.Stat(swaggerFile); err != nil {
		return err
	}
	router := chi.NewRouter()
	router.Get("/swagger.json", func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		http.ServeFile(writer, request, swaggerFile)
	})
	router.Get("/docs/*", httpSwagger.Handler(httpSwagger.URL("/swagger.json")))
	router.Mount("/", gateway)

	httpServer := &http.Server{Addr: httpAddr, Handler: router}
	defer httpServer.Close()
	defer server.Stop()
	failures := make(chan error, 2)
	log.Printf("gRPC %s, HTTP %s", grpcAddr, httpAddr)
	go func() { failures <- server.Serve(listener) }()
	go func() { failures <- httpServer.ListenAndServe() }()
	select {
	case <-ctx.Done():
		return nil
	case err := <-failures:
		return err
	}
}
