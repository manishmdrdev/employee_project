package storage

import "github.com/manishmdrdev/employee_project/internal/types"

// Storageのinterface追加
type Storage interface {
	CreateEmployee(name string, email string, age int) (int64, error)
	GetEmployeeById(id int64) (types.Employee, error)
}
