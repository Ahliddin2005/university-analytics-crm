package repos

import (
	"database/sql"

	"university-analytics/internal/models"
)

type MetaRepo struct {
	db *sql.DB
}

func NewMetaRepo(db *sql.DB) *MetaRepo {
	return &MetaRepo{db: db}
}

func (r *MetaRepo) Faculties() ([]models.Faculty, error) {
	rows, err := r.db.Query("SELECT faculty_id, faculty_name FROM faculties ORDER BY faculty_name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []models.Faculty{}
	for rows.Next() {
		var f models.Faculty
		if err := rows.Scan(&f.ID, &f.Name); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func (r *MetaRepo) Departments(facultyID int) ([]models.Department, error) {
	query := "SELECT department_id, faculty_id, department_name FROM departments"
	args := []any{}
	if facultyID > 0 {
		query += " WHERE faculty_id = ?"
		args = append(args, facultyID)
	}
	query += " ORDER BY department_name"
	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []models.Department{}
	for rows.Next() {
		var d models.Department
		if err := rows.Scan(&d.ID, &d.FacultyID, &d.Name); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (r *MetaRepo) Groups(departmentID int) ([]models.Group, error) {
	query := "SELECT speciality_id, department_id, speciality_name FROM speciality"
	args := []any{}
	if departmentID > 0 {
		query += " WHERE department_id = ?"
		args = append(args, departmentID)
	}
	query += " ORDER BY speciality_name"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []models.Group{}
	for rows.Next() {
		var g models.Group
		if err := rows.Scan(&g.ID, &g.DepartmentID, &g.Name); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

func (r *MetaRepo) Subjects() ([]models.Subject, error) {
	rows, err := r.db.Query("SELECT subject_id, subject_name FROM subjects ORDER BY subject_name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []models.Subject{}
	for rows.Next() {
		var s models.Subject
		if err := rows.Scan(&s.ID, &s.Name); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *MetaRepo) Semesters() ([]models.Semester, error) {
	rows, err := r.db.Query("SELECT semester_id, academic_year, semester_no FROM semesters ORDER BY academic_year, semester_no")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []models.Semester{}
	for rows.Next() {
		var s models.Semester
		if err := rows.Scan(&s.ID, &s.AcademicYear, &s.SemesterNo); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}
