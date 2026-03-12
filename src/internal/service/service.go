package service

import (
	"suscord/internal/domain/storage"

	"go.uber.org/zap"
)

type Service interface {
	Department() DepartmentService
	Employe() EmployeService
}

type service struct {
	department *departmentService
	employe    *employeService
}

func NewService(storage storage.Storage, logger *zap.SugaredLogger) *service {
	return &service{
		department: NewDepartmentService(storage, logger),
		employe: NewEmployeService(storage, logger),
	}
}

func (s *service) Department() DepartmentService {
	return s.department
}

func (s *service) Employe() EmployeService {
	return s.employe
}
