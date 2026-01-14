package auth

import "database/sql"

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db}
}

func (r *Repository) Create(email, passwordHash string) error {
	_, err := r.db.Exec(
		"INSERT INTO users (email, password_hash) VALUES (?, ?)",
		email,
		passwordHash,
	)
	return err
}

func (r *Repository) FindByEmail(email string) (*User, error) {
	row := r.db.QueryRow(
		"SELECT id, email, password_hash, created_at FROM users WHERE email = ?",
		email,
	)

	var u User
	err := row.Scan(&u.ID, &u.Email, &u.Password, &u.CreatedAt)
	if err != nil {
		return nil, err
	}

	return &u, nil
}
