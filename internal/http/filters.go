package http

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"university-analytics/internal/repos"
)

func parseFilters(c *gin.Context) repos.Filters {
	groupID := parseInt(c.Query("group_id"))
	specialityID := parseInt(c.Query("speciality_id"))
	if specialityID > 0 {
		groupID = specialityID
	}

	return repos.Filters{
		Year:          parseInt(c.Query("year")),
		Semester:      parseInt(c.Query("semester")),
		FacultyID:     parseInt(c.Query("faculty_id")),
		DepartmentID:  parseInt(c.Query("department_id")),
		GroupID:       groupID,
		CourseYear:    parseInt(c.Query("course_year")),
		EducationForm: c.Query("education_form"),
		Status:        c.Query("status"),
	}
}

func parseInt(v string) int {
	if v == "" {
		return 0
	}
	iv, err := strconv.Atoi(v)
	if err != nil {
		return 0
	}
	return iv
}
