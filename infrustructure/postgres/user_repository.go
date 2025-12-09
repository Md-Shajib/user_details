package postgres

import (
	"database/sql"
	"user-details/domain"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(pg *Postgres) *UserRepository {
	return &UserRepository{db: pg.DB}
}


func (r *UserRepository) GetByID(id int) (*domain.User, error) {
	var u domain.User

	query := `SELECT id, name, email FROM users WHERE id = $1`
	err := r.db.QueryRow(query, id).Scan(&u.ID, &u.Name, &u.Email)

	if err != nil {
		return nil, err
	}
	return &u, nil
}
