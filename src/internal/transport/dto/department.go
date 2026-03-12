package dto

import (
	"suscord/internal/domain/entity"
	"time"
)

type Department struct {
	ID        uint      `json:"id"`
	Name      string    `json:"name"`
	ParentID  *uint     `json:"parent_id"`
	CreatedAt time.Time `json:"created_at"`
}

func NewDepartment(department *entity.Department) *Department {
	return &Department{
		ID:        department.ID,
		Name:      department.Name,
		ParentID:  department.ParentID,
		CreatedAt: department.CreatedAt,
	}
}

type DetailDepartment struct {
	ID        uint                `json:"id"`
	Name      string              `json:"name"`
	ParentID  *uint               `json:"parent_id"`
	CreatedAt time.Time           `json:"created_at"`
	Children  []*DetailDepartment `json:"children"`
	Employees []*Employe          `json:"employees"`
}

func NewDetailDepartment(department *entity.Department) *DetailDepartment {
	if department == nil {
		return nil
	}

	children := make([]*DetailDepartment, len(department.Children))
	for i, child := range department.Children {
		children[i] = NewDetailDepartment(child)
	}

	employees := make([]*Employe, len(department.Employees))
	for i, employe := range department.Employees {
		employees[i] = &Employe{
			ID:            employe.ID,
			DepartamentID: employe.DepartamentID,
			FullName:      employe.FullName,
			Position:      employe.Position,
			HiredAt:       employe.HiredAt,
			CreatedAt:     employe.CreatedAt,
		}
	}

	return &DetailDepartment{
		ID:        department.ID,
		Name:      department.Name,
		ParentID:  department.ParentID,
		CreatedAt: department.CreatedAt,
		Children:  children,
		Employees: employees,
	}
}
