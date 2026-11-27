package http

import (
	"database/sql"
	"time"

	"github.com/gin-gonic/gin"
	"university-analytics/internal/auth"
	"university-analytics/internal/config"
	"university-analytics/internal/repos"
	"university-analytics/internal/services"
)

type Server struct {
	DB        *sql.DB
	Config    config.Config
	Router    *gin.Engine
	Meta      *repos.MetaRepo
	Users     *repos.UserRepo
	Data      *repos.DataRepo
	Forecast  *services.ForecastService
	Analytics *services.AnalyticsService
}

func NewServer(db *sql.DB, cfg config.Config) *Server {
	metaRepo := repos.NewMetaRepo(db)
	userRepo := repos.NewUserRepo(db)
	dataRepo := repos.NewDataRepo(db)
	forecast := services.NewForecastService(db)
	analytics := services.NewAnalyticsService(db, forecast)

	r := gin.Default()
	s := &Server{DB: db, Config: cfg, Router: r, Meta: metaRepo, Users: userRepo, Data: dataRepo, Forecast: forecast, Analytics: analytics}

	s.routes()
	return s
}

func (s *Server) routes() {
	s.Router.Static("/static", "./static")
	s.Router.GET("/", func(c *gin.Context) { c.File("./static/welcome.html") })
	s.Router.GET("/dashboard", func(c *gin.Context) { c.File("./static/index.html") })
	s.Router.GET("/dashboard/analytics", func(c *gin.Context) { c.Redirect(302, "/dashboard") })
	s.Router.GET("/dashboard/visualization", func(c *gin.Context) { c.Redirect(302, "/dashboard") })
	s.Router.GET("/dashboard/forecasting", func(c *gin.Context) { c.Redirect(302, "/dashboard") })
	s.Router.GET("/dashboard/risk", func(c *gin.Context) { c.Redirect(302, "/dashboard") })
	s.Router.GET("/dashboard/data", func(c *gin.Context) { c.Redirect(302, "/dashboard") })

	v1 := s.Router.Group("/api/v1")
	v1.POST("/auth/login", s.handleLogin)

	authMw := auth.Middleware(s.Config.JWTSecret)
	protected := v1.Group("", authMw)
	{
		protected.GET("/meta/faculties", s.handleFaculties)
		protected.GET("/meta/departments", s.handleDepartments)
		protected.GET("/meta/groups", s.handleGroups)
		protected.GET("/meta/specialities", s.handleGroups)
		protected.GET("/meta/subjects", s.handleSubjects)
		protected.GET("/meta/semesters", s.handleSemesters)
		protected.GET("/students/:id", s.handleStudentProfile)

		protected.GET("/dashboard/kpi", s.handleKPI)
		protected.GET("/dashboard/distribution", s.handleDistribution)
		protected.GET("/dashboard/timeseries", s.handleTimeseries)
		protected.GET("/dashboard/heatmap", s.handleHeatmap)
		protected.GET("/dashboard/top", s.handleTop)
		protected.GET("/dashboard/semester-metrics", s.handleSemesterMetrics)
		protected.GET("/dashboard/cohorts", s.handleCohorts)

		protected.GET("/forecast/dropout", s.handleDropoutForecast)
		protected.GET("/forecast/enrollment", s.handleEnrollmentForecast)
		protected.GET("/forecast/enrollment/models", s.handleEnrollmentForecastModels)
		protected.GET("/forecast/admission", s.handleAdmissionForecast)

		protected.POST("/data/students", s.handleCreateStudent)
		protected.POST("/data/marks", s.handleCreateStudentMark)
	}
}

func tokenTTL() time.Duration { return 12 * time.Hour }
