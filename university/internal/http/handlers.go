package http

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"university-analytics/internal/auth"
	"university-analytics/internal/models"
	"university-analytics/internal/services"
	"university-analytics/internal/utils"
)

func (s *Server) handleLogin(c *gin.Context) {
	var req models.LoginRequest
	if !utils.BindJSON(c, &req) {
		return
	}

	user, err := s.Users.FindByUsername(req.Username)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.JSONError(c, http.StatusUnauthorized, "invalid_credentials", "invalid username or password")
			return
		}
		utils.JSONError(c, http.StatusInternalServerError, "db_error", err.Error())
		return
	}

	if user.Password != req.Password {
		utils.JSONError(c, http.StatusUnauthorized, "invalid_credentials", "invalid username or password")
		return
	}

	claims := auth.Claims{
		UserID:       user.ID,
		Role:         user.Role,
		FacultyID:    user.FacultyID,
		DepartmentID: user.DepartmentID,
	}

	token, err := auth.GenerateToken(s.Config.JWTSecret, claims, tokenTTL())
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "token_error", err.Error())
		return
	}

	c.JSON(http.StatusOK, models.LoginResponse{Token: token})
}

func (s *Server) handleFaculties(c *gin.Context) {
	items, err := s.Meta.Faculties()
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "db_error", err.Error())
		return
	}
	c.JSON(http.StatusOK, items)
}

func (s *Server) handleAdmissionForecast(c *gin.Context) {
	latest := parseFloat(c.DefaultQuery("latest_test_score", "0"), 0)
	prev := parseFloat(c.DefaultQuery("previous_test_score", "0"), 0)
	apps := parseInt(c.DefaultQuery("applications_count", "0"))
	seats := parseInt(c.DefaultQuery("seats_count", "1"))
	histVol := parseFloat(c.DefaultQuery("historical_volatility", "0"), 0)
	subjW := parseFloat(c.DefaultQuery("subject_weight_dynamic", "1"), 1)
	regCoef := parseFloat(c.DefaultQuery("regional_coefficient", "1"), 1)
	confIdx := parseFloat(c.DefaultQuery("confidence_index", "0"), 0)
	threshold := parseFloat(c.DefaultQuery("passing_threshold", "65"), 65)
	histScores := parseCSVFloats(c.Query("historical_pass_scores"))

	res := s.Forecast.AdmissionForecast(services.AdmissionForecastParams{
		LatestTestScore:      latest,
		PreviousTestScore:    prev,
		ApplicationsCount:    apps,
		SeatsCount:           seats,
		HistoricalPassScores: histScores,
		HistoricalVolatility: histVol,
		SubjectWeightDynamic: subjW,
		RegionalCoefficient:  regCoef,
		ConfidenceIndex:      confIdx,
		PassingThreshold:     threshold,
	})
	c.JSON(http.StatusOK, res)
}

func (s *Server) handleDepartments(c *gin.Context) {
	facultyID := parseInt(c.Query("faculty_id"))
	items, err := s.Meta.Departments(facultyID)
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "db_error", err.Error())
		return
	}
	c.JSON(http.StatusOK, items)
}

func (s *Server) handleGroups(c *gin.Context) {
	deptID := parseInt(c.Query("department_id"))
	items, err := s.Meta.Groups(deptID)
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "db_error", err.Error())
		return
	}
	c.JSON(http.StatusOK, items)
}

func (s *Server) handleSubjects(c *gin.Context) {
	items, err := s.Meta.Subjects()
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "db_error", err.Error())
		return
	}
	c.JSON(http.StatusOK, items)
}

func (s *Server) handleSemesters(c *gin.Context) {
	items, err := s.Meta.Semesters()
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "db_error", err.Error())
		return
	}
	c.JSON(http.StatusOK, items)
}

func (s *Server) handleKPI(c *gin.Context) {
	filters := parseFilters(c)
	res, err := s.Analytics.KPI(filters, s.Config.DefaultRiskThr)
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "analytics_error", err.Error())
		return
	}
	c.JSON(http.StatusOK, res)
}

func (s *Server) handleDistribution(c *gin.Context) {
	filters := parseFilters(c)
	by := c.DefaultQuery("by", "faculty")
	items, err := s.Analytics.Distribution(filters, by)
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "analytics_error", err.Error())
		return
	}
	c.JSON(http.StatusOK, items)
}

func (s *Server) handleTimeseries(c *gin.Context) {
	filters := parseFilters(c)
	metric := c.DefaultQuery("metric", "admissions")
	items, err := s.Analytics.TimeSeries(filters, metric)
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "analytics_error", err.Error())
		return
	}
	c.JSON(http.StatusOK, items)
}

func (s *Server) handleHeatmap(c *gin.Context) {
	filters := parseFilters(c)
	items, err := s.Analytics.Heatmap(filters)
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "analytics_error", err.Error())
		return
	}
	c.JSON(http.StatusOK, items)
}

func (s *Server) handleTop(c *gin.Context) {
	filters := parseFilters(c)
	typeParam := c.DefaultQuery("type", "faculties_gpa")
	items, err := s.Analytics.TopList(filters, typeParam)
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "analytics_error", err.Error())
		return
	}
	c.JSON(http.StatusOK, items)
}

func (s *Server) handleSemesterMetrics(c *gin.Context) {
	filters := parseFilters(c)
	items, err := s.Analytics.SemesterMetrics(filters)
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "analytics_error", err.Error())
		return
	}
	c.JSON(http.StatusOK, items)
}

func (s *Server) handleCohorts(c *gin.Context) {
	filters := parseFilters(c)
	items, err := s.Analytics.Cohorts(filters)
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "analytics_error", err.Error())
		return
	}
	c.JSON(http.StatusOK, items)
}

func (s *Server) handleDropoutForecast(c *gin.Context) {
	filters := parseFilters(c)
	items, err := s.Forecast.DropoutRisk(filters)
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "forecast_error", err.Error())
		return
	}
	c.JSON(http.StatusOK, items)
}

func (s *Server) handleEnrollmentForecast(c *gin.Context) {
	facultyID := parseInt(c.Query("faculty_id"))
	horizon := parseInt(c.DefaultQuery("horizon", "6"))
	items, err := s.Forecast.EnrollmentForecast(facultyID, horizon)
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "forecast_error", err.Error())
		return
	}
	c.JSON(http.StatusOK, items)
}

func (s *Server) handleEnrollmentForecastModels(c *gin.Context) {
	facultyID := parseInt(c.Query("faculty_id"))
	horizon := parseInt(c.DefaultQuery("horizon", "6"))
	historyWindow := parseInt(c.DefaultQuery("history_window", "6"))
	maWindow := parseInt(c.DefaultQuery("ma_window", "3"))
	seasonalLag := parseInt(c.DefaultQuery("seasonal_lag", "2"))
	alpha, _ := strconv.ParseFloat(c.DefaultQuery("alpha", "0.4"), 64)
	raw := strings.TrimSpace(c.Query("models"))
	var modelsList []string
	if raw != "" {
		modelsList = strings.Split(raw, ",")
	}

	params := services.EnrollmentForecastParams{
		Horizon:       horizon,
		HistoryWindow: historyWindow,
		MAWindow:      maWindow,
		Alpha:         alpha,
		SeasonalLag:   seasonalLag,
	}
	items, err := s.Forecast.EnrollmentForecastModels(facultyID, modelsList, params)
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "forecast_error", err.Error())
		return
	}
	c.JSON(http.StatusOK, items)
}

func (s *Server) handleStudentProfile(c *gin.Context) {
	studentID, err := strconv.Atoi(c.Param("id"))
	if err != nil || studentID <= 0 {
		utils.JSONError(c, http.StatusBadRequest, "bad_request", "invalid student id")
		return
	}

	profile, err := s.Forecast.StudentProfile(studentID)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.JSONError(c, http.StatusNotFound, "not_found", "student not found")
			return
		}
		utils.JSONError(c, http.StatusInternalServerError, "db_error", err.Error())
		return
	}
	c.JSON(http.StatusOK, profile)
}

func (s *Server) handleCreateStudent(c *gin.Context) {
	var req models.CreateStudentRequest
	if !utils.BindJSON(c, &req) {
		return
	}

	if req.StudentID <= 0 || req.FullName == "" || req.Status == "" || req.SpecialityID <= 0 {
		utils.JSONError(c, http.StatusBadRequest, "bad_request", "student_id, full_name, status, speciality_id are required")
		return
	}
	if req.EducationType == "" {
		req.EducationType = "пулакӣ"
	}
	if req.EducationForm == "" {
		req.EducationForm = "рӯзона"
	}

	if err := s.Data.CreateStudent(req); err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "db_error", err.Error())
		return
	}
	c.JSON(http.StatusCreated, gin.H{"ok": true})
}

func (s *Server) handleCreateStudentMark(c *gin.Context) {
	var req models.CreateStudentMarkRequest
	if !utils.BindJSON(c, &req) {
		return
	}
	if req.StudentID <= 0 || req.SubjectID <= 0 || req.SemesterID <= 0 || req.LetterGrade == "" {
		utils.JSONError(c, http.StatusBadRequest, "bad_request", "student_id, subject_id, semester_id, letter_grade are required")
		return
	}

	if err := s.Data.CreateStudentMark(req); err != nil {
		utils.JSONError(c, http.StatusInternalServerError, "db_error", err.Error())
		return
	}
	c.JSON(http.StatusCreated, gin.H{"ok": true})
}

func parseFloat(raw string, def float64) float64 {
	v, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil {
		return def
	}
	return v
}

func parseCSVFloats(raw string) []float64 {
	txt := strings.TrimSpace(raw)
	if txt == "" {
		return nil
	}
	parts := strings.Split(txt, ",")
	out := make([]float64, 0, len(parts))
	for _, p := range parts {
		v, err := strconv.ParseFloat(strings.TrimSpace(p), 64)
		if err != nil {
			continue
		}
		out = append(out, v)
	}
	return out
}
