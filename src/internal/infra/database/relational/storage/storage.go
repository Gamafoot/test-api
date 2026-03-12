package storage

import (
	dstorage "suscord/internal/domain/storage"

	"gorm.io/gorm"
)

type storage struct {
	department *departmentStorage
	employe    *employeStorage
}

func NewGormStorage(db *gorm.DB) dstorage.Storage {
	return &storage{
		department: NewDepartmentStorage(db),
		employe:    NewEmployeStorage(db),
	}
}

func (s *storage) Department() dstorage.DepartmentStorage {
	return s.department
}

func (s *storage) Employe() dstorage.EmployeStorage {
	return s.employe
}
