package postgres

import (
	"database/sql"
	"time"
)

const (
	maxOpenConns    = 10
	connMaxLifetime = time.Minute * 2
	maxIdleConns    = 5
	connMacIdleTime = time.Second * 20
)

func NewDB() (*sql.DB, error) {
	connectionString := ""
	db, err := sql.Open("postgres", connectionString)

	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(maxOpenConns)
	db.SetConnMaxLifetime(connMaxLifetime)
	db.SetMaxIdleConns(maxIdleConns)
	db.SetConnMaxIdleTime(connMacIdleTime)
	if err = db.Ping(); err != nil {
		return nil, err
	}

	return db, nil
}
