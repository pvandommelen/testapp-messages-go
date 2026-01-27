package repository

import (
	"database/sql"
	"iter"
	"testapp_messages_go/logger"
)

type SqliteRepository struct {
	db *sql.DB
}

func NewSqliteRepository(db *sql.DB) (*SqliteRepository, error) {
	_, err := db.Exec("CREATE TABLE IF NOT EXISTS messages (message TEXT NOT NULL)")
	if err != nil {
		return nil, err
	}

	return &SqliteRepository{db: db}, nil
}

type DbExecutor interface {
	Prepare(s string) (*sql.Stmt, error)
	Exec(query string, args ...any) (sql.Result, error)
}

func InsertMessage(db DbExecutor, message logger.Message) error {
	stmt, err := db.Prepare("insert into messages(message) values(?)")
	if err != nil {
		return err
	}
	defer stmt.Close()

	_, err = stmt.Exec(message.Message())
	return err
}

func (r *SqliteRepository) Insert(message logger.Message) error {
	return InsertMessage(r.db, message)
}

func (r *SqliteRepository) Query() (iter.Seq[logger.Message], error) {
	rows, err := r.db.Query("SELECT message FROM messages")
	if err != nil {
		return nil, err
	}

	return func(yield func(logger.Message) bool) {
		defer rows.Close()

		for rows.Next() {
			var message string
			if err := rows.Scan(&message); err != nil {
				panic(err)
			}
			newMessage, err := logger.NewMessage(message)
			if err != nil {
				panic(err)
			}
			if !yield(*newMessage) {
				return
			}
		}
	}, nil
}

func (r *SqliteRepository) Clear() error {
	_, err := r.db.Exec("DELETE FROM messages")
	return err
}
