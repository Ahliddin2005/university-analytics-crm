package repos

import (
	"database/sql"

	"university-analytics/internal/models"
)

type DataRepo struct {
	db *sql.DB
}

func NewDataRepo(db *sql.DB) *DataRepo {
	return &DataRepo{db: db}
}

func (r *DataRepo) CreateStudent(req models.CreateStudentRequest) error {
	_, err := r.db.Exec(`
INSERT INTO students (student_id, full_name, status, namudi_tahsil, shakli_tahsil, speciality_id)
VALUES (?, ?, ?, ?, ?, ?)`,
		req.StudentID,
		req.FullName,
		req.Status,
		req.EducationType,
		req.EducationForm,
		req.SpecialityID,
	)
	return err
}

func (r *DataRepo) CreateStudentMark(req models.CreateStudentMarkRequest) error {
	_, err := r.db.Exec(`
INSERT INTO student_mark (student_id, subject_id, semester_id, letter_grade)
VALUES (?, ?, ?, ?)`,
		req.StudentID,
		req.SubjectID,
		req.SemesterID,
		req.LetterGrade,
	)
	return err
}
