package repository

import (
	"database/sql"
	"go-rest-api/internal/model"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(u *model.User) (*model.User, error) {
	query := `INSERT INTO users (firstname, lastname, email) VALUES ($1, $2, $3) RETURNING id`
	err := r.db.QueryRow(query, u.FirstName, u.LastName, u.Email).Scan(&u.ID)

	if err != nil {
		return nil, err
	}

	return u, nil
}

func (r *UserRepository) GetAll() ([]model.User, error) {
	rows, err := r.db.Query(`SELECT id, firstname, lastname, email FROM users`)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []model.User
	for rows.Next() {
		var u model.User

		if err := rows.Scan(&u.ID, &u.FirstName, &u.LastName, &u.Email); err != nil {
			return nil, err
		}
		users = append(users, u)
	}

	return users, nil
}

func (r *UserRepository) GetByID(id int) (*model.User, error) {
	var u model.User
	query := `SELECT id, firstname, lastname, email FROM users WHERE id = $1`
	err := r.db.QueryRow(query, id).Scan(&u.ID, &u.FirstName, &u.LastName, &u.Email)

	if err != nil {
		return nil, err
	}

	return &u, nil
}
