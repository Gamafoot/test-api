package storage

import (
	"context"
	"suscord/internal/domain/entity"
)

type EmployeStorage interface {
	GetByID(ctx context.Context, employeID uint) (*entity.Employe, error)
	Create(ctx context.Context, departmentID uint, input entity.CreateEmployeInput) (uint, error)
}
