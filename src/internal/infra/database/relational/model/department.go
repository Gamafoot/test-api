package model

import "time"

type Department struct {
	ID        uint   `gorm:"primaryKey"`
	Name      string `gorm:"size:200;not null"`
	ParentID  *uint
	CreatedAt time.Time
	Parent    *Department   `gorm:"foreignKey:ParentID;references:ID;constraint:OnDelete:CASCADE"`
	Children  []*Department `gorm:"foreignKey:ParentID;references:ID;constraint:OnDelete:CASCADE"`
	Employees []*Employe    `gorm:"foreignKey:DepartmentID;references:ID;constraint:OnDelete:CASCADE"`
}

func (u Department) TableName() string {
	return "departments"
}
