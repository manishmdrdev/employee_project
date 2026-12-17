package sqlite

import (
	"database/sql"

	"github.com/manishmdrdev/employee_project/internal/config"
	_ "github.com/mattn/go-sqlite3"
)

// Sqlite はデータベース接続をラップする構造体(structure)
// Sqlite wraps the database connection
type Sqlite struct {
	Db *sql.DB
}

// New はデータベースを開き、employeesテーブルが無ければ作成する
// New opens the database and creates the employees table if it doesn't exists
func New(cfg *config.Config) (*Sqlite, error) {
	// 設定ファイルのパスを使ってSqliteデータベースを開く
	// Open the SQLite database using the path from the config
	db, err := sql.Open("sqlite3", cfg.Storage_path)
	if err != nil {
		return nil, err
	}

	// employeesテーブルを作成する(既に存在する場合は作成しません)
	// Create the employees table (only if it doesn't already exists)
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS employees(
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT,
	email TEXT,
	age INTEGER
	)`)

	// テーブル作成に失敗した場合はエラーを返す
	// return the error if table createion failed
	if err != nil {
		return nil, err
	}

	// 使用可能な接続を持つSQLiteインスタンスを渡す
	// return the Sqlite instance with the ready-to -use connection
	return &Sqlite{
		Db: db,
	}, nil
}

func (s *Sqlite) CreateEmployee(name string, email string, age int) (int64, error) {

	stmt, err := s.Db.Prepare("INSERT INTO employees (name, email, age) VALUES (?,?,?)")

	if err != nil {
		return 0, err
	}

	defer stmt.Close()

	result, err := stmt.Exec(name, email, age)
	if err != nil {
		return 0, err
	}

	LastId, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	return LastId, nil
}
