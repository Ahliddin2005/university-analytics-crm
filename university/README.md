# University Analytics Dashboard (MySQL)

Приложение работает с уже существующей БД MySQL и реальными данными.

## Требования
- Go 1.22+
- MySQL 8+
- В БД должны существовать таблицы:
  - `faculties`
  - `departments`
  - `speciality`
  - `students`
  - `subjects`
  - `semesters`
  - `grade_points`
  - `student_mark`
  - `users`

## Конфигурация
Файл `.env`:

```env
DATABASE_URL=root:@tcp(localhost:3306)/university_db?parseTime=true&multiStatements=true
JWT_SECRET=change-me
PORT=8080
DROPOUT_RISK_THRESHOLD=0.65
```

## Запуск
```bash
go run ./cmd/app
```

Приложение: `http://localhost:8080`

## Логин
Используются реальные пользователи из таблицы `users`.
Пример админа:
- `username`: `admin`
- `password`: `admin123`
- `role`: `admin`

## API
`POST /api/v1/auth/login`

`GET /api/v1/meta/faculties`
`GET /api/v1/meta/departments?faculty_id=`
`GET /api/v1/meta/groups?department_id=`
`GET /api/v1/meta/specialities?department_id=`

`GET /api/v1/dashboard/kpi?year=&semester=&faculty_id=&department_id=&speciality_id=&course_year=&education_form=&status=`
`GET /api/v1/dashboard/distribution?by=faculty|form|course`
`GET /api/v1/dashboard/timeseries?metric=admissions|dropouts&bucket=semester`
`GET /api/v1/dashboard/heatmap`
`GET /api/v1/dashboard/top?type=faculties_gpa|groups_risk|subjects_retakes`

`GET /api/v1/forecast/dropout`
`GET /api/v1/forecast/enrollment?faculty_id=&horizon=6`

Additional forecast endpoints:
GET /api/v1/forecast/enrollment/models?faculty_id=&horizon=6&models=linear_regression,moving_average&history_window=6&ma_window=3&alpha=0.4&seasonal_lag=2
GET /api/v1/forecast/admission?latest_test_score=78&previous_test_score=72&applications_count=1200&seats_count=300&historical_pass_scores=68,70,71,69,72&subject_weight_dynamic=1.05&regional_coefficient=0.97&confidence_index=0.81

