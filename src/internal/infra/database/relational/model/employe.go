package model

import "time"

type Employe struct {
	ID           uint
	DepartmentID uint
	Fullname     string
	Position     string
	HiredAt      *time.Time
	CreatedAt    time.Time
}

func (e Employe) TableName() string {
	return "employes"
}
