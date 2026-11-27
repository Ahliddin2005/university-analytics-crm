package repos

import "strings"

type Filters struct {
	Year          int
	Semester      int
	FacultyID     int
	DepartmentID  int
	GroupID       int
	CourseYear    int
	EducationForm string
	Status        string
}

func (f Filters) WhereClause(_ string, args []any) (string, []any) {
	where := []string{"1=1"}
	if f.FacultyID > 0 {
		where = append(where, "departments.faculty_id = ?")
		args = append(args, f.FacultyID)
	}
	if f.DepartmentID > 0 {
		where = append(where, "speciality.department_id = ?")
		args = append(args, f.DepartmentID)
	}
	if f.GroupID > 0 {
		where = append(where, "speciality.speciality_id = ?")
		args = append(args, f.GroupID)
	}
	if f.CourseYear > 0 {
		where = append(where, "students.namudi_tahsil = ?")
		args = append(args, f.CourseYear)
	}
	if f.EducationForm != "" {
		where = append(where, "students.shakli_tahsil = ?")
		args = append(args, f.EducationForm)
	}
	return strings.Join(where, " AND "), args
}

func (f Filters) StudentWhereClause(args []any) (string, []any) {
	where := []string{"1=1"}
	if f.Status != "" {
		switch strings.ToLower(strings.TrimSpace(f.Status)) {
		case "active":
			where = append(where, "students.status IN ('фаъол','С„Р°СЉРѕР»','active')")
		case "dropped":
			where = append(where, "students.status IN ('хориҷ','С…РѕСЂРёТ·','dropped')")
		case "graduated":
			where = append(where, "students.status IN ('хатмкарда','С…Р°С‚РјРєР°СЂРґР°','graduated')")
		default:
			where = append(where, "students.status = ?")
			args = append(args, f.Status)
		}
	}
	return strings.Join(where, " AND "), args
}

func (f Filters) YearSemesterWhere(tableAlias string, args []any) (string, []any) {
	where := []string{"1=1"}
	if f.Year > 0 {
		where = append(where, "CAST(SUBSTRING_INDEX("+tableAlias+".academic_year, '-', 1) AS UNSIGNED) = ?")
		args = append(args, f.Year)
	}
	if f.Semester > 0 {
		where = append(where, tableAlias+".semester_no = ?")
		args = append(args, f.Semester)
	}
	return strings.Join(where, " AND "), args
}
