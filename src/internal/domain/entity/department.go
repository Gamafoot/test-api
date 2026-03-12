package entity

import "time"

type Department struct {
	ID        uint
	Name      string
	ParentID  *uint
	CreatedAt time.Time
	Parent    *Department
	Children  []*Department
	Employees []*Employe
}

type GetDetailDepartmentInput struct {
	Depth            int
	IncludeEmployees bool
}

type CreateDepartmentInput struct {
	Name     string
	ParentID *uint
}

type UpdateDepartmentInput struct {
	Name        *string
	ParentID    *uint
	ParentIDSet bool
}
