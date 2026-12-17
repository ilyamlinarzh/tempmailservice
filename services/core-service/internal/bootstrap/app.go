package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	httpSwagger "github.com/swaggo/http-swagger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/proto"

	"temp-mail/core-service/internal/config"
	grpcserver "temp-mail/core-service/internal/grpc"
	"temp-mail/core-service/internal/kafka"
	mailboxv1 "temp-mail/shared/mailbox/v1"
)

func AppRun(api *grpcserver.MailboxServer, consumer *kafka.Consumer, cfg config.Config) error {
	stopCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	grpcListener, err := net.Listen("tcp", cfg.GRPCAddr)
	if err != nil {
		return fmt.Errorf("listen gRPC: %w", err)
	}
	grpcServer := grpcserver.NewServer(api, api.AuthInterceptor())

	grpcErrors := make(chan error, 1)
	go func() {
		slog.Info("gRPC server listening", "addr", cfg.GRPCAddr)
		if err := grpcServer.Serve(grpcListener); err != nil {
			grpcErrors <- fmt.Errorf("gRPC server: %w", err)
		}
	}()

	httpServer, err := newGatewayServer(cfg)
	if err != nil {
		grpcServer.Stop()
		return err
	}

	consumerCtx, cancelConsumer := context.WithCancel(context.Background())
	consumerDone := make(chan error, 1)
	go func() { consumerDone <- consumer.Run(consumerCtx) }()

	httpErrors := make(chan error, 1)
	go func() {
		slog.Info("gRPC-Gateway listening", "addr", cfg.HTTPAddr)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			httpErrors <- fmt.Errorf("gateway server: %w", err)
		}
	}()

	var runErr error
	consumerExited := false
	select {
	case <-stopCtx.Done():
		slog.Info("shutting down core-service")
	case err := <-grpcErrors:
		runErr = err
	case err := <-httpErrors:
		runErr = err
	case err := <-consumerDone:
		consumerExited = true
		if err != nil {
			runErr = fmt.Errorf("Kafka consumer: %w", err)
		}
	}

	cancelConsumer()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		runErr = errors.Join(runErr, err)
	}

	grpcStopped := make(chan struct{})
	go func() { grpcServer.GracefulStop(); close(grpcStopped) }()
	select {
	case <-grpcStopped:
	case <-shutdownCtx.Done():
		grpcServer.Stop()
	}

	if !consumerExited {
		select {
		case err := <-consumerDone:
			if err != nil {
				runErr = errors.Join(runErr, err)
			}
		case <-shutdownCtx.Done():
			runErr = errors.Join(runErr, errors.New("Kafka consumer shutdown timeout"))
		}
	}
	return runErr
}

func newGatewayServer(cfg config.Config) (*http.Server, error) {
	if _, err := os.Stat(cfg.SwaggerPath); err != nil {
		return nil, fmt.Errorf("swagger file %q: %w", cfg.SwaggerPath, err)
	}

	ctx := context.Background()
	mux := runtime.NewServeMux(runtime.WithForwardResponseOption(func(ctx context.Context, w http.ResponseWriter, _ proto.Message) error {
		method, _ := runtime.RPCMethod(ctx)
		switch method {
		case "/mailbox.v1.PublicService/CreateWorkspace",
			"/mailbox.v1.PublicService/CreateMailbox":
			w.WriteHeader(http.StatusCreated)
		}
		return nil
	}), runtime.WithIncomingHeaderMatcher(func(key string) (string, bool) {
		if strings.EqualFold(key, "Authorization") {
			return "authorization", true
		}
		return runtime.DefaultHeaderMatcher(key)
	}))
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
	if err := mailboxv1.RegisterPublicServiceHandlerFromEndpoint(ctx, mux, cfg.GRPCTarget, opts); err != nil {
		return nil, fmt.Errorf("register gRPC gateway: %w", err)
	}

	router := chi.NewRouter()
	router.Get("/swagger.json", func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, cfg.SwaggerPath) })
	router.Get("/docs/*", httpSwagger.Handler(httpSwagger.URL("/swagger.json")))
	router.Mount("/", mux)

	return &http.Server{Addr: cfg.HTTPAddr, Handler: cors(router), ReadHeaderTimeout: 5 * time.Second}, nil
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
