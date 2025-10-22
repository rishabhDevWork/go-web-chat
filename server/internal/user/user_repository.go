package user

import (
	"context"
	"database/sql"
)

type repository struct {
	db DBTX
}

type DBTX interface {
	ExecContext(ctx context.Context, stmt string, args ...interface{}) (sql.Result, error)
	PrepareContext(ctx context.Context, stmt string) (*sql.Stmt, error)
	QueryRowContext(context.Context, string, ...interface{}) *sql.Row
	QueryContext(ctx context.Context, stmt string, args ...interface{}) (*sql.Rows, error)
}

func NewRepository(db DBTX) Repository {
	return &repository{db: db}
}

func (r *repository) CreateUser(ctx context.Context, user *User) (*User, error) {
	var lastInsertedId int64
	stmt := "INSERT INTO users (username, email, password) values(?,?,?)"
	result, err := r.db.ExecContext(ctx, stmt, user.UserName, user.EmailId, user.Password)
	if err != nil {
		return &User{}, err
	}

	lastInsertedId, err = result.LastInsertId()
	if err != nil {
		return &User{}, err
	}

	user.Id = lastInsertedId

	return user, nil
}

func (r *repository) GetUserByEmail(ctx context.Context, emailId string) (*User, error) {
	user := User{}
	stmt := `SELECT id, username, email, password from users where email = ?`

	row := r.db.QueryRowContext(ctx, stmt, emailId)
	err := row.Scan(&user.Id, &user.UserName, &user.EmailId, &user.Password)
	if err != nil {
		return &User{}, err
	}

	return &user, nil
}
