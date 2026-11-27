package services

import (
	"sort"

	"university-analytics/internal/models"
	"university-analytics/internal/repos"
)

func (s *AnalyticsService) Distribution(filters repos.Filters, by string) ([]models.DistributionItem, error) {
	args := []any{}
	whereTree, args := filters.WhereClause("speciality", args)
	whereStudent, args := filters.StudentWhereClause(args)

	labelExpr := "faculties.faculty_name"
	groupExpr := "faculties.faculty_name"
	if by == "form" {
		labelExpr = "students.shakli_tahsil"
		groupExpr = "students.shakli_tahsil"
	}
	if by == "course" {
		labelExpr = "CAST(students.namudi_tahsil AS CHAR)"
		groupExpr = "students.namudi_tahsil"
	}

	query := `
SELECT ` + labelExpr + ` AS label, COUNT(*) AS value
FROM students
JOIN speciality ON students.speciality_id = speciality.speciality_id
JOIN departments ON speciality.department_id = departments.department_id
JOIN faculties ON departments.faculty_id = faculties.faculty_id
WHERE ` + whereTree + ` AND ` + whereStudent + `
GROUP BY ` + groupExpr + `
ORDER BY value DESC`

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []models.DistributionItem{}
	for rows.Next() {
		var it models.DistributionItem
		if err := rows.Scan(&it.Label, &it.Value); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func (s *AnalyticsService) TimeSeries(filters repos.Filters, metric string) ([]models.TimeSeriesPoint, error) {
	if metric == "dropouts" {
		return s.dropoutsSeries(filters)
	}
	return s.admissionsSeries(filters)
}

func (s *AnalyticsService) admissionsSeries(filters repos.Filters) ([]models.TimeSeriesPoint, error) {
	args := []any{}
	whereTree, args := filters.WhereClause("speciality", args)
	whereStudent, args := filters.StudentWhereClause(args)

	query := `
SELECT x.y, x.s, COUNT(*) AS cnt
FROM (
	SELECT students.student_id,
	       FLOOR(MIN(CAST(SUBSTRING_INDEX(sem.academic_year, '-', 1) AS UNSIGNED) * 10 + sem.semester_no) / 10) AS y,
	       MOD(MIN(CAST(SUBSTRING_INDEX(sem.academic_year, '-', 1) AS UNSIGNED) * 10 + sem.semester_no), 10) AS s
	FROM students
	JOIN speciality ON students.speciality_id = speciality.speciality_id
	JOIN departments ON speciality.department_id = departments.department_id
	JOIN faculties ON departments.faculty_id = faculties.faculty_id
	JOIN student_mark sm ON sm.student_id = students.student_id
	JOIN semesters sem ON sem.semester_id = sm.semester_id
	WHERE ` + whereTree + ` AND ` + whereStudent + `
	GROUP BY students.student_id
) x
GROUP BY x.y, x.s
ORDER BY x.y, x.s`

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	points := []models.TimeSeriesPoint{}
	for rows.Next() {
		var y, sem int
		var cnt float64
		if err := rows.Scan(&y, &sem, &cnt); err != nil {
			return nil, err
		}
		points = append(points, models.TimeSeriesPoint{Label: formatPeriod(y, sem), Value: cnt})
	}
	return points, rows.Err()
}

func (s *AnalyticsService) dropoutsSeries(filters repos.Filters) ([]models.TimeSeriesPoint, error) {
	args := []any{}
	whereTree, args := filters.WhereClause("speciality", args)
	whereStudent, args := filters.StudentWhereClause(args)

	query := `
SELECT CAST(SUBSTRING_INDEX(sem.academic_year, '-', 1) AS UNSIGNED) AS y, sem.semester_no, COUNT(DISTINCT students.student_id) AS cnt
FROM students
JOIN speciality ON students.speciality_id = speciality.speciality_id
JOIN departments ON speciality.department_id = departments.department_id
JOIN faculties ON departments.faculty_id = faculties.faculty_id
JOIN student_mark sm ON sm.student_id = students.student_id
JOIN semesters sem ON sem.semester_id = sm.semester_id
WHERE ` + whereTree + ` AND ` + whereStudent + ` AND (students.status='хориҷ' OR students.status='dropped')
GROUP BY y, sem.semester_no
ORDER BY y, sem.semester_no`

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	points := []models.TimeSeriesPoint{}
	for rows.Next() {
		var y, sem int
		var cnt float64
		if err := rows.Scan(&y, &sem, &cnt); err != nil {
			return nil, err
		}
		points = append(points, models.TimeSeriesPoint{Label: formatPeriod(y, sem), Value: cnt})
	}
	return points, rows.Err()
}

func (s *AnalyticsService) Heatmap(filters repos.Filters) ([]models.HeatmapCell, error) {
	args := []any{}
	whereTree, args := filters.WhereClause("speciality", args)
	whereStudent, args := filters.StudentWhereClause(args)
	whereSem, args := filters.YearSemesterWhere("sem", args)

	query := `
SELECT departments.department_name,
       sem.study_year,
       COALESCE(AVG(gp.points), 0) AS avg_gpa,
       COALESCE(AVG(CASE WHEN students.status='хориҷ' OR students.status='dropped' THEN 1 ELSE 0 END)*100, 0) AS dropout_pct
FROM students
JOIN speciality ON students.speciality_id = speciality.speciality_id
JOIN departments ON speciality.department_id = departments.department_id
JOIN faculties ON departments.faculty_id = faculties.faculty_id
JOIN student_mark sm ON sm.student_id = students.student_id
JOIN semesters sem ON sem.semester_id = sm.semester_id
JOIN grade_points gp ON gp.letter_grade = sm.letter_grade
WHERE ` + whereTree + ` AND ` + whereStudent + ` AND ` + whereSem + `
GROUP BY departments.department_name, sem.study_year
ORDER BY departments.department_name, sem.study_year`

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []models.HeatmapCell{}
	for rows.Next() {
		var c models.HeatmapCell
		if err := rows.Scan(&c.Department, &c.CourseYear, &c.AvgGPA, &c.DropoutPct); err != nil {
			return nil, err
		}
		c.AvgGPA = round(c.AvgGPA, 2)
		c.DropoutPct = round(c.DropoutPct, 2)
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *AnalyticsService) TopList(filters repos.Filters, typ string) ([]models.TopItem, error) {
	switch typ {
	case "groups_risk":
		return s.topSpecialityRisk(filters)
	case "subjects_retakes":
		return s.topSubjectsRetakes(filters)
	case "subjects_low_gpa":
		return s.topSubjectsLowGPA(filters)
	case "departments_dropout":
		return s.topDepartmentsDropout(filters)
	default:
		return s.topFacultiesGPA(filters)
	}
}

func (s *AnalyticsService) topFacultiesGPA(filters repos.Filters) ([]models.TopItem, error) {
	args := []any{}
	whereTree, args := filters.WhereClause("speciality", args)
	whereStudent, args := filters.StudentWhereClause(args)
	whereSem, args := filters.YearSemesterWhere("sem", args)

	query := `
SELECT faculties.faculty_name, COALESCE(AVG(gp.points), 0) AS avg_gpa
FROM student_mark sm
JOIN students ON students.student_id = sm.student_id
JOIN speciality ON students.speciality_id = speciality.speciality_id
JOIN departments ON speciality.department_id = departments.department_id
JOIN faculties ON departments.faculty_id = faculties.faculty_id
JOIN semesters sem ON sem.semester_id = sm.semester_id
JOIN grade_points gp ON gp.letter_grade = sm.letter_grade
WHERE ` + whereTree + ` AND ` + whereStudent + ` AND ` + whereSem + `
GROUP BY faculties.faculty_name
ORDER BY avg_gpa DESC
LIMIT 5`

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []models.TopItem{}
	for rows.Next() {
		var it models.TopItem
		if err := rows.Scan(&it.Label, &it.Value); err != nil {
			return nil, err
		}
		it.Value = round(it.Value, 2)
		out = append(out, it)
	}
	return out, rows.Err()
}

func (s *AnalyticsService) topSpecialityRisk(filters repos.Filters) ([]models.TopItem, error) {
	risks, err := s.forecast.DropoutRisk(filters)
	if err != nil {
		return nil, err
	}

	args := []any{}
	whereTree, args := filters.WhereClause("speciality", args)
	whereStudent, args := filters.StudentWhereClause(args)
	query := `
SELECT students.student_id, speciality.speciality_name
FROM students
JOIN speciality ON students.speciality_id = speciality.speciality_id
JOIN departments ON speciality.department_id = departments.department_id
JOIN faculties ON departments.faculty_id = faculties.faculty_id
WHERE ` + whereTree + ` AND ` + whereStudent
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	spByStudent := map[int]string{}
	for rows.Next() {
		var id int
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, err
		}
		spByStudent[id] = name
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	agg := map[string][]float64{}
	for _, r := range risks {
		sp := spByStudent[r.StudentID]
		if sp == "" {
			continue
		}
		agg[sp] = append(agg[sp], r.Probability)
	}

	out := []models.TopItem{}
	for label, vals := range agg {
		var sum float64
		for _, v := range vals {
			sum += v
		}
		out = append(out, models.TopItem{Label: label, Value: round(sum/float64(len(vals))*100, 2)})
	}

	sort.Slice(out, func(i, j int) bool { return out[i].Value > out[j].Value })
	if len(out) > 10 {
		out = out[:10]
	}
	return out, nil
}

func (s *AnalyticsService) topSubjectsRetakes(filters repos.Filters) ([]models.TopItem, error) {
	args := []any{}
	whereTree, args := filters.WhereClause("speciality", args)
	whereStudent, args := filters.StudentWhereClause(args)
	whereSem, args := filters.YearSemesterWhere("sem", args)

	query := `
SELECT subjects.subject_name, COALESCE(AVG(CASE WHEN sm.letter_grade='F' THEN 1 ELSE 0 END) * 100, 0) AS retakes
FROM student_mark sm
JOIN subjects ON subjects.subject_id = sm.subject_id
JOIN students ON students.student_id = sm.student_id
JOIN speciality ON students.speciality_id = speciality.speciality_id
JOIN departments ON speciality.department_id = departments.department_id
JOIN faculties ON departments.faculty_id = faculties.faculty_id
JOIN semesters sem ON sem.semester_id = sm.semester_id
WHERE ` + whereTree + ` AND ` + whereStudent + ` AND ` + whereSem + `
GROUP BY subjects.subject_name
ORDER BY retakes DESC
LIMIT 5`

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []models.TopItem{}
	for rows.Next() {
		var it models.TopItem
		if err := rows.Scan(&it.Label, &it.Value); err != nil {
			return nil, err
		}
		it.Value = round(it.Value, 2)
		out = append(out, it)
	}
	return out, rows.Err()
}

func (s *AnalyticsService) topSubjectsLowGPA(filters repos.Filters) ([]models.TopItem, error) {
	args := []any{}
	whereTree, args := filters.WhereClause("speciality", args)
	whereStudent, args := filters.StudentWhereClause(args)
	whereSem, args := filters.YearSemesterWhere("sem", args)

	query := `
SELECT subjects.subject_name, COALESCE(AVG(gp.points), 0) AS avg_gpa
FROM student_mark sm
JOIN subjects ON subjects.subject_id = sm.subject_id
JOIN grade_points gp ON gp.letter_grade = sm.letter_grade
JOIN students ON students.student_id = sm.student_id
JOIN speciality ON students.speciality_id = speciality.speciality_id
JOIN departments ON speciality.department_id = departments.department_id
JOIN faculties ON departments.faculty_id = faculties.faculty_id
JOIN semesters sem ON sem.semester_id = sm.semester_id
WHERE ` + whereTree + ` AND ` + whereStudent + ` AND ` + whereSem + `
GROUP BY subjects.subject_name
ORDER BY avg_gpa ASC
LIMIT 5`

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []models.TopItem{}
	for rows.Next() {
		var it models.TopItem
		if err := rows.Scan(&it.Label, &it.Value); err != nil {
			return nil, err
		}
		it.Value = round(it.Value, 2)
		out = append(out, it)
	}
	return out, rows.Err()
}

func (s *AnalyticsService) topDepartmentsDropout(filters repos.Filters) ([]models.TopItem, error) {
	args := []any{}
	whereTree, args := filters.WhereClause("speciality", args)
	whereStudent, args := filters.StudentWhereClause(args)

	query := `
SELECT departments.department_name,
       COALESCE(AVG(CASE WHEN students.status='хориҷ' OR students.status='dropped' THEN 1 ELSE 0 END) * 100, 0) AS dropout_pct
FROM students
JOIN speciality ON students.speciality_id = speciality.speciality_id
JOIN departments ON speciality.department_id = departments.department_id
JOIN faculties ON departments.faculty_id = faculties.faculty_id
WHERE ` + whereTree + ` AND ` + whereStudent + `
GROUP BY departments.department_name
ORDER BY dropout_pct DESC
LIMIT 5`

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []models.TopItem{}
	for rows.Next() {
		var it models.TopItem
		if err := rows.Scan(&it.Label, &it.Value); err != nil {
			return nil, err
		}
		it.Value = round(it.Value, 2)
		out = append(out, it)
	}
	return out, rows.Err()
}

func (s *AnalyticsService) SemesterMetrics(filters repos.Filters) ([]models.SemesterMetric, error) {
	args := []any{}
	whereTree, args := filters.WhereClause("speciality", args)
	whereStudent, args := filters.StudentWhereClause(args)

	query := `
SELECT CAST(SUBSTRING_INDEX(sem.academic_year, '-', 1) AS UNSIGNED) AS y,
       sem.semester_no,
       COALESCE(AVG(gp.points), 0) AS avg_gpa,
       COALESCE(AVG(CASE WHEN sm.letter_grade='F' THEN 1 ELSE 0 END) * 100, 0) AS fail_pct
FROM student_mark sm
JOIN students ON students.student_id = sm.student_id
JOIN speciality ON students.speciality_id = speciality.speciality_id
JOIN departments ON speciality.department_id = departments.department_id
JOIN faculties ON departments.faculty_id = faculties.faculty_id
JOIN semesters sem ON sem.semester_id = sm.semester_id
JOIN grade_points gp ON gp.letter_grade = sm.letter_grade
WHERE ` + whereTree + ` AND ` + whereStudent + `
GROUP BY y, sem.semester_no
ORDER BY y, sem.semester_no`

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []models.SemesterMetric{}
	for rows.Next() {
		var y, sem int
		var avgGPA, failPct float64
		if err := rows.Scan(&y, &sem, &avgGPA, &failPct); err != nil {
			return nil, err
		}
		out = append(out, models.SemesterMetric{
			Label:   formatPeriod(y, sem),
			AvgGPA:  round(avgGPA, 2),
			FailPct: round(failPct, 2),
		})
	}
	return out, rows.Err()
}

func (s *AnalyticsService) Cohorts(filters repos.Filters) ([]models.CohortItem, error) {
	args := []any{}
	whereTree, args := filters.WhereClause("speciality", args)
	whereStudent, args := filters.StudentWhereClause(args)

	query := `
SELECT CONCAT(FLOOR(t.first_period / 10), '-S', MOD(t.first_period, 10)) AS cohort,
       COUNT(*) AS total,
       SUM(CASE WHEN t.status='фаъол' OR t.status='active' THEN 1 ELSE 0 END) AS active_cnt,
       SUM(CASE WHEN t.status='хатмкарда' OR t.status='graduated' THEN 1 ELSE 0 END) AS grad_cnt,
       SUM(CASE WHEN t.status='хориҷ' OR t.status='dropped' THEN 1 ELSE 0 END) AS drop_cnt
FROM (
  SELECT students.student_id,
         students.status,
         MIN(CAST(SUBSTRING_INDEX(sem.academic_year, '-', 1) AS UNSIGNED) * 10 + sem.semester_no) AS first_period
  FROM students
  JOIN speciality ON students.speciality_id = speciality.speciality_id
  JOIN departments ON speciality.department_id = departments.department_id
  JOIN faculties ON departments.faculty_id = faculties.faculty_id
  JOIN student_mark sm ON sm.student_id = students.student_id
  JOIN semesters sem ON sem.semester_id = sm.semester_id
  WHERE ` + whereTree + ` AND ` + whereStudent + `
  GROUP BY students.student_id, students.status
) t
GROUP BY cohort, t.first_period
ORDER BY t.first_period`

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []models.CohortItem{}
	for rows.Next() {
		var it models.CohortItem
		if err := rows.Scan(&it.Label, &it.Total, &it.Active, &it.Graduated, &it.Dropped); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}
