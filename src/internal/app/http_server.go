package app

import (
	"context"
	"net/http"
	"suscord/internal/service"
	"suscord/internal/transport/api"
	"suscord/internal/transport/middleware"

	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
)

type httpServer struct {
	server *http.Server
}

func NewHttpServer(
	address string,
	service service.Service,
	logger *zap.SugaredLogger,
) *httpServer {
	mux := http.NewServeMux()

	apiHandler := api.NewHandler(validator.New(), service, logger)
	apiHandler.InitRoutes(mux)

	handler := middleware.Logger(logger)(mux)

	httpSrv := &http.Server{
		Addr:    address,
		Handler: handler,
	}

	return &httpServer{
		server: httpSrv,
	}
}

func (s *httpServer) Run() error {
	return s.server.ListenAndServe()
}

func (s *httpServer) Shutdown(ctx context.Context) error {
	return s.server.Shutdown(ctx)
}
