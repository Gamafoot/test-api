package storage

import (
	"context"
	"suscord/internal/domain/entity"
	derr "suscord/internal/domain/errors"
	"suscord/internal/infra/database/relational/model"

	pkgerr "github.com/pkg/errors"
	"gorm.io/gorm"
)

type employeStorage struct {
	db *gorm.DB
}

func NewEmployeStorage(db *gorm.DB) *employeStorage {
	return &employeStorage{db: db}
}

func (s *employeStorage) GetByID(ctx context.Context, employeID uint) (*entity.Employe, error) {
	employe := new(model.Employe)
	err := s.db.WithContext(ctx).First(employe, "id = ?", employeID).Error
	if err != nil {
		if pkgerr.Is(err, gorm.ErrRecordNotFound) {
			return nil, derr.ErrRecordNotFound
		}
		return nil, pkgerr.WithStack(err)
	}
	return employeModelToEntity(employe), nil
}

func (s *employeStorage) Create(ctx context.Context, departmentID uint, input entity.CreateEmployeInput) (uint, error) {
	employe := &model.Employe{
		DepartmentID: departmentID,
		Fullname:     input.FullName,
		Position:     input.Position,
		HiredAt:      input.HiredAt,
	}

	err := s.db.WithContext(ctx).Create(employe).Error
	if err != nil {
		return 0, pkgerr.WithStack(err)
	}

	return employe.ID, nil
}

func employeModelToEntity(employe *model.Employe) *entity.Employe {
	return &entity.Employe{
		ID:            employe.ID,
		DepartamentID: employe.DepartmentID,
		FullName:      employe.Fullname,
		Position:      employe.Position,
		HiredAt:       employe.HiredAt,
		CreatedAt:     employe.CreatedAt,
	}
}
