package services

import (
	"database/sql"
	"math"
	"math/rand"
	"sort"
	"strings"

	"university-analytics/internal/models"
	"university-analytics/internal/repos"
)

type ForecastService struct {
	db *sql.DB
}

type enrollmentPoint struct {
	Year     int
	Semester int
	Count    float64
	AvgGPA   float64
	FailRate float64
}

type EnrollmentForecastParams struct {
	Horizon       int
	HistoryWindow int
	MAWindow      int
	Alpha         float64
	SeasonalLag   int
}

type AdmissionForecastParams struct {
	LatestTestScore      float64
	PreviousTestScore    float64
	ApplicationsCount    int
	SeatsCount           int
	HistoricalPassScores []float64
	HistoricalVolatility float64
	SubjectWeightDynamic float64
	RegionalCoefficient  float64
	ConfidenceIndex      float64
	PassingThreshold     float64
}

func NewForecastService(db *sql.DB) *ForecastService {
	return &ForecastService{db: db}
}

type studentAgg struct {
	ID        int
	FullName  string
	Semesters []semesterAgg
}

type semesterAgg struct {
	Year      int
	Semester  int
	AvgPoints float64
	FailRate  float64
}

func (s *ForecastService) DropoutRisk(filters repos.Filters) ([]models.DropoutRisk, error) {
	args := []any{}
	whereTree, args := filters.WhereClause("speciality", args)
	whereStudent, args := filters.StudentWhereClause(args)

	query := `
SELECT students.student_id,
       students.full_name,
       CAST(SUBSTRING_INDEX(sem.academic_year, '-', 1) AS UNSIGNED) AS academic_year_num,
       sem.semester_no,
       AVG(gp.points) AS avg_points,
       AVG(CASE WHEN sm.letter_grade='F' THEN 1 ELSE 0 END) AS fail_rate
FROM students
JOIN speciality ON students.speciality_id = speciality.speciality_id
JOIN departments ON speciality.department_id = departments.department_id
JOIN faculties ON departments.faculty_id = faculties.faculty_id
LEFT JOIN student_mark sm ON sm.student_id = students.student_id
LEFT JOIN semesters sem ON sem.semester_id = sm.semester_id
LEFT JOIN grade_points gp ON gp.letter_grade = sm.letter_grade
WHERE ` + whereTree + ` AND ` + whereStudent + `
GROUP BY students.student_id, students.full_name, academic_year_num, sem.semester_no
ORDER BY students.student_id, academic_year_num, sem.semester_no`

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	m := map[int]*studentAgg{}
	for rows.Next() {
		var id int
		var fullName sql.NullString
		var year, semester sql.NullInt32
		var avgPoints, failRate sql.NullFloat64
		if err := rows.Scan(&id, &fullName, &year, &semester, &avgPoints, &failRate); err != nil {
			return nil, err
		}
		if m[id] == nil {
			name := ""
			if fullName.Valid {
				name = fullName.String
			}
			m[id] = &studentAgg{ID: id, FullName: name}
		}
		if year.Valid && semester.Valid {
			m[id].Semesters = append(m[id].Semesters, semesterAgg{
				Year:      int(year.Int32),
				Semester:  int(semester.Int32),
				AvgPoints: avgPoints.Float64,
				FailRate:  failRate.Float64,
			})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	out := make([]models.DropoutRisk, 0, len(m))
	for _, sa := range m {
		sort.Slice(sa.Semesters, func(i, j int) bool {
			if sa.Semesters[i].Year == sa.Semesters[j].Year {
				return sa.Semesters[i].Semester < sa.Semesters[j].Semester
			}
			return sa.Semesters[i].Year < sa.Semesters[j].Year
		})

		avgPoints, failRate, trend := aggregateStudent(sa.Semesters)
		score := riskScore(avgPoints, failRate, trend)
		label := riskLabel(score)
		if len(sa.Semesters) == 0 {
			score = 0
			label = "unknown"
			avgPoints = 0
			failRate = 0
		}

		out = append(out, models.DropoutRisk{
			StudentID:   sa.ID,
			FullName:    sa.FullName,
			Initials:    initials(sa.FullName),
			Probability: round(score, 3),
			Label:       label,
			AvgGPA:      round(avgPoints, 2),
			FailPct:     round(failRate*100, 1),
			Semesters:   len(sa.Semesters),
		})
	}

	priority := func(label string) int {
		switch label {
		case "high":
			return 4
		case "medium":
			return 3
		case "low":
			return 2
		default:
			return 1
		}
	}

	sort.Slice(out, func(i, j int) bool {
		pi := priority(out[i].Label)
		pj := priority(out[j].Label)
		if pi == pj {
			if out[i].Probability == out[j].Probability {
				return out[i].StudentID < out[j].StudentID
			}
			return out[i].Probability > out[j].Probability
		}
		return pi > pj
	})
	return out, nil
}

func aggregateStudent(sem []semesterAgg) (avgPoints, failRate, trend float64) {
	if len(sem) == 0 {
		return 0, 0, 0
	}
	for _, s := range sem {
		avgPoints += s.AvgPoints
		failRate += s.FailRate
	}
	avgPoints = avgPoints / float64(len(sem))
	failRate = failRate / float64(len(sem))
	if len(sem) >= 2 {
		trend = sem[len(sem)-1].AvgPoints - sem[len(sem)-2].AvgPoints
	}
	return
}

func riskScore(avgPoints, failRate, trend float64) float64 {
	score := 0.1
	if avgPoints < 2.5 {
		score += (2.5 - avgPoints) / 2.5 * 0.45
	}
	if failRate > 0 {
		score += math.Min(failRate, 1) * 0.35
	}
	if trend < 0 {
		score += math.Min(math.Abs(trend)/1.5, 1) * 0.1
	}
	if score > 1 {
		score = 1
	}
	if score < 0 {
		score = 0
	}
	return score
}

func riskLabel(score float64) string {
	if score < 0.4 {
		return "low"
	}
	if score < 0.7 {
		return "medium"
	}
	return "high"
}

func (s *ForecastService) EnrollmentForecast(facultyID, horizon int) ([]models.EnrollmentForecastPoint, error) {
	params := EnrollmentForecastParams{Horizon: horizon}
	params = normalizeForecastParams(params)
	series, err := s.EnrollmentForecastModels(facultyID, []string{"linear_regression"}, params)
	if err != nil {
		return nil, err
	}
	if len(series) == 0 {
		return []models.EnrollmentForecastPoint{}, nil
	}
	return series[0].Points, nil
}

func (s *ForecastService) EnrollmentForecastModels(facultyID int, requested []string, params EnrollmentForecastParams) ([]models.EnrollmentForecastSeries, error) {
	params = normalizeForecastParams(params)

	points, err := s.enrollmentHistory(facultyID)
	if err != nil {
		return nil, err
	}
	if len(points) == 0 {
		return []models.EnrollmentForecastSeries{}, nil
	}

	modelsToRun := normalizeForecastModels(requested)
	if len(modelsToRun) == 0 {
		modelsToRun = []string{"linear_regression"}
	}

	lastPeriod := points[len(points)-1].Year*10 + points[len(points)-1].Semester
	out := make([]models.EnrollmentForecastSeries, 0, len(modelsToRun))
	for _, modelName := range modelsToRun {
		var values []float64
		switch modelName {
		case "moving_average":
			values = forecastMovingAverage(points, params.Horizon, params.MAWindow)
		case "exp_smoothing":
			values = forecastExpSmoothing(points, params.Horizon, params.Alpha)
		case "seasonal_naive":
			values = forecastSeasonalNaive(points, params.Horizon, params.SeasonalLag)
		case "ridge_regression":
			values = forecastRidge(points, params.Horizon, params.HistoryWindow, 1.75)
		case "random_forest":
			values = forecastRandomForestLike(points, params.Horizon, params.HistoryWindow, params.SeasonalLag)
		case "poly_trend":
			values = forecastPolyTrend(points, params.Horizon, params.HistoryWindow)
		default:
			values = forecastLinear(points, params.Horizon, params.HistoryWindow)
			modelName = "linear_regression"
		}
		values = stabilizeForecast(values, points)

		forecastPoints := make([]models.EnrollmentForecastPoint, 0, params.Horizon)
		for i := 1; i <= params.Horizon; i++ {
			period := advancePeriod(lastPeriod, i)
			y := period / 10
			sem := period % 10
			v := values[i-1]
			if v < 0 {
				v = 0
			}
			forecastPoints = append(forecastPoints, models.EnrollmentForecastPoint{
				Period: formatPeriod(y, sem),
				Value:  round(v, 1),
			})
		}

		out = append(out, models.EnrollmentForecastSeries{Model: modelName, Points: forecastPoints})
	}
	return out, nil
}

func (s *ForecastService) enrollmentHistory(facultyID int) ([]enrollmentPoint, error) {
	args := []any{}
	where := "1=1"
	if facultyID > 0 {
		where = "faculties.faculty_id = ?"
		args = append(args, facultyID)
	}

	query := `
SELECT CAST(SUBSTRING_INDEX(sem.academic_year, '-', 1) AS UNSIGNED) AS y,
       sem.semester_no AS s,
       COUNT(DISTINCT sm.student_id) AS cnt,
       AVG(gp.points) AS avg_gpa,
       AVG(CASE WHEN sm.letter_grade='F' THEN 1 ELSE 0 END) AS fail_rate
FROM student_mark sm
JOIN semesters sem ON sem.semester_id = sm.semester_id
JOIN students ON students.student_id = sm.student_id
JOIN speciality ON students.speciality_id = speciality.speciality_id
JOIN departments ON speciality.department_id = departments.department_id
JOIN faculties ON departments.faculty_id = faculties.faculty_id
LEFT JOIN grade_points gp ON gp.letter_grade = sm.letter_grade
WHERE ` + where + `
GROUP BY y, s
ORDER BY y, s`

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	points := []enrollmentPoint{}
	for rows.Next() {
		var p enrollmentPoint
		if err := rows.Scan(&p.Year, &p.Semester, &p.Count, &p.AvgGPA, &p.FailRate); err != nil {
			return nil, err
		}
		points = append(points, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return points, nil
}

func forecastLinear(points []enrollmentPoint, horizon int, historyWindow int) []float64 {
	if historyWindow <= 0 {
		historyWindow = 6
	}
	if historyWindow > len(points) {
		historyWindow = len(points)
	}
	start := 0
	if len(points) > historyWindow {
		start = len(points) - historyWindow
	}
	series := points[start:]

	var sumX, sumY, sumXY, sumX2 float64
	for i, p := range series {
		x := float64(i)
		y := p.Count
		sumX += x
		sumY += y
		sumXY += x * y
		sumX2 += x * x
	}
	n := float64(len(series))
	slope := 0.0
	intercept := series[0].Count
	den := n*sumX2 - sumX*sumX
	if den != 0 {
		slope = (n*sumXY - sumX*sumY) / den
		intercept = (sumY - slope*sumX) / n
	}

	out := make([]float64, 0, horizon)
	for i := 1; i <= horizon; i++ {
		val := intercept + slope*float64(len(series)-1+i)
		out = append(out, val)
	}
	return out
}

func forecastMovingAverage(points []enrollmentPoint, horizon int, window int) []float64 {
	if window <= 0 {
		window = 3
	}
	if len(points) < window {
		window = len(points)
	}
	if window == 0 {
		return make([]float64, horizon)
	}
	sum := 0.0
	for _, p := range points[len(points)-window:] {
		sum += p.Count
	}
	avg := sum / float64(window)
	drift := signalDrift(points)
	out := make([]float64, 0, horizon)
	for i := 0; i < horizon; i++ {
		out = append(out, avg+drift*float64(i+1)*0.35)
	}
	return out
}

func forecastExpSmoothing(points []enrollmentPoint, horizon int, alpha float64) []float64 {
	if len(points) == 0 {
		return make([]float64, horizon)
	}
	if alpha <= 0 || alpha >= 1 {
		alpha = 0.4
	}
	level := points[0].Count
	for i := 1; i < len(points); i++ {
		level = alpha*points[i].Count + (1-alpha)*level
	}
	drift := signalDrift(points)
	out := make([]float64, 0, horizon)
	for i := 0; i < horizon; i++ {
		out = append(out, level+drift*float64(i+1)*0.55)
	}
	return out
}

func forecastSeasonalNaive(points []enrollmentPoint, horizon int, seasonalLag int) []float64 {
	out := make([]float64, 0, horizon)
	if len(points) == 0 {
		return make([]float64, horizon)
	}
	if seasonalLag <= 0 {
		seasonalLag = 2
	}
	if len(points) < seasonalLag {
		last := points[len(points)-1].Count
		drift := signalDrift(points)
		for i := 0; i < horizon; i++ {
			out = append(out, last+drift*float64(i+1)*0.25)
		}
		return out
	}

	drift := signalDrift(points)
	buf := make([]float64, 0, len(points)+horizon)
	for _, p := range points {
		buf = append(buf, p.Count)
	}
	for i := 0; i < horizon; i++ {
		idx := len(buf) - seasonalLag
		v := buf[idx]
		next := v + drift*float64(i+1)*0.2
		buf = append(buf, next)
		out = append(out, next)
	}
	return out
}

func forecastRidge(points []enrollmentPoint, horizon int, historyWindow int, lambda float64) []float64 {
	if historyWindow <= 0 {
		historyWindow = 6
	}
	if historyWindow > len(points) {
		historyWindow = len(points)
	}
	start := 0
	if len(points) > historyWindow {
		start = len(points) - historyWindow
	}
	series := points[start:]
	if len(series) == 0 {
		return make([]float64, horizon)
	}

	var sumX, sumY float64
	for i, p := range series {
		sumX += float64(i)
		sumY += p.Count
	}
	n := float64(len(series))
	meanX := sumX / n
	meanY := sumY / n

	var covXY, varX float64
	for i, p := range series {
		dx := float64(i) - meanX
		dy := p.Count - meanY
		covXY += dx * dy
		varX += dx * dx
	}
	slope := 0.0
	if varX+lambda != 0 {
		slope = covXY / (varX + lambda)
	}
	intercept := meanY - slope*meanX
	penalty := 1 - math.Min(0.35, averageFail(points)*0.6)
	slope = slope * penalty

	out := make([]float64, 0, horizon)
	for i := 1; i <= horizon; i++ {
		x := float64(len(series)-1 + i)
		out = append(out, intercept+slope*x)
	}
	return out
}

func forecastPolyTrend(points []enrollmentPoint, horizon int, historyWindow int) []float64 {
	if historyWindow <= 0 {
		historyWindow = 8
	}
	if historyWindow > len(points) {
		historyWindow = len(points)
	}
	start := 0
	if len(points) > historyWindow {
		start = len(points) - historyWindow
	}
	series := points[start:]
	if len(series) < 3 {
		return forecastLinear(points, horizon, historyWindow)
	}

	// Robust trend: linear baseline + bounded quadratic curvature from second differences.
	lin := forecastLinear(points, horizon, historyWindow)
	if len(lin) == 0 {
		return lin
	}
	curv := 0.0
	if len(series) >= 3 {
		cnt := 0
		for i := 2; i < len(series); i++ {
			d2 := series[i].Count - 2*series[i-1].Count + series[i-2].Count
			curv += d2
			cnt++
		}
		if cnt > 0 {
			curv = curv / float64(cnt)
		}
	}
	// Keep curvature small to avoid exploding forecasts.
	curv = clamp(curv, -8, 8)

	out := make([]float64, 0, horizon)
	drift := signalDrift(points)
	for i := 1; i <= horizon; i++ {
		quad := curv * float64(i*i) * 0.12
		out = append(out, lin[i-1]+quad+drift*float64(i)*0.18)
	}
	return out
}

func forecastRandomForestLike(points []enrollmentPoint, horizon int, historyWindow int, seasonalLag int) []float64 {
	if historyWindow <= 0 {
		historyWindow = 8
	}
	if historyWindow > len(points) {
		historyWindow = len(points)
	}
	start := 0
	if len(points) > historyWindow {
		start = len(points) - historyWindow
	}
	series := points[start:]
	if len(series) == 0 {
		return make([]float64, horizon)
	}
	if seasonalLag <= 0 {
		seasonalLag = 2
	}

	rng := rand.New(rand.NewSource(int64(len(points)*37 + historyWindow*13 + seasonalLag)))
	treeCount := 31
	acc := make([]float64, horizon)

	for t := 0; t < treeCount; t++ {
		w := 3 + rng.Intn(max(1, len(series)-2))
		if w > len(series) {
			w = len(series)
		}
		st := len(series) - w
		if st > 0 {
			st = rng.Intn(st + 1)
		}
		sub := series[st : st+w]
		base := sub[len(sub)-1].Count
		slope := 0.0
		if len(sub) > 1 {
			slope = (sub[len(sub)-1].Count - sub[0].Count) / float64(len(sub)-1)
		}
		for i := 0; i < horizon; i++ {
			seasonAdj := 0.0
			if len(series) >= seasonalLag {
				ref := len(series) - seasonalLag + (i % seasonalLag)
				if ref >= len(series) {
					ref = len(series) - 1
				}
				seasonAdj = (series[ref].Count - base) * 0.25
			}
			gpaBoost := (averageGPA(sub) - 2.0) * 28
			failPenalty := averageFail(sub) * 35
			val := base + slope*float64(i+1) + seasonAdj + gpaBoost - failPenalty
			acc[i] += val
		}
	}

	out := make([]float64, horizon)
	for i := range acc {
		out[i] = acc[i] / float64(treeCount)
	}
	return out
}

func averageGPA(points []enrollmentPoint) float64 {
	if len(points) == 0 {
		return 0
	}
	sum := 0.0
	for _, p := range points {
		sum += p.AvgGPA
	}
	return sum / float64(len(points))
}

func averageFail(points []enrollmentPoint) float64 {
	if len(points) == 0 {
		return 0
	}
	sum := 0.0
	for _, p := range points {
		sum += p.FailRate
	}
	return sum / float64(len(points))
}

func signalDrift(points []enrollmentPoint) float64 {
	if len(points) < 2 {
		return 0
	}
	first := points[0]
	last := points[len(points)-1]
	gpaDelta := last.AvgGPA - first.AvgGPA
	failDelta := last.FailRate - first.FailRate
	countDelta := (last.Count - first.Count) / math.Max(1, float64(len(points)-1))
	return countDelta*0.15 + gpaDelta*12 - failDelta*22
}

func stabilizeForecast(values []float64, history []enrollmentPoint) []float64 {
	if len(values) == 0 || len(history) == 0 {
		return values
	}
	last := history[len(history)-1].Count
	minHist := history[0].Count
	maxHist := history[0].Count
	avgStep := 0.0
	stepN := 0
	for i := 1; i < len(history); i++ {
		d := history[i].Count - history[i-1].Count
		avgStep += math.Abs(d)
		stepN++
		if history[i].Count < minHist {
			minHist = history[i].Count
		}
		if history[i].Count > maxHist {
			maxHist = history[i].Count
		}
	}
	if stepN > 0 {
		avgStep = avgStep / float64(stepN)
	}
	maxStep := math.Max(40, avgStep*2.2)
	lo := math.Max(0, minHist*0.6)
	hi := math.Max(last*1.8, maxHist*1.6)

	out := make([]float64, len(values))
	prev := last
	for i, v := range values {
		if v < lo {
			v = lo
		}
		if v > hi {
			v = hi
		}
		delta := v - prev
		if delta > maxStep {
			v = prev + maxStep
		}
		if delta < -maxStep {
			v = prev - maxStep
		}
		out[i] = v
		prev = v
	}
	return out
}

func normalizeForecastParams(p EnrollmentForecastParams) EnrollmentForecastParams {
	if p.Horizon <= 0 {
		p.Horizon = 6
	}
	if p.Horizon > 24 {
		p.Horizon = 24
	}
	if p.HistoryWindow <= 0 {
		p.HistoryWindow = 6
	}
	if p.HistoryWindow > 24 {
		p.HistoryWindow = 24
	}
	if p.MAWindow <= 0 {
		p.MAWindow = 3
	}
	if p.MAWindow > 12 {
		p.MAWindow = 12
	}
	if p.Alpha <= 0 || p.Alpha >= 1 {
		p.Alpha = 0.4
	}
	if p.SeasonalLag <= 0 {
		p.SeasonalLag = 2
	}
	if p.SeasonalLag > 12 {
		p.SeasonalLag = 12
	}
	return p
}

func normalizeForecastModels(raw []string) []string {
	seen := map[string]struct{}{}
	out := []string{}
	for _, item := range raw {
		key := strings.TrimSpace(strings.ToLower(item))
		if key == "" {
			continue
		}
		switch key {
		case "linear", "linear_regression", "linreg":
			key = "linear_regression"
		case "moving_average", "ma", "avg":
			key = "moving_average"
		case "exp_smoothing", "exponential_smoothing", "ses":
			key = "exp_smoothing"
		case "seasonal_naive", "snaive":
			key = "seasonal_naive"
		case "ridge", "ridge_regression":
			key = "ridge_regression"
		case "random_forest", "rf":
			key = "random_forest"
		case "poly_trend", "polynomial":
			key = "poly_trend"
		default:
			continue
		}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, key)
	}
	return out
}

func (s *ForecastService) AdmissionForecast(p AdmissionForecastParams) models.AdmissionForecastResponse {
	latest := clamp(p.LatestTestScore, 0, 100)
	prev := clamp(p.PreviousTestScore, 0, 100)
	trendGrowth := latest - prev

	apps := p.ApplicationsCount
	if apps < 0 {
		apps = 0
	}
	seats := p.SeatsCount
	if seats <= 0 {
		seats = 1
	}
	competitionRatio := float64(apps) / float64(seats)
	if competitionRatio <= 0 {
		competitionRatio = 1
	}

	historicalVolatility := p.HistoricalVolatility
	if historicalVolatility <= 0 && len(p.HistoricalPassScores) >= 2 {
		historicalVolatility = stddev(p.HistoricalPassScores)
	}
	if historicalVolatility < 0 {
		historicalVolatility = 0
	}

	subjectWeightDynamic := p.SubjectWeightDynamic
	if subjectWeightDynamic <= 0 {
		subjectWeightDynamic = 1
	}
	subjectWeightDynamic = clamp(subjectWeightDynamic, 0.5, 1.5)

	regionalCoefficient := p.RegionalCoefficient
	if regionalCoefficient <= 0 {
		regionalCoefficient = 1
	}
	regionalCoefficient = clamp(regionalCoefficient, 0.5, 1.5)

	confidenceIndex := p.ConfidenceIndex
	if confidenceIndex <= 0 {
		confidenceIndex = 1 / (1 + historicalVolatility/10)
	}
	confidenceIndex = clamp(confidenceIndex, 0, 1)

	threshold := p.PassingThreshold
	if threshold <= 0 {
		threshold = 65
	}
	threshold = clamp(threshold, 40, 95)

	academicScore := latest / 100
	trendScore := clamp(0.5+trendGrowth/40, 0, 1)
	competitionScore := clamp(1/(1+competitionRatio/2), 0, 1)
	volatilityScore := clamp(1-historicalVolatility/30, 0, 1)
	subjectScore := clamp((subjectWeightDynamic-0.5)/1.0, 0, 1)
	regionScore := clamp((regionalCoefficient-0.5)/1.0, 0, 1)
	confScore := confidenceIndex

	weighted := 0.40*academicScore +
		0.15*trendScore +
		0.12*competitionScore +
		0.10*volatilityScore +
		0.08*subjectScore +
		0.08*regionScore +
		0.07*confScore
	forecastScore := round(clamp(weighted*100, 0, 100), 2)

	z := (forecastScore - threshold) / 8
	prob := 1 / (1 + math.Exp(-z))
	prob = round(clamp(prob, 0, 1), 4)

	return models.AdmissionForecastResponse{
		ForecastScore:        forecastScore,
		AdmissionProbability: prob,
		TrendGrowth:          round(trendGrowth, 3),
		CompetitionRatio:     round(competitionRatio, 3),
		HistoricalVolatility: round(historicalVolatility, 3),
		SubjectWeightDynamic: round(subjectWeightDynamic, 3),
		RegionalCoefficient:  round(regionalCoefficient, 3),
		ConfidenceIndex:      round(confidenceIndex, 3),
	}
}

func stddev(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range values {
		sum += v
	}
	mean := sum / float64(len(values))
	varsq := 0.0
	for _, v := range values {
		d := v - mean
		varsq += d * d
	}
	return math.Sqrt(varsq / float64(len(values)))
}

func advancePeriod(period int, steps int) int {
	p := period
	for i := 0; i < steps; i++ {
		y := p / 10
		s := p % 10
		if s == 1 {
			s = 2
		} else {
			s = 1
			y++
		}
		p = y*10 + s
	}
	return p
}

func initials(fullName string) string {
	parts := strings.Fields(fullName)
	if len(parts) == 0 {
		return "N.A."
	}
	if len(parts) == 1 {
		r := []rune(parts[0])
		if len(r) == 0 {
			return "N.A."
		}
		return strings.ToUpper(string(r[0])) + "."
	}
	r1 := []rune(parts[0])
	r2 := []rune(parts[len(parts)-1])
	if len(r1) == 0 || len(r2) == 0 {
		return "N.A."
	}
	return strings.ToUpper(string(r1[0])) + "." + strings.ToUpper(string(r2[0])) + "."
}
