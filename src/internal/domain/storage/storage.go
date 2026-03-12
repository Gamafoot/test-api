package storage

type Storage interface {
	Department() DepartmentStorage
	Employe() EmployeStorage
}
