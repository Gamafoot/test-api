package storage

import (
	"context"
	"suscord/internal/domain/entity"
)

type DepartmentStorage interface {
	GetByID(ctx context.Context, departmentID uint) (*entity.Department, error)
	GetDetailByID(ctx context.Context, departmentID uint, input entity.GetDetailDepartmentInput) (*entity.Department, error)
	IsDescendant(ctx context.Context, departmentID uint, parentID uint) (bool, error)
	GetParentByName(ctx context.Context, name string) (*entity.Department, error)
	GetByParentIDAndName(ctx context.Context, departmentID uint, name string) (*entity.Department, error)
	Create(ctx context.Context, input entity.CreateDepartmentInput) (uint, error)
	Update(ctx context.Context, departmentID uint, input entity.UpdateDepartmentInput) error
	Delete(ctx context.Context, departmentID uint) error
}
