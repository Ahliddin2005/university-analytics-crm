package models

type User struct {
	ID           int    `json:"id"`
	Username     string `json:"username"`
	Password     string `json:"-"`
	Role         string `json:"role"`
	FacultyID    *int   `json:"faculty_id"`
	DepartmentID *int   `json:"department_id"`
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token string `json:"token"`
}

type Faculty struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Department struct {
	ID        int    `json:"id"`
	FacultyID int    `json:"faculty_id"`
	Name      string `json:"name"`
}

type Group struct {
	ID            int    `json:"id"`
	DepartmentID  int    `json:"department_id"`
	Name          string `json:"name"`
	CourseYear    int    `json:"course_year"`
	EducationForm string `json:"education_form"`
}

type Subject struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Semester struct {
	ID           int    `json:"id"`
	AcademicYear string `json:"academic_year"`
	SemesterNo   int    `json:"semester_no"`
}

type KPIResponse struct {
	TotalStudents int     `json:"total_students"`
	Admissions    int     `json:"admissions"`
	DropoutPct    float64 `json:"dropout_pct"`
	AvgGPA        float64 `json:"avg_gpa"`
	AtRiskPct     float64 `json:"at_risk_pct"`
	GraduationPct float64 `json:"graduation_pct"`
	Income        float64 `json:"contract_income"`
}

type DistributionItem struct {
	Label string  `json:"label"`
	Value float64 `json:"value"`
}

type TimeSeriesPoint struct {
	Label string  `json:"label"`
	Value float64 `json:"value"`
}

type HeatmapCell struct {
	Department string  `json:"department"`
	CourseYear int     `json:"course_year"`
	AvgGPA     float64 `json:"avg_gpa"`
	DropoutPct float64 `json:"dropout_pct"`
}

type TopItem struct {
	Label string  `json:"label"`
	Value float64 `json:"value"`
	Extra string  `json:"extra,omitempty"`
}

type DropoutRisk struct {
	StudentID   int     `json:"student_id"`
	FullName    string  `json:"full_name"`
	Initials    string  `json:"initials"`
	Probability float64 `json:"probability"`
	Label       string  `json:"label"`
	AvgGPA      float64 `json:"avg_gpa"`
	FailPct     float64 `json:"fail_pct"`
	Semesters   int     `json:"semesters"`
}

type EnrollmentForecastPoint struct {
	Period string  `json:"period"`
	Value  float64 `json:"value"`
}

type EnrollmentForecastSeries struct {
	Model  string                    `json:"model"`
	Points []EnrollmentForecastPoint `json:"points"`
}

type AdmissionForecastResponse struct {
	ForecastScore        float64 `json:"forecast_score"`
	AdmissionProbability float64 `json:"admission_probability"`
	TrendGrowth          float64 `json:"trend_growth"`
	CompetitionRatio     float64 `json:"competition_ratio"`
	HistoricalVolatility float64 `json:"historical_volatility"`
	SubjectWeightDynamic float64 `json:"subject_weight_dynamic"`
	RegionalCoefficient  float64 `json:"regional_coefficient"`
	ConfidenceIndex      float64 `json:"confidence_index"`
}

type SemesterMetric struct {
	Label   string  `json:"label"`
	AvgGPA  float64 `json:"avg_gpa"`
	FailPct float64 `json:"fail_pct"`
}

type CohortItem struct {
	Label     string `json:"label"`
	Total     int    `json:"total"`
	Active    int    `json:"active"`
	Graduated int    `json:"graduated"`
	Dropped   int    `json:"dropped"`
}

type StudentMark struct {
	SemesterID   int     `json:"semester_id"`
	AcademicYear string  `json:"academic_year"`
	SemesterNo   int     `json:"semester_no"`
	StudyYear    int     `json:"study_year"`
	SubjectID    int     `json:"subject_id"`
	SubjectName  string  `json:"subject_name"`
	Credits      int     `json:"credits"`
	LetterGrade  string  `json:"letter_grade"`
	Points       float64 `json:"points"`
}

type StudentProfile struct {
	StudentID       int           `json:"student_id"`
	FullName        string        `json:"full_name"`
	Status          string        `json:"status"`
	EducationType   string        `json:"education_type"`
	EducationForm   string        `json:"education_form"`
	FacultyID       int           `json:"faculty_id"`
	FacultyName     string        `json:"faculty_name"`
	DepartmentID    int           `json:"department_id"`
	DepartmentName  string        `json:"department_name"`
	SpecialityID    int           `json:"speciality_id"`
	SpecialityCode  string        `json:"speciality_code"`
	SpecialityName  string        `json:"speciality_name"`
	AvgGPA          float64       `json:"avg_gpa"`
	FailPct         float64       `json:"fail_pct"`
	Semesters       int           `json:"semesters"`
	RiskProbability float64       `json:"risk_probability"`
	RiskLabel       string        `json:"risk_label"`
	Marks           []StudentMark `json:"marks"`
}

type CreateStudentRequest struct {
	StudentID     int    `json:"student_id"`
	FullName      string `json:"full_name"`
	Status        string `json:"status"`
	EducationType string `json:"education_type"`
	EducationForm string `json:"education_form"`
	SpecialityID  int    `json:"speciality_id"`
}

type CreateStudentMarkRequest struct {
	StudentID   int    `json:"student_id"`
	SubjectID   int    `json:"subject_id"`
	SemesterID  int    `json:"semester_id"`
	LetterGrade string `json:"letter_grade"`
}
