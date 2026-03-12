package storage

import (
	"context"
	"suscord/internal/domain/entity"
	derr "suscord/internal/domain/errors"
	"suscord/internal/infra/database/relational/model"

	pkgerr "github.com/pkg/errors"
	"gorm.io/gorm"
)

type departmentStorage struct {
	db *gorm.DB
}

func NewDepartmentStorage(db *gorm.DB) *departmentStorage {
	return &departmentStorage{db: db}
}

func (s *departmentStorage) GetByID(ctx context.Context, departmentID uint) (*entity.Department, error) {
	department := new(model.Department)
	err := s.db.WithContext(ctx).First(department, "id = ?", departmentID).Error
	if err != nil {
		if pkgerr.Is(err, gorm.ErrRecordNotFound) {
			return nil, derr.ErrRecordNotFound
		}
		return nil, pkgerr.WithStack(err)
	}
	return departmentModelToEntity(department), nil
}

func (s *departmentStorage) GetDetailByID(ctx context.Context, departmentID uint, input entity.GetDetailDepartmentInput) (*entity.Department, error) {
	depts := make([]model.Department, 0)

	query := `
    WITH RECURSIVE dept_tree AS (
        SELECT id, name, parent_id, created_at, 0 AS level
        FROM departments
        WHERE id = ?

        UNION ALL

        SELECT d.id, d.name, d.parent_id, d.created_at, dt.level + 1
        FROM departments d
        JOIN dept_tree dt ON d.parent_id = dt.id
		WHERE dt.level < ?
    )
    SELECT * FROM dept_tree;
	`

	err := s.db.WithContext(ctx).Raw(query, departmentID, input.Depth).Scan(&depts).Error
	if err != nil {
		return nil, pkgerr.WithStack(err)
	}

	if input.IncludeEmployees {
		var ids []uint
		for _, d := range depts {
			ids = append(ids, d.ID)
		}

		var allEmployees []*model.Employe
		err := s.db.WithContext(ctx).Where("department_id IN ?", ids).Find(&allEmployees).Error
		if err != nil {
			return nil, pkgerr.WithStack(err)
		}

		empMap := make(map[uint][]*model.Employe)
		for _, employe := range allEmployees {
			empMap[employe.DepartmentID] = append(empMap[employe.DepartmentID], employe)
		}

		for i := range depts {
			depts[i].Employees = empMap[depts[i].ID]
		}
	}

	department := departmentsModelToEntity(depts, departmentID)

	return department, err
}

func (s *departmentStorage) IsDescendant(ctx context.Context, departmentID uint, parentID uint) (bool, error) {
	var exists bool

	query := `
    WITH RECURSIVE dept_tree AS (
        SELECT id
        FROM departments
        WHERE id = ?

        UNION ALL

        SELECT d.id
        FROM departments d
        JOIN dept_tree dt ON d.parent_id = dt.id
    )
    SELECT EXISTS(SELECT 1 FROM dept_tree WHERE id = ?);
	`

	err := s.db.WithContext(ctx).Raw(query, departmentID, parentID).Scan(&exists).Error
	if err != nil {
		return false, pkgerr.WithStack(err)
	}

	return exists, nil
}

func (s *departmentStorage) GetByParentIDAndName(ctx context.Context, parentID uint, name string) (*entity.Department, error) {
	department := new(model.Department)
	err := s.db.WithContext(ctx).First(department, "parent_id = ? AND name = ?", parentID, name).Error
	if err != nil {
		if pkgerr.Is(err, gorm.ErrRecordNotFound) {
			return nil, derr.ErrRecordNotFound
		}
		return nil, pkgerr.WithStack(err)
	}
	return departmentModelToEntity(department), nil
}

func (s *departmentStorage) GetParentByName(ctx context.Context, name string) (*entity.Department, error) {
	department := new(model.Department)
	err := s.db.WithContext(ctx).First(department, "parent_id IS NULL AND name = ?", name).Error
	if err != nil {
		if pkgerr.Is(err, gorm.ErrRecordNotFound) {
			return nil, derr.ErrRecordNotFound
		}
		return nil, pkgerr.WithStack(err)
	}
	return departmentModelToEntity(department), nil
}

func (s *departmentStorage) Create(ctx context.Context, input entity.CreateDepartmentInput) (uint, error) {
	department := &model.Department{
		Name:     input.Name,
		ParentID: input.ParentID,
	}

	err := s.db.WithContext(ctx).Create(department).Error
	if err != nil {
		if pkgerr.Is(err, gorm.ErrDuplicatedKey) {
			return 0, derr.ErrDuplicatedKey
		}
		return 0, pkgerr.WithStack(err)
	}

	return department.ID, nil
}

func (s *departmentStorage) Update(ctx context.Context, departmentID uint, input entity.UpdateDepartmentInput) error {
	data := make(map[string]any)

	if input.Name != nil {
		data["name"] = input.Name
	}
	if input.ParentIDSet {
		data["parent_id"] = input.ParentID
	}

	err := s.db.WithContext(ctx).
		Model(&model.Department{}).
		Where("id = ?", departmentID).
		Updates(data).Error

	if err != nil {
		return pkgerr.WithStack(err)
	}

	return nil
}

func (s *departmentStorage) Delete(ctx context.Context, departmentID uint) error {
	err := s.db.WithContext(ctx).Delete(&model.Department{}, "id = ?", departmentID).Error
	if err != nil {
		return pkgerr.WithStack(err)
	}
	return nil
}

func departmentModelToEntity(departments *model.Department) *entity.Department {
	return &entity.Department{
		ID:        departments.ID,
		Name:      departments.Name,
		ParentID:  departments.ParentID,
		CreatedAt: departments.CreatedAt,
	}
}

func departmentsModelToEntity(departments []model.Department, rootID uint) *entity.Department {
	depts := make([]*entity.Department, len(departments))
	for i, d := range departments {
		depts[i] = &entity.Department{
			ID:        d.ID,
			Name:      d.Name,
			ParentID:  d.ParentID,
			CreatedAt: d.CreatedAt,
			Employees: employesModelToEntity(d.Employees),
		}
	}

	mapping := make(map[uint]*entity.Department)
	for _, d := range depts {
		mapping[d.ID] = d
	}

	var root *entity.Department
	for _, d := range depts {
		if d.ID == rootID {
			root = d
		}
		if d.ParentID != nil {
			if parent, ok := mapping[*d.ParentID]; ok {
				parent.Children = append(parent.Children, d)
				d.Parent = parent
			}
		}
	}
	return root
}

func employesModelToEntity(employes []*model.Employe) []*entity.Employe {
	if len(employes) == 0 {
		return nil
	}

	result := make([]*entity.Employe, len(employes))
	for i, employe := range employes {
		result[i] = &entity.Employe{
			ID:            employe.ID,
			DepartamentID: employe.DepartmentID,
			FullName:      employe.Fullname,
			Position:      employe.Position,
			HiredAt:       employe.HiredAt,
			CreatedAt:     employe.CreatedAt,
		}
	}

	return result
}
