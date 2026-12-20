package bootstrap

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	httpSwagger "github.com/swaggo/http-swagger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"temp-mail/core-service/internal/config"
	mailboxv1 "temp-mail/shared/mailbox/v1"
)

func newGatewayServer(cfg config.Config) (*http.Server, error) {
	if _, err := os.Stat(cfg.HTTP.SwaggerPath); err != nil {
		return nil, fmt.Errorf("swagger file not found: %w", err)
	}

	router := chi.NewRouter()

	router.Get("/swagger.json", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, cfg.HTTP.SwaggerPath)
	})

	router.Get("/docs/*", httpSwagger.Handler(
		httpSwagger.URL("/swagger.json"),
	))

	mux := runtime.NewServeMux(
		runtime.WithIncomingHeaderMatcher(
			func(key string) (string, bool) {
				if strings.EqualFold(key, "Authorization") {
					return "authorization", true
				}

				return runtime.DefaultHeaderMatcher(key)
			},
		),
	)

	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	}

	if err := mailboxv1.RegisterPublicServiceHandlerFromEndpoint(
		context.Background(),
		mux,
		cfg.GRPC.Target,
		opts,
	); err != nil {
		return nil, fmt.Errorf("register gRPC gateway: %w", err)
	}

	router.Mount("/", mux)

	return &http.Server{
		Addr:    cfg.HTTP.Addr,
		Handler: cors(router),
	}, nil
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
