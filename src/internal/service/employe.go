package service

import (
	"context"
	"suscord/internal/domain/entity"
	"suscord/internal/domain/storage"

	"go.uber.org/zap"
)

type EmployeService interface {
	Create(ctx context.Context, departmentID uint, input entity.CreateEmployeInput) (*entity.Employe, error)
}

type employeService struct {
	storage storage.Storage
	logger  *zap.SugaredLogger
}

func NewEmployeService(
	storage storage.Storage,
	logger *zap.SugaredLogger,
) *employeService {
	return &employeService{
		storage: storage,
		logger:  logger,
	}
}

func (s *employeService) Create(ctx context.Context, departmentID uint, input entity.CreateEmployeInput) (*entity.Employe, error) {
	log := s.logger.With("input", input)

	_, err := s.storage.Department().GetByID(ctx, departmentID)
	if err != nil {
		return nil, err
	}

	employeID, err := s.storage.Employe().Create(ctx, departmentID, input)
	if err != nil {
		return nil, err
	}

	log = log.With("employe_id", employeID)

	employe, err := s.storage.Employe().GetByID(ctx, employeID)
	if err != nil {
		return nil, err
	}

	log.Info("employe created", "employe", employe)

	return employe, nil
}
