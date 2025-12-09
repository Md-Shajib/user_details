package postgres

import (
	"database/sql"
	"fmt"
	"user-details/infrustructure/config"

	_ "github.com/lib/pq"
)

type Postgres struct {
	DB *sql.DB
}

func Connect(cfg config.DBConfig) (*Postgres, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.UserName, cfg.Password, cfg.DBname, cfg.SSLMode,
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	return &Postgres{DB: db}, nil
}
