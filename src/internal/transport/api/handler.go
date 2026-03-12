package api

import (
	"net/http"
	"suscord/internal/service"

	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
)

type handler struct {
	validate *validator.Validate
	service  service.Service
	logger   *zap.SugaredLogger
}

func NewHandler(
	validate *validator.Validate,
	service service.Service,
	logger *zap.SugaredLogger,
) *handler {
	return &handler{
		validate: validate,
		service:  service,
		logger:   logger,
	}
}

func (h *handler) InitRoutes(route *http.ServeMux) {
	h.InitDepartmentRoutes(route)
	h.InitEmployeRoutes(route)
}
