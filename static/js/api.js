const API = {
  token: localStorage.getItem('token') || '',

  handleUnauthorized() {
    localStorage.removeItem('token');
    this.token = '';
    if (window.location.pathname !== '/') {
      window.location.href = '/';
    }
  },

  async login(username, password) {
    const res = await fetch('/api/v1/auth/login', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ username, password })
    });
    if (!res.ok) {
      const err = await res.json().catch(() => ({}));
      throw new Error(err.error?.message || 'Хатои воридшави');
    }
    const data = await res.json();
    this.token = data.token;
    localStorage.setItem('token', data.token);
    return data;
  },

  async get(path, params = {}) {
    const clean = {};
    Object.entries(params || {}).forEach(([k, v]) => {
      if (v === undefined || v === null || v === '') return;
      clean[k] = v;
    });
    const query = new URLSearchParams(clean);
    const url = query.toString() ? `${path}?${query}` : path;
    const res = await fetch(url, {
      headers: { Authorization: `Bearer ${this.token}` }
    });
    if (!res.ok) {
      if (res.status === 401) {
        this.handleUnauthorized();
        throw new Error('Сессия ба анҷом расид');
      }
      const err = await res.json().catch(() => ({}));
      throw new Error(err.error?.message || 'Дархост ноком шуд');
    }
    return res.json();
  },

  faculties() {
    return this.get('/api/v1/meta/faculties');
  },
  departments(faculty_id) {
    return this.get('/api/v1/meta/departments', { faculty_id });
  },
  groups(department_id) {
    return this.get('/api/v1/meta/groups', { department_id });
  },
  subjects() {
    return this.get('/api/v1/meta/subjects');
  },
  semesters() {
    return this.get('/api/v1/meta/semesters');
  },
  kpi(filters) {
    return this.get('/api/v1/dashboard/kpi', filters);
  },
  distribution(filters, by) {
    return this.get('/api/v1/dashboard/distribution', { ...filters, by });
  },
  timeseries(filters, metric) {
    return this.get('/api/v1/dashboard/timeseries', { ...filters, metric, bucket: 'semester' });
  },
  heatmap(filters) {
    return this.get('/api/v1/dashboard/heatmap', filters);
  },
  top(filters, type) {
    return this.get('/api/v1/dashboard/top', { ...filters, type });
  },
  semesterMetrics(filters) {
    return this.get('/api/v1/dashboard/semester-metrics', filters);
  },
  cohorts(filters) {
    return this.get('/api/v1/dashboard/cohorts', filters);
  },
  dropout(filters) {
    return this.get('/api/v1/forecast/dropout', filters);
  },
  student(studentID) {
    return this.get(`/api/v1/students/${studentID}`);
  },
  async post(path, body = {}) {
    const res = await fetch(path, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Authorization: `Bearer ${this.token}`
      },
      body: JSON.stringify(body)
    });
    if (!res.ok) {
      if (res.status === 401) {
        this.handleUnauthorized();
        throw new Error('Сессия ба анҷом расид');
      }
      const err = await res.json().catch(() => ({}));
      throw new Error(err.error?.message || 'Амал ноком шуд');
    }
    return res.json().catch(() => ({}));
  },
  createStudent(payload) {
    return this.post('/api/v1/data/students', payload);
  },
  createMark(payload) {
    return this.post('/api/v1/data/marks', payload);
  },
  enrollment(faculty_id, horizon = 6) {
    return this.get('/api/v1/forecast/enrollment', { faculty_id, horizon });
  },
  admissionForecast(params = {}) {
    return this.get('/api/v1/forecast/admission', params);
  },
  enrollmentModels(faculty_id, horizon = 6, models = [], params = {}) {
    return this.get('/api/v1/forecast/enrollment/models', {
      faculty_id,
      horizon,
      models: (models || []).join(','),
      history_window: params.history_window,
      ma_window: params.ma_window,
      alpha: params.alpha,
      seasonal_lag: params.seasonal_lag
    });
  }
};
