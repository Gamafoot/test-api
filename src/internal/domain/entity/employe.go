package entity

import "time"

type Employe struct {
	ID            uint
	DepartamentID uint
	FullName      string
	Position      string
	HiredAt       *time.Time
	CreatedAt     time.Time
}

type CreateEmployeInput struct {
	FullName string
	Position string
	HiredAt  *time.Time
}
