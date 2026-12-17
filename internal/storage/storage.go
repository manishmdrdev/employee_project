package storage

// Storageのinterface追加
type Storage interface {
	CreateEmployee(name string, email string, age int) (int64, error)
}
