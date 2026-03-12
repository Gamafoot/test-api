package dto

import (
	"suscord/internal/domain/entity"
	"time"
)

type Employe struct {
	ID            uint       `json:"id"`
	DepartamentID uint       `json:"departament_id"`
	FullName      string     `json:"full_name"`
	Position      string     `json:"position"`
	HiredAt       *time.Time `json:"hired_at"`
	CreatedAt     time.Time  `json:"created_at"`
}

func NewEmploye(employe *entity.Employe) *Employe {
	return &Employe{
		ID:            employe.ID,
		DepartamentID: employe.DepartamentID,
		FullName:      employe.FullName,
		Position:      employe.Position,
		HiredAt:       employe.HiredAt,
		CreatedAt:     employe.CreatedAt,
	}
}
