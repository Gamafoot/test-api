package service

import (
	"context"
	"errors"
	"suscord/internal/domain/entity"
	derr "suscord/internal/domain/errors"
	"suscord/internal/domain/storage"

	pkgerr "github.com/pkg/errors"

	"go.uber.org/zap"
)

type DepartmentService interface {
	GetDetail(ctx context.Context, departmentID uint, input entity.GetDetailDepartmentInput) (*entity.Department, error)
	Create(ctx context.Context, input entity.CreateDepartmentInput) (*entity.Department, error)
	Update(ctx context.Context, departmentID uint, input entity.UpdateDepartmentInput) (*entity.Department, error)
	Delete(ctx context.Context, departmentID uint) error
}

type departmentService struct {
	storage storage.Storage
	logger  *zap.SugaredLogger
}

func NewDepartmentService(
	storage storage.Storage,
	logger *zap.SugaredLogger,
) *departmentService {
	return &departmentService{
		storage: storage,
		logger:  logger,
	}
}

func (s *departmentService) GetDetail(ctx context.Context, departmentID uint, input entity.GetDetailDepartmentInput) (*entity.Department, error) {
	log := s.logger.With("department_id", departmentID)

	_, err := s.storage.Department().GetByID(ctx, departmentID)
	if err != nil {
		return nil, err
	}

	department, err := s.storage.Department().GetDetailByID(ctx, departmentID, input)
	if err != nil {
		return nil, err
	}

	log.Info("get detail department")

	return department, nil
}

func (s *departmentService) Create(ctx context.Context, input entity.CreateDepartmentInput) (*entity.Department, error) {
	log := s.logger.With("input", input)

	if input.ParentID != nil {
		_, err := s.storage.Department().GetByParentIDAndName(ctx, *input.ParentID, input.Name)
		if err != nil {
			if !errors.Is(err, derr.ErrRecordNotFound) {
				return nil, err
			}
		}
	} else {
		_, err := s.storage.Department().GetParentByName(ctx, input.Name)
		if err != nil {
			if !errors.Is(err, derr.ErrRecordNotFound) {
				return nil, err
			}
		}
	}

	departmentID, err := s.storage.Department().Create(ctx, input)
	if err != nil {
		return nil, err
	}

	log = log.With("department_id", departmentID)

	department, err := s.storage.Department().GetByID(ctx, departmentID)
	if err != nil {
		return nil, err
	}

	log.Info("department created", "department", department)

	return department, nil
}

func (s *departmentService) Update(ctx context.Context, departmentID uint, input entity.UpdateDepartmentInput) (*entity.Department, error) {
	log := s.logger.With(
		"department_id", departmentID,
		"input", input,
	)

	_, err := s.storage.Department().GetByID(ctx, departmentID)
	if err != nil {
		return nil, err
	}

	if input.ParentID != nil {
		_, err := s.storage.Department().GetByID(ctx, *input.ParentID)
		if err != nil {
			return nil, pkgerr.Wrapf(err, "department with input.ParentID = %d not found", *input.ParentID)
		}
	}

	if input.ParentIDSet && input.ParentID != nil {
		isDescendant, err := s.storage.Department().IsDescendant(ctx, departmentID, *input.ParentID)
		if err != nil {
			return nil, err
		}
		if isDescendant {
			return nil, derr.ErrCycleTree
		}
	}

	err = s.storage.Department().Update(ctx, departmentID, input)
	if err != nil {
		return nil, err
	}

	department, err := s.storage.Department().GetByID(ctx, departmentID)
	if err != nil {
		return nil, err
	}

	log.Infow("department updated", "department", department)

	return department, nil
}

func (s *departmentService) Delete(ctx context.Context, departmentID uint) error {
	log := s.logger.With("department_id", departmentID)

	_, err := s.storage.Department().GetByID(ctx, departmentID)
	if err != nil {
		return err
	}

	err = s.storage.Department().Delete(ctx, departmentID)
	if err != nil {
		return err
	}

	log.Infow("department deleted")

	return nil
}
