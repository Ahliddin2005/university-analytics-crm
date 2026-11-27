package services

import (
	"database/sql"

	"university-analytics/internal/models"
	"university-analytics/internal/repos"
)

type AnalyticsService struct {
	db       *sql.DB
	forecast *ForecastService
}

func NewAnalyticsService(db *sql.DB, forecast *ForecastService) *AnalyticsService {
	return &AnalyticsService{db: db, forecast: forecast}
}

func (s *AnalyticsService) KPI(filters repos.Filters, riskThreshold float64) (models.KPIResponse, error) {
	var res models.KPIResponse

	baseJoin := `
FROM students
JOIN speciality ON students.speciality_id = speciality.speciality_id
JOIN departments ON speciality.department_id = departments.department_id
JOIN faculties ON departments.faculty_id = faculties.faculty_id`

	activeCond := "(students.status IN ('С„Р°СЉРѕР»','фаъол','active'))"
	droppedCond := "(students.status IN ('С…РѕСЂРёТ·','хориҷ','dropped'))"
	graduatedCond := "(students.status IN ('С…Р°С‚РјРєР°СЂРґР°','хатмкарда','graduated'))"

	args := []any{}
	whereTree, args := filters.WhereClause("speciality", args)
	whereStudent, args := filters.StudentWhereClause(args)

	query := "SELECT COUNT(*) " + baseJoin + " WHERE " + whereTree + " AND " + whereStudent + " AND " + activeCond
	if err := s.db.QueryRow(query, args...).Scan(&res.TotalStudents); err != nil {
		return res, err
	}

	// Admissions: if period is selected - by exact first semester,
	// otherwise count all students with at least one semester record.
	argsA := []any{}
	whereTreeA, argsA := filters.WhereClause("speciality", argsA)
	whereStudentA, argsA := filters.StudentWhereClause(argsA)
	query = `
SELECT COUNT(*) FROM (
	SELECT students.student_id,
	       MIN(CAST(SUBSTRING_INDEX(sem.academic_year, '-', 1) AS UNSIGNED) * 10 + sem.semester_no) AS first_period
	FROM students
	JOIN speciality ON students.speciality_id = speciality.speciality_id
	JOIN departments ON speciality.department_id = departments.department_id
	JOIN faculties ON departments.faculty_id = faculties.faculty_id
	JOIN student_mark sm ON sm.student_id = students.student_id
	JOIN semesters sem ON sem.semester_id = sm.semester_id
	WHERE ` + whereTreeA + ` AND ` + whereStudentA + `
	GROUP BY students.student_id
) t`
	if filters.Year > 0 && filters.Semester > 0 {
		query += " WHERE t.first_period = (? * 10 + ?)"
		argsA = append(argsA, filters.Year, filters.Semester)
	}
	if err := s.db.QueryRow(query, argsA...).Scan(&res.Admissions); err != nil {
		return res, err
	}

	// Dropout %: period-specific if period is selected, otherwise overall.
	var dropouts int
	if filters.Year > 0 && filters.Semester > 0 {
		argsD := []any{}
		whereTreeD, argsD := filters.WhereClause("speciality", argsD)
		whereStudentD, argsD := filters.StudentWhereClause(argsD)
		argsD = append(argsD, filters.Year, filters.Semester)
		query = `
SELECT COUNT(DISTINCT students.student_id)
` + baseJoin + `
JOIN student_mark ON student_mark.student_id = students.student_id
JOIN semesters sem ON sem.semester_id = student_mark.semester_id
WHERE ` + whereTreeD + ` AND ` + whereStudentD + ` AND ` + droppedCond + `
AND CAST(SUBSTRING_INDEX(sem.academic_year, '-', 1) AS UNSIGNED)=? AND sem.semester_no=?`
		if err := s.db.QueryRow(query, argsD...).Scan(&dropouts); err != nil {
			return res, err
		}
	} else {
		argsD := []any{}
		whereTreeD, argsD := filters.WhereClause("speciality", argsD)
		whereStudentD, argsD := filters.StudentWhereClause(argsD)
		query = "SELECT COUNT(*) " + baseJoin + " WHERE " + whereTreeD + " AND " + whereStudentD + " AND " + droppedCond
		if err := s.db.QueryRow(query, argsD...).Scan(&dropouts); err != nil {
			return res, err
		}
	}
	if res.Admissions > 0 {
		res.DropoutPct = round(float64(dropouts)/float64(res.Admissions)*100, 2)
	}

	argsG := []any{}
	whereTreeG, argsG := filters.WhereClause("speciality", argsG)
	whereStudentG, argsG := filters.StudentWhereClause(argsG)
	whereSemG, argsG := filters.YearSemesterWhere("sem", argsG)
	query = `
SELECT COALESCE(AVG(gp.points), 0)
FROM student_mark sm
JOIN students ON students.student_id = sm.student_id
JOIN speciality ON students.speciality_id = speciality.speciality_id
JOIN departments ON speciality.department_id = departments.department_id
JOIN faculties ON departments.faculty_id = faculties.faculty_id
JOIN semesters sem ON sem.semester_id = sm.semester_id
JOIN grade_points gp ON gp.letter_grade = sm.letter_grade
WHERE ` + whereTreeG + ` AND ` + whereStudentG + ` AND ` + whereSemG
	if err := s.db.QueryRow(query, argsG...).Scan(&res.AvgGPA); err != nil {
		return res, err
	}
	res.AvgGPA = round(res.AvgGPA, 2)

	argsT := []any{}
	whereTreeT, argsT := filters.WhereClause("speciality", argsT)
	whereStudentT, argsT := filters.StudentWhereClause(argsT)
	query = "SELECT COUNT(*) " + baseJoin + " WHERE " + whereTreeT + " AND " + whereStudentT
	var total int
	if err := s.db.QueryRow(query, argsT...).Scan(&total); err != nil {
		return res, err
	}
	query = "SELECT COUNT(*) " + baseJoin + " WHERE " + whereTreeT + " AND " + whereStudentT + " AND " + graduatedCond
	var grads int
	if err := s.db.QueryRow(query, argsT...).Scan(&grads); err != nil {
		return res, err
	}
	if total > 0 {
		res.GraduationPct = round(float64(grads)/float64(total)*100, 2)
	}

	res.Income = 0

	if s.forecast != nil {
		risks, err := s.forecast.DropoutRisk(filters)
		if err != nil {
			return res, err
		}
		if len(risks) > 0 {
			var atRisk, known int
			for _, r := range risks {
				if r.Label == "unknown" {
					continue
				}
				known++
				if r.Probability >= riskThreshold {
					atRisk++
				}
			}
			if known > 0 {
				res.AtRiskPct = round(float64(atRisk)/float64(known)*100, 2)
			}
		}
	}

	return res, nil
}
