package services

import "university-analytics/internal/models"

func (s *ForecastService) StudentProfile(studentID int) (*models.StudentProfile, error) {
	query := `
SELECT st.student_id,
       st.full_name,
       st.status,
       st.namudi_tahsil,
       st.shakli_tahsil,
       COALESCE(f.faculty_id, 0) AS faculty_id,
       COALESCE(f.faculty_name, '') AS faculty_name,
       COALESCE(d.department_id, 0) AS department_id,
       COALESCE(d.department_name, '') AS department_name,
       COALESCE(sp.speciality_id, 0) AS speciality_id,
       COALESCE(sp.speciality_code, '') AS speciality_code,
       COALESCE(sp.speciality_name, '') AS speciality_name,
       COALESCE(AVG(gp.points), 0) AS avg_gpa,
       COALESCE(AVG(CASE WHEN sm.letter_grade='F' THEN 1 ELSE 0 END), 0) AS fail_rate,
       COUNT(DISTINCT sm.semester_id) AS semesters
FROM students st
LEFT JOIN speciality sp ON st.speciality_id = sp.speciality_id
LEFT JOIN departments d ON sp.department_id = d.department_id
LEFT JOIN faculties f ON d.faculty_id = f.faculty_id
LEFT JOIN student_mark sm ON sm.student_id = st.student_id
LEFT JOIN grade_points gp ON gp.letter_grade = sm.letter_grade
WHERE st.student_id = ?
GROUP BY st.student_id, st.full_name, st.status, st.namudi_tahsil, st.shakli_tahsil,
         f.faculty_id, f.faculty_name, d.department_id, d.department_name,
         sp.speciality_id, sp.speciality_code, sp.speciality_name`

	var profile models.StudentProfile
	var failRate float64
	err := s.db.QueryRow(query, studentID).Scan(
		&profile.StudentID,
		&profile.FullName,
		&profile.Status,
		&profile.EducationType,
		&profile.EducationForm,
		&profile.FacultyID,
		&profile.FacultyName,
		&profile.DepartmentID,
		&profile.DepartmentName,
		&profile.SpecialityID,
		&profile.SpecialityCode,
		&profile.SpecialityName,
		&profile.AvgGPA,
		&failRate,
		&profile.Semesters,
	)
	if err != nil {
		return nil, err
	}
	profile.AvgGPA = round(profile.AvgGPA, 2)
	profile.FailPct = round(failRate*100, 1)

	semAgg, err := s.studentSemesterAgg(studentID)
	if err != nil {
		return nil, err
	}
	avgPoints, meanFailRate, trend := aggregateStudent(semAgg)
	score := riskScore(avgPoints, meanFailRate, trend)
	label := riskLabel(score)
	if len(semAgg) == 0 {
		score = 0
		label = "unknown"
	}
	profile.RiskProbability = round(score, 3)
	profile.RiskLabel = label

	marks, err := s.studentMarks(studentID)
	if err != nil {
		return nil, err
	}
	profile.Marks = marks
	return &profile, nil
}

func (s *ForecastService) studentSemesterAgg(studentID int) ([]semesterAgg, error) {
	query := `
SELECT CAST(SUBSTRING_INDEX(sem.academic_year, '-', 1) AS UNSIGNED) AS academic_year_num,
       sem.semester_no,
       AVG(gp.points) AS avg_points,
       AVG(CASE WHEN sm.letter_grade='F' THEN 1 ELSE 0 END) AS fail_rate
FROM student_mark sm
JOIN semesters sem ON sem.semester_id = sm.semester_id
LEFT JOIN grade_points gp ON gp.letter_grade = sm.letter_grade
WHERE sm.student_id = ?
GROUP BY academic_year_num, sem.semester_no
ORDER BY academic_year_num, sem.semester_no`

	rows, err := s.db.Query(query, studentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []semesterAgg{}
	for rows.Next() {
		var it semesterAgg
		if err := rows.Scan(&it.Year, &it.Semester, &it.AvgPoints, &it.FailRate); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func (s *ForecastService) studentMarks(studentID int) ([]models.StudentMark, error) {
	query := `
SELECT sm.semester_id,
       sem.academic_year,
       sem.semester_no,
       sem.study_year,
       sm.subject_id,
       sb.subject_name,
       COALESCE(sb.credits, 0) AS credits,
       sm.letter_grade,
       COALESCE(gp.points, 0) AS points
FROM student_mark sm
JOIN semesters sem ON sem.semester_id = sm.semester_id
JOIN subjects sb ON sb.subject_id = sm.subject_id
LEFT JOIN grade_points gp ON gp.letter_grade = sm.letter_grade
WHERE sm.student_id = ?
ORDER BY CAST(SUBSTRING_INDEX(sem.academic_year, '-', 1) AS UNSIGNED), sem.semester_no, sb.subject_name`

	rows, err := s.db.Query(query, studentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []models.StudentMark{}
	for rows.Next() {
		var it models.StudentMark
		if err := rows.Scan(
			&it.SemesterID,
			&it.AcademicYear,
			&it.SemesterNo,
			&it.StudyYear,
			&it.SubjectID,
			&it.SubjectName,
			&it.Credits,
			&it.LetterGrade,
			&it.Points,
		); err != nil {
			return nil, err
		}
		it.Points = round(it.Points, 2)
		out = append(out, it)
	}
	return out, rows.Err()
}
