package services

import "testing"

func TestRiskLabel(t *testing.T) {
	cases := []struct {
		score float64
		want  string
	}{
		{0.1, "low"},
		{0.5, "medium"},
		{0.9, "high"},
	}
	for _, c := range cases {
		if got := riskLabel(c.score); got != c.want {
			t.Fatalf("riskLabel(%v)=%s, want %s", c.score, got, c.want)
		}
	}
}

func TestRiskScoreRange(t *testing.T) {
	score := riskScore(1.1, 0.4, -0.8)
	if score < 0 || score > 1 {
		t.Fatalf("score out of range: %v", score)
	}
}

func TestAdmissionForecastRange(t *testing.T) {
	s := &ForecastService{}
	res := s.AdmissionForecast(AdmissionForecastParams{
		LatestTestScore:      78,
		PreviousTestScore:    70,
		ApplicationsCount:    1200,
		SeatsCount:           300,
		HistoricalPassScores: []float64{68, 70, 71, 69, 72},
		SubjectWeightDynamic: 1.1,
		RegionalCoefficient:  0.95,
	})
	if res.ForecastScore < 0 || res.ForecastScore > 100 {
		t.Fatalf("forecast score out of range: %v", res.ForecastScore)
	}
	if res.AdmissionProbability < 0 || res.AdmissionProbability > 1 {
		t.Fatalf("probability out of range: %v", res.AdmissionProbability)
	}
}

func TestAdmissionTrendAffectsScore(t *testing.T) {
	s := &ForecastService{}
	base := AdmissionForecastParams{
		LatestTestScore:      75,
		ApplicationsCount:    1000,
		SeatsCount:           400,
		HistoricalPassScores: []float64{67, 68, 69, 70},
		SubjectWeightDynamic: 1,
		RegionalCoefficient:  1,
	}
	low := s.AdmissionForecast(AdmissionForecastParams{
		LatestTestScore:      base.LatestTestScore,
		PreviousTestScore:    80,
		ApplicationsCount:    base.ApplicationsCount,
		SeatsCount:           base.SeatsCount,
		HistoricalPassScores: base.HistoricalPassScores,
		SubjectWeightDynamic: base.SubjectWeightDynamic,
		RegionalCoefficient:  base.RegionalCoefficient,
	})
	high := s.AdmissionForecast(AdmissionForecastParams{
		LatestTestScore:      base.LatestTestScore,
		PreviousTestScore:    65,
		ApplicationsCount:    base.ApplicationsCount,
		SeatsCount:           base.SeatsCount,
		HistoricalPassScores: base.HistoricalPassScores,
		SubjectWeightDynamic: base.SubjectWeightDynamic,
		RegionalCoefficient:  base.RegionalCoefficient,
	})
	if high.ForecastScore <= low.ForecastScore {
		t.Fatalf("expected higher trend to increase score, got high=%v low=%v", high.ForecastScore, low.ForecastScore)
	}
}

func TestNormalizeForecastModels_Extended(t *testing.T) {
	got := normalizeForecastModels([]string{
		"linear_regression",
		"ridge",
		"rf",
		"polynomial",
		"moving_average",
	})
	if len(got) != 5 {
		t.Fatalf("expected 5 models, got %d: %#v", len(got), got)
	}
	want := map[string]bool{
		"linear_regression": true,
		"ridge_regression":  true,
		"random_forest":     true,
		"poly_trend":        true,
		"moving_average":    true,
	}
	for _, m := range got {
		if !want[m] {
			t.Fatalf("unexpected model: %s", m)
		}
	}
}
