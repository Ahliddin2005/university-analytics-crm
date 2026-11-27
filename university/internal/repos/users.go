package repos

import (
	"database/sql"

	"university-analytics/internal/models"
)

type UserRepo struct {
	db *sql.DB
}

func NewUserRepo(db *sql.DB) *UserRepo {
	return &UserRepo{db: db}
}

func (r *UserRepo) FindByUsername(username string) (*models.User, error) {
	row := r.db.QueryRow(`
SELECT id, username, password, role, faculty_id, department_id
FROM users WHERE username = ?`, username)
	var u models.User
	if err := row.Scan(&u.ID, &u.Username, &u.Password, &u.Role, &u.FacultyID, &u.DepartmentID); err != nil {
		return nil, err
	}
	return &u, nil
}
