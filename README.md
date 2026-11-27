# University Analytics & CRM Dashboard

A Go-based university analytics and management prototype that brings academic records, performance indicators and forecasting into a single web interface.

## Features
- KPI dashboards, faculty and department filters, distributions, time series and heatmaps.
- Student profiles, semester metrics and cohort analysis.
- Dropout risk indicators, enrollment forecasting and admission-score forecasting.
- Linear regression and moving-average forecasting methods.
- Student and mark entry endpoints, JWT authentication and role-related logic.

## Local demonstration

The author supplied screenshots and exported PDF reports from a running local instance using synthetic data. The interface is in Tajik.

- KPI dashboard: 3,800 example admissions, average GPA 2.14 and a displayed dropout rate of 10.87%.
- Visualizations: faculty comparisons, student status distributions, failure rates and risk by GPA range.
- Forecasting: comparison of forecast methods, scenario tables and semester trends.
- Student-level analytics: searchable risk list, individual academic record and GPA trend/forecast.
- Data entry: student and grade entry forms, with displayed validation rules.
- PDF export: analytics, visualization, forecasting, risk and data-entry reports.

These are illustrative outputs, not actual university results or validated predictions. The dashboard student count and cohort active count differ (2,648 vs. 2,629); metric definitions and repeated semester dropout counts require reconciliation before operational use. The screenshots and report gallery below document the local demonstration.

## Screenshots

### Academic KPI dashboard

![Academic KPI dashboard](docs/screenshots/02-kpi-dashboard.png)

Overview of example admissions, GPA, dropout and graduation indicators.

### Application entry and authentication

![Application entry and authentication](docs/screenshots/01-login.png)

Tajik-language landing page and sign-in interface.

### Cohort and department analysis

![Cohort and department analysis](docs/screenshots/03-cohort-analysis.png)

Comparison of subject GPA, department dropout indicators and cohort status.

### Student and grade management

![Student and grade management](docs/screenshots/04-data-entry.png)

Data entry forms and validation guidance.

### Student risk monitoring

![Student risk monitoring](docs/screenshots/05-student-risk-list.png)

Searchable synthetic student records with risk indicators; identifying fields masked.

### Individual student profile

![Individual student profile](docs/screenshots/06-student-profile.png)

Academic record and summary metrics with identifying fields masked.

### Student progress and GPA forecasting

![Student progress and GPA forecasting](docs/screenshots/07-gpa-forecast.png)

Semester performance and illustrative future GPA estimates.

## Sample PDF reports

The following exports use synthetic demonstration data, not actual institutional outcomes.

- [Academic analytics](docs/reports/analytics.pdf)
- [Data visualization](docs/reports/visualization.pdf)
- [Forecasting and scenario analysis](docs/reports/forecast.pdf)
- [Student risk report (masked identifiers)](docs/reports/student-risk-anonymized.pdf)
- [Data entry and validation](docs/reports/data.pdf)

[Full demonstration index](docs/README.md)

## Technology
Go · Gin · MySQL/MariaDB · JWT · HTML/CSS/JavaScript.

## Database and local setup
The repository includes `university_db.sql`, a database export with tables and demonstration records. The project author confirms that the datasets are synthetic.

1. Install Go (see `go.mod`) and MySQL or MariaDB.
2. Create a local database, then import `university_db.sql` using a local MySQL client. Review the dump's database selection before importing.
3. Copy `.env.example` to `.env`, update `DATABASE_URL` with local credentials, and supply a unique random JWT secret of at least 32 characters.
4. Run `go mod download` and `go run .` from the repository root.
5. Open http://localhost:8080. Use a local synthetic test account; do not reuse a real password.
6. Run `go test ./...` for the included tests.

## Structure
- `internal/services/` — analytics and forecasting
- `internal/repos/` — database access
- `internal/http/` — API routes and handlers
- `internal/auth/` — JWT authentication
- `static/` — browser dashboards
- `university_db.sql` — synthetic demo database

## Portfolio context
This educational prototype illustrates academic analytics and institutional digitalization (potential SDG 4 and SDG 9 alignment). Generated cache files, executables, backups and local environment files were removed; the default JWT secret and prefilled login values were also removed. The existing demo authentication compares plaintext passwords; a production release requires password hashing, database credential migration and an authorization review. No model accuracy or institutional adoption is claimed. Full runtime tests have not been verified during the cleanup.
