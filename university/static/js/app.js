const UI = {
  toast(msg) {
    const el = document.getElementById('toast');
    el.textContent = msg;
    el.classList.remove('hidden');
    setTimeout(() => el.classList.add('hidden'), 3000);
  },

  table(el, headers, rows) {
    if (!el) return;
    if (!rows.length) {
      el.innerHTML = '<div class="muted">Маълумот нест</div>';
      return;
    }
    const tableID = el.id || `table-${Math.random().toString(36).slice(2)}`;
    if (!el.id) el.id = tableID;
    const sort = tableSortState[tableID] || { index: -1, dir: 'asc' };
    tableSortState[tableID] = sort;

    let data = rows.slice();
    if (sort.index >= 0) {
      data.sort((a, b) => {
        const av = a[sort.index];
        const bv = b[sort.index];
        const an = Number(String(av).replace(/[^\d.-]/g, ''));
        const bn = Number(String(bv).replace(/[^\d.-]/g, ''));
        let cmp = 0;
        if (!Number.isNaN(an) && !Number.isNaN(bn) && String(av).match(/\d/) && String(bv).match(/\d/)) {
          cmp = an - bn;
        } else {
          cmp = String(av).localeCompare(String(bv));
        }
        return sort.dir === 'asc' ? cmp : -cmp;
      });
    }

    const ths = headers.map((h, idx) => {
      const arrow = sort.index === idx ? (sort.dir === 'asc' ? ' ^' : ' v') : '';
      return `<th><button class="th-sort" data-idx="${idx}" type="button">${h}${arrow}</button></th>`;
    }).join('');
    const trs = data.map(r => `<tr>${r.map(v => `<td>${v}</td>`).join('')}</tr>`).join('');
    el.innerHTML = `<table><thead><tr>${ths}</tr></thead><tbody>${trs}</tbody></table>`;

    el.querySelectorAll('.th-sort').forEach(btn => {
      btn.addEventListener('click', () => {
        const idx = Number(btn.dataset.idx);
        if (sort.index === idx) {
          sort.dir = sort.dir === 'asc' ? 'desc' : 'asc';
        } else {
          sort.index = idx;
          sort.dir = 'asc';
        }
        UI.table(el, headers, rows);
      });
    });
  }
};

let metaBound = false;
let riskControlsBound = false;
let studentModalBound = false;
const tableSortState = {};
const riskState = {
  all: [],
  filtered: [],
  page: 1,
  pageSize: 50,
  level: 'all',
  q: '',
  sortBy: 'probability',
  sortDir: 'desc'
};
let dashboardLoadSeq = 0;
let activePanel = 'analytics';

function setActivePanel(panel) {
  const allowed = new Set(['analytics', 'visualization', 'forecast', 'risk', 'data']);
  activePanel = allowed.has(panel) ? panel : 'analytics';

  document.querySelectorAll('[data-panel-page]').forEach(el => {
    el.classList.toggle('hidden', el.dataset.panelPage !== activePanel);
  });
  document.querySelectorAll('.sidebar-panel-btn').forEach(btn => {
    btn.classList.toggle('active', btn.dataset.panel === activePanel);
  });
  localStorage.setItem('dashboard_panel', activePanel);
}

function redirectToWelcome() {
  window.location.href = '/';
}

function openStudentModalShell() {
  document.getElementById('student-modal').classList.remove('hidden');
}

function closeStudentModal() {
  document.getElementById('student-modal').classList.add('hidden');
}

function getFilters() {
  const v = (id) => document.getElementById(id)?.value || '';
  return {
    year: v('filter-year'),
    semester: v('filter-semester'),
    faculty_id: v('filter-faculty'),
    department_id: v('filter-department'),
    group_id: v('filter-group'),
    speciality_id: v('filter-group'),
    course_year: v('filter-course'),
    education_form: v('filter-form'),
    status: v('filter-status')
  };
}

function resetFilters() {
  document.querySelectorAll('.filters select').forEach(sel => { sel.value = ''; });
}

function selectedForecastModels() {
  const el = document.getElementById('forecast-models');
  if (!el) return [];
  return Array.from(el.selectedOptions || []).map(o => o.value).filter(Boolean);
}

function forecastModelLabel(model) {
  if (model === 'linear_regression') return 'Регрессия';
  if (model === 'ridge_regression') return 'Ridge';
  if (model === 'poly_trend') return 'Poly';
  if (model === 'random_forest') return 'RF';
  if (model === 'moving_average') return 'MA';
  if (model === 'exp_smoothing') return 'ES';
  if (model === 'seasonal_naive') return 'Seasonal';
  return model;
}

function getForecastParams() {
  const num = (id, def) => {
    const v = Number(document.getElementById(id)?.value);
    return Number.isFinite(v) && v > 0 ? v : def;
  };
  const alphaRaw = Number(document.getElementById('forecast-alpha')?.value);
  const alpha = Number.isFinite(alphaRaw) && alphaRaw > 0 && alphaRaw < 1 ? alphaRaw : 0.4;
  return {
    horizon: num('forecast-horizon', 6),
    history_window: num('forecast-history-window', 6),
    ma_window: num('forecast-ma-window', 3),
    seasonal_lag: num('forecast-seasonal-lag', 2),
    alpha
  };
}

function getAdmissionParams() {
  const n = (id, def) => {
    const v = Number(document.getElementById(id)?.value);
    return Number.isFinite(v) ? v : def;
  };
  const csv = (document.getElementById('adm-historical-pass-scores')?.value || '').trim();
  return {
    latest_test_score: n('adm-latest-score', 78),
    previous_test_score: n('adm-previous-score', 72),
    applications_count: Math.max(0, Math.floor(n('adm-applications', 1200))),
    seats_count: Math.max(1, Math.floor(n('adm-seats', 300))),
    historical_pass_scores: csv,
    passing_threshold: n('adm-passing-threshold', 65),
    subject_weight_dynamic: n('adm-subject-weight', 1.05),
    regional_coefficient: n('adm-regional-coef', 0.97),
    confidence_index: n('adm-confidence-index', 0.81)
  };
}

function renderAdmissionForecast(res) {
  const kpiEl = document.getElementById('admission-kpis');
  if (kpiEl) {
    const cards = [
      ['Холи пешгӯӣ', `${(res.forecast_score ?? 0).toFixed(2)}`],
      ['Эҳтимоли қабулшавӣ', `${((res.admission_probability ?? 0) * 100).toFixed(1)}%`],
      ['Афзоиши тренд', `${(res.trend_growth ?? 0).toFixed(2)}`],
      ['Индекси эътимод', `${(res.confidence_index ?? 0).toFixed(3)}`]
    ];
    kpiEl.innerHTML = cards.map(c => `
      <div class="kpi-card">
        <div class="kpi-title">${c[0]}</div>
        <div class="kpi-value">${c[1]}</div>
      </div>
    `).join('');
  }

  const factors = [
    ['trend_growth', (res.trend_growth ?? 0).toFixed(3)],
    ['competition_ratio', (res.competition_ratio ?? 0).toFixed(3)],
    ['historical_volatility', (res.historical_volatility ?? 0).toFixed(3)],
    ['subject_weight_dynamic', (res.subject_weight_dynamic ?? 0).toFixed(3)],
    ['regional_coefficient', (res.regional_coefficient ?? 0).toFixed(3)],
    ['confidence_index', (res.confidence_index ?? 0).toFixed(3)]
  ];
  UI.table(document.getElementById('admission-factors-table'), ['Омил', 'Арзиш'], factors);
}

function renderForecastModelSummary(series, labels) {
  const el = document.getElementById('forecast-model-summary');
  if (!el) return;
  if (!Array.isArray(series) || !series.length) {
    el.innerHTML = '<div class="muted">Маълумоти пешгӯӣ нест</div>';
    return;
  }
  const rows = series.map(s => {
    const arr = Array.isArray(s.data) ? s.data : [];
    const first = arr[0] ?? 0;
    const last = arr[arr.length - 1] ?? 0;
    const avg = arr.length ? arr.reduce((a, b) => a + b, 0) / arr.length : 0;
    const peak = arr.length ? Math.max(...arr) : 0;
    const growth = first === 0 ? 0 : ((last - first) / Math.abs(first)) * 100;
    return [s.label, avg.toFixed(1), first.toFixed(1), last.toFixed(1), `${growth.toFixed(1)}%`, peak.toFixed(1)];
  });
  UI.table(el, ['Модел', 'Миёна', 'Оғоз', 'Анҷом', 'Афзоиш', 'Қулла'], rows);
}

function renderForecastScenarios(series, labels) {
  const el = document.getElementById('forecast-scenarios');
  if (!el) return;
  if (!Array.isArray(labels) || !labels.length || !Array.isArray(series) || !series.length) {
    el.innerHTML = '<div class="muted">Маълумоти сенария нест</div>';
    return;
  }
  const preferred = series.find(s => s.label === 'Регрессияи хаттӣ' || s.label === 'Linear Regression') || series[0];
  const base = preferred?.data || [];
  const rows = labels.map((label, i) => {
    const b = Number(base[i] || 0);
    const p = Math.max(0, b * 0.92);
    const o = b * 1.08;
    return [label, p.toFixed(1), b.toFixed(1), o.toFixed(1)];
  });
  UI.table(el, ['Давра', 'Бадбин', 'Асосӣ', 'Хушбин'], rows);
}

async function loadMeta() {
  const facultySelect = document.getElementById('filter-faculty');
  const deptSelect = document.getElementById('filter-department');
  const groupSelect = document.getElementById('filter-group');
  const studentSpec = document.getElementById('new-student-speciality');
  const markSubject = document.getElementById('new-mark-subject');
  const markSemester = document.getElementById('new-mark-semester');

  if (facultySelect) facultySelect.innerHTML = '<option value="">Ҳама</option>';
  if (deptSelect) deptSelect.innerHTML = '<option value="">Ҳама</option>';
  if (groupSelect) groupSelect.innerHTML = '<option value="">Ҳама</option>';

  if (facultySelect) {
    const faculties = await API.faculties();
    faculties.forEach(f => {
      facultySelect.insertAdjacentHTML('beforeend', `<option value="${f.id}">${f.name}</option>`);
    });
  }

  if (studentSpec) {
    studentSpec.innerHTML = '<option value="">Ихтисос</option>';
    const allSpecialities = await API.groups('');
    allSpecialities.forEach(g => {
      studentSpec.insertAdjacentHTML('beforeend', `<option value="${g.id}">${g.name}</option>`);
    });
  }
  if (markSubject) {
    markSubject.innerHTML = '<option value="">Фан</option>';
    const subjects = await API.subjects();
    subjects.forEach(su => {
      markSubject.insertAdjacentHTML('beforeend', `<option value="${su.id}">${su.name}</option>`);
    });
  }
  if (markSemester) {
    markSemester.innerHTML = '<option value="">Семестр</option>';
    const semesters = await API.semesters();
    semesters.forEach(sem => {
      markSemester.insertAdjacentHTML('beforeend', `<option value="${sem.id}">${sem.academic_year} / S${sem.semester_no}</option>`);
    });
  }

  if (!metaBound) {
    if (facultySelect && deptSelect && groupSelect) {
      facultySelect.addEventListener('change', async () => {
        deptSelect.innerHTML = '<option value="">Ҳама</option>';
        groupSelect.innerHTML = '<option value="">Ҳама</option>';
        if (!facultySelect.value) return;
        const depts = await API.departments(facultySelect.value);
        depts.forEach(d => deptSelect.insertAdjacentHTML('beforeend', `<option value="${d.id}">${d.name}</option>`));
      });

      deptSelect.addEventListener('change', async () => {
        groupSelect.innerHTML = '<option value="">Ҳама</option>';
        if (!deptSelect.value) return;
        const groups = await API.groups(deptSelect.value);
        groups.forEach(g => groupSelect.insertAdjacentHTML('beforeend', `<option value="${g.id}">${g.name}</option>`));
      });
    }

    metaBound = true;
  }
}

async function loadDashboard() {
  const filters = getFilters();
  let topFac = null;
  let facultyDist = null;
  let topSubjects = null;
  let cohorts = null;
  let risks = null;
  let heatmap = null;
  let tsLabels = [];
  let tsAdmissions = [];
  let tsDropouts = [];
  let forecastLabels = [];
  let forecastSeries = [];
  let semesterMetricsData = [];
  let admissionData = null;

  if (document.getElementById('kpi-cards')) {
    const kpi = await API.kpi(filters);
    renderKPI(kpi);
  }
  if (document.getElementById('distribution-chart')) {
    const by = document.getElementById('distribution-by')?.value || 'faculty';
    const distribution = await API.distribution(filters, by);
    const sorted = (distribution || []).slice().sort((a, b) => (Number(b.value) || 0) - (Number(a.value) || 0));
    facultyDist = sorted;
    Charts.distributionBar(
      document.getElementById('distribution-chart'),
      sorted.map(d => d.label),
      sorted.map(d => d.value)
    );
  }
  if (document.getElementById('timeseries-chart')) {
    const [adm, drop] = await Promise.all([
      API.timeseries(filters, 'admissions'),
      API.timeseries(filters, 'dropouts')
    ]);
    const mapAdm = new Map((adm || []).map(i => [i.label, Number(i.value) || 0]));
    const mapDrop = new Map((drop || []).map(i => [i.label, Number(i.value) || 0]));
    const labels = Array.from(new Set([...mapAdm.keys(), ...mapDrop.keys()]));
    labels.sort();
    const admissions = labels.map(l => mapAdm.get(l) || 0);
    const dropouts = labels.map(l => mapDrop.get(l) || 0);
    const net = labels.map((_, i) => admissions[i] - dropouts[i]);
    tsLabels = labels;
    tsAdmissions = admissions;
    tsDropouts = dropouts;
    Charts.timeseriesCompare(document.getElementById('timeseries-chart'), labels, admissions, dropouts, net);
  }
  if (document.getElementById('heatmap-table')) {
    heatmap = await API.heatmap(filters);
    renderHeatmap(heatmap);
  }
  if (document.getElementById('enrollment-chart')) {
    const fp = getForecastParams();
    const selectedModels = selectedForecastModels();
    if (selectedModels.length > 0) {
      const multi = await API.enrollmentModels(filters.faculty_id || '', fp.horizon, selectedModels, fp);
      if (Array.isArray(multi) && multi.length > 0) {
        const labels = (multi[0].points || []).map(p => p.period);
        const series = multi.map(m => ({
          label: forecastModelLabel(m.model),
          data: (m.points || []).map(p => p.value)
        }));
        forecastLabels = labels;
        forecastSeries = series;
        Charts.forecastMulti(document.getElementById('enrollment-chart'), labels, series);
        renderForecastModelSummary(series, labels);
        renderForecastScenarios(series, labels);
      } else {
        Charts.forecast(document.getElementById('enrollment-chart'), [], []);
        renderForecastModelSummary([], []);
        renderForecastScenarios([], []);
      }
    } else {
      const enrollment = await API.enrollment(filters.faculty_id || '', fp.horizon);
      Charts.forecast(document.getElementById('enrollment-chart'), enrollment.map(e => e.period), enrollment.map(e => e.value));
      const labels = enrollment.map(e => e.period);
      const series = [{ label: 'Пешфарз', data: enrollment.map(e => e.value) }];
      forecastLabels = labels;
      forecastSeries = series;
      renderForecastModelSummary(series, labels);
      renderForecastScenarios(series, labels);
    }
  }
  if (document.getElementById('admission-kpis')) {
    admissionData = await API.admissionForecast(getAdmissionParams());
    renderAdmissionForecast(admissionData);
  }
  if (document.getElementById('semester-metrics-chart')) {
    semesterMetricsData = await API.semesterMetrics(filters);
    Charts.semester(document.getElementById('semester-metrics-chart'), semesterMetricsData.map(s => s.label), semesterMetricsData.map(s => s.avg_gpa), semesterMetricsData.map(s => s.fail_pct));
  }
  if (document.getElementById('top-faculties')) {
    topFac = await API.top(filters, 'faculties_gpa');
    UI.table(document.getElementById('top-faculties'), ['Факултет', 'GPA миёна'], topFac.map(i => [i.label, i.value]));
  }
  if (document.getElementById('top-groups')) {
    const topGroups = await API.top(filters, 'groups_risk');
    UI.table(document.getElementById('top-groups'), ['Ихтисос', 'Хатар %'], topGroups.map(i => [i.label, i.value]));
  }
  if (document.getElementById('top-subjects')) {
    topSubjects = await API.top(filters, 'subjects_retakes');
    UI.table(document.getElementById('top-subjects'), ['Фан', 'F %'], topSubjects.map(i => [i.label, i.value]));
  }
  if (document.getElementById('top-subjects-low-gpa')) {
    const topLowGPA = await API.top(filters, 'subjects_low_gpa');
    UI.table(document.getElementById('top-subjects-low-gpa'), ['Фан', 'GPA'], topLowGPA.map(i => [i.label, i.value]));
  }
  if (document.getElementById('top-departments-dropout')) {
    const topDeptDropout = await API.top(filters, 'departments_dropout');
    UI.table(document.getElementById('top-departments-dropout'), ['Кафедра', 'Тарк %'], topDeptDropout.map(i => [i.label, i.value]));
  }
  if (document.getElementById('risk-table')) {
    risks = await API.dropout(filters);
    setRiskData(risks);
  }
  if (document.getElementById('cohorts-table')) {
    cohorts = await API.cohorts(filters);
    UI.table(document.getElementById('cohorts-table'), ['Когорт', 'Ҳамагӣ', 'Фаъол', 'Хатм', 'Тарк'], cohorts.map(c => [c.label, c.total, c.active, c.graduated, c.dropped]));
  }

  if (
    document.getElementById('viz-top-faculties-bar') ||
    document.getElementById('viz-subjects-radar') ||
    document.getElementById('viz-cohorts-stacked') ||
    document.getElementById('viz-risk-scatter')
  ) {
    if (!topFac) topFac = await API.top(filters, 'faculties_gpa');
    if (!facultyDist) facultyDist = await API.distribution(filters, 'faculty');
    if (!topSubjects) topSubjects = await API.top(filters, 'subjects_retakes');
    if (!cohorts) cohorts = await API.cohorts(filters);
    if (!risks) risks = await API.dropout(filters);
    renderExtraVisuals(facultyDist, topFac, topSubjects, cohorts, risks);
  }

  renderAnalyticsExtras(heatmap, cohorts);
  renderVisualizationExtras(facultyDist, tsLabels, tsAdmissions, tsDropouts);
  renderRiskExtras(risks);
  renderDataExtras();
  renderSemesterMetricsSummary(semesterMetricsData);
  renderForecastExtras(forecastLabels, forecastSeries, semesterMetricsData, admissionData);
}

function renderKPI(kpi) {
  const cards = [
    ['Ҳамагӣ донишҷӯён', kpi.total_students],
    ['Қабул', kpi.admissions],
    ['% тарк', kpi.dropout_pct + '%'],
    ['GPA миёна', kpi.avg_gpa],
    ['% зери хатар', kpi.at_risk_pct + '%'],
    ['% хатм', kpi.graduation_pct + '%']
  ];
  const container = document.getElementById('kpi-cards');
  if (!container) return;
  container.innerHTML = cards.map(c => `
    <div class="kpi-card">
      <div class="kpi-title">${c[0]}</div>
      <div class="kpi-value">${c[1]}</div>
    </div>
  `).join('');
}

function renderHeatmap(data) {
  const rows = data.map(d => [d.department, d.course_year, d.avg_gpa, d.dropout_pct + '%']);
  UI.table(document.getElementById('heatmap-table'), ['Кафедра', 'Соли таҳсил', 'GPA', '% тарк'], rows);
}

function renderAnalyticsExtras(heatmap, cohorts) {
  const healthEl = document.getElementById('analytics-health-table');
  if (healthEl) {
    const rows = Array.isArray(heatmap) ? heatmap : [];
    const avgGPA = rows.length ? rows.reduce((s, r) => s + (Number(r.avg_gpa) || 0), 0) / rows.length : 0;
    const avgDrop = rows.length ? rows.reduce((s, r) => s + (Number(r.dropout_pct) || 0), 0) / rows.length : 0;
    const best = rows.slice().sort((a, b) => (Number(b.avg_gpa) || 0) - (Number(a.avg_gpa) || 0))[0];
    const worst = rows.slice().sort((a, b) => (Number(b.dropout_pct) || 0) - (Number(a.dropout_pct) || 0))[0];
    UI.table(healthEl, ['Нишондод', 'Арзиш'], [
      ['GPA миёна', avgGPA.toFixed(2)],
      ['% тарк миёна', `${avgDrop.toFixed(1)}%`],
      ['Кафедраи беҳтарин', best ? `${best.department} (${Number(best.avg_gpa).toFixed(2)})` : '-'],
      ['Кафедраи хавфнок', worst ? `${worst.department} (${Number(worst.dropout_pct).toFixed(1)}%)` : '-']
    ]);
  }

  const cohortEl = document.getElementById('analytics-cohort-kpis');
  if (cohortEl) {
    const c = Array.isArray(cohorts) ? cohorts : [];
    const total = c.reduce((s, x) => s + (x.total || 0), 0);
    const active = c.reduce((s, x) => s + (x.active || 0), 0);
    const graduated = c.reduce((s, x) => s + (x.graduated || 0), 0);
    const dropped = c.reduce((s, x) => s + (x.dropped || 0), 0);
    const cards = [
      ['Ҳамагӣ', total],
      ['Фаъол', active],
      ['Хатм', graduated],
      ['Тарк', dropped]
    ];
    cohortEl.innerHTML = cards.map(ca => `
      <div class="kpi-card">
        <div class="kpi-title">${ca[0]}</div>
        <div class="kpi-value">${ca[1]}</div>
      </div>
    `).join('');
  }
}

function renderVisualizationExtras(distribution, labels, admissions, dropouts) {
  const shareEl = document.getElementById('viz-share-table');
  if (shareEl) {
    const rows = Array.isArray(distribution) ? distribution : [];
    const total = rows.reduce((s, x) => s + (Number(x.value) || 0), 0);
    UI.table(shareEl, ['Категория', 'Шумора', 'Ҳисса'], rows.map(x => {
      const value = Number(x.value) || 0;
      return [x.label, value.toFixed(0), total ? `${((value / total) * 100).toFixed(1)}%` : '0.0%'];
    }));
  }

  const balanceEl = document.getElementById('viz-balance-table');
  if (balanceEl) {
    const rows = (labels || []).map((label, i) => {
      const a = Number(admissions?.[i] || 0);
      const d = Number(dropouts?.[i] || 0);
      return [label, a, d, a - d];
    });
    UI.table(balanceEl, ['Давра', 'Қабул', 'Тарк', 'Тавозун'], rows);
  }
}

function renderRiskExtras(risks) {
  const arr = Array.isArray(risks) ? risks : [];
  const count = { high: 0, medium: 0, low: 0, unknown: 0 };
  arr.forEach(r => {
    const k = r.label || 'unknown';
    if (count[k] !== undefined) count[k] += 1;
    else count.unknown += 1;
  });

  const kpiEl = document.getElementById('risk-kpis');
  if (kpiEl) {
    const cards = [
      ['Ҳамагӣ', arr.length],
      ['Баланд', count.high],
      ['Миёна', count.medium],
      ['Паст', count.low]
    ];
    kpiEl.innerHTML = cards.map(c => `
      <div class="kpi-card">
        <div class="kpi-title">${c[0]}</div>
        <div class="kpi-value">${c[1]}</div>
      </div>
    `).join('');
  }

  const levelEl = document.getElementById('risk-level-table');
  if (levelEl) {
    const avgRisk = (label) => {
      const part = arr.filter(x => (x.label || 'unknown') === label);
      if (!part.length) return 0;
      return part.reduce((s, x) => s + (Number(x.probability) || 0) * 100, 0) / part.length;
    };
    UI.table(levelEl, ['Сатҳ', 'Шумора', 'Хатари миёна'], [
      ['Баланд', count.high, `${avgRisk('high').toFixed(1)}%`],
      ['Миёна', count.medium, `${avgRisk('medium').toFixed(1)}%`],
      ['Паст', count.low, `${avgRisk('low').toFixed(1)}%`],
      ['Номаълум', count.unknown, `${avgRisk('unknown').toFixed(1)}%`]
    ]);
  }
}

function renderDataExtras() {
  const refEl = document.getElementById('data-reference-table');
  if (refEl) {
    UI.table(refEl, ['Майдон', 'Тавзеҳ'], [
      ['ID донишҷӯ', 'Рақами ягона, > 0'],
      ['Ному насаб', 'ФИО пурра'],
      ['Ҳолат', 'фаъол / хатмкарда / хориҷ'],
      ['Намуди таҳсил', 'ройгон / пулакӣ'],
      ['Шакли таҳсил', 'рӯзона / фосилавӣ'],
      ['Баҳо', 'A ... F']
    ]);
  }

  const qualityEl = document.getElementById('data-quality-table');
  if (qualityEl) {
    UI.table(qualityEl, ['Санҷиш', 'Қоида'], [
      ['ID донишҷӯ', 'Ҳатмӣ'],
      ['Ихтисос', 'Ҳатмӣ'],
      ['Фан', 'Ҳатмӣ барои баҳо'],
      ['Семестр', 'Ҳатмӣ барои баҳо'],
      ['Баҳо', 'Танҳо A...F']
    ]);
  }
}

function renderSemesterMetricsSummary(semesterMetrics) {
  const el = document.getElementById('semester-metrics-summary');
  if (!el) return;
  const sm = Array.isArray(semesterMetrics) ? semesterMetrics : [];
  if (!sm.length) {
    el.innerHTML = '';
    return;
  }
  const last = sm[sm.length - 1];
  const prev = sm.length > 1 ? sm[sm.length - 2] : null;
  const gpa = Number(last.avg_gpa || 0);
  const fail = Number(last.fail_pct || 0);
  const gpaDelta = prev ? gpa - Number(prev.avg_gpa || 0) : 0;
  const failDelta = prev ? fail - Number(prev.fail_pct || 0) : 0;
  const trend = gpaDelta >= 0 && failDelta <= 0 ? 'Мусбат' : gpaDelta < 0 && failDelta > 0 ? 'Манфӣ' : 'Нейтрал';
  const rows = [
    ['GPA охирин', gpa.toFixed(2)],
    ['%F охирин', `${fail.toFixed(1)}%`],
    ['Δ GPA', `${gpaDelta >= 0 ? '+' : ''}${gpaDelta.toFixed(2)}`],
    ['Δ F %', `${failDelta >= 0 ? '+' : ''}${failDelta.toFixed(1)}%`],
    ['Сигнал', trend]
  ];
  el.innerHTML = rows.map(([k, v]) => `
    <div class="mini-kpi">
      <div class="label">${k}</div>
      <div class="value">${v}</div>
    </div>
  `).join('');
}

function renderForecastExtras(labels, series, semesterMetrics, admission) {
  const best = Array.isArray(series) && series.length ? series[0] : null;
  const values = best?.data || [];
  const first = Number(values[0] || 0);
  const last = Number(values[values.length - 1] || 0);
  const growth = first ? ((last - first) / Math.abs(first)) * 100 : 0;
  const avg = values.length ? values.reduce((s, v) => s + (Number(v) || 0), 0) / values.length : 0;

  const fk = document.getElementById('forecast-kpis');
  if (fk) {
    const cards = [
      ['Давраҳо', labels?.length || 0],
      ['Прогнози миёна', avg.toFixed(1)],
      ['Тағйирот', `${growth.toFixed(1)}%`],
      ['Эҳтимоли қабул', `${(((admission?.admission_probability) || 0) * 100).toFixed(1)}%`]
    ];
    fk.innerHTML = cards.map(c => `<div class="kpi-card"><div class="kpi-title">${c[0]}</div><div class="kpi-value">${c[1]}</div></div>`).join('');
  }

  const periodEl = document.getElementById('forecast-period-table');
  if (periodEl) {
    const rows = (labels || []).map((label, i) => {
      const base = Number(values[i] || 0);
      return [label, base.toFixed(1), (base * 0.92).toFixed(1), (base * 1.08).toFixed(1)];
    });
    UI.table(periodEl, ['Давра', 'Асосӣ', 'Бадбин', 'Хушбин'], rows);
  }

  const signalsEl = document.getElementById('forecast-signals-table');
  if (signalsEl) {
    const sm = Array.isArray(semesterMetrics) ? semesterMetrics : [];
    const lastMetric = sm.length ? sm[sm.length - 1] : null;
    const failPct = Number(lastMetric?.fail_pct || 0);
    const gpa = Number(lastMetric?.avg_gpa || 0);
    const rows = [
      ['%F охирин семестр', `${failPct.toFixed(1)}%`, failPct > 20 ? 'Хатар баланд' : 'Мӯътадил'],
      ['GPA охирин семестр', gpa.toFixed(2), gpa < 2 ? 'Хатар баланд' : 'Мӯътадил'],
      ['Тренди қабул', `${growth.toFixed(1)}%`, growth < 0 ? 'Коҳиш' : 'Афзоиш'],
      ['Индекси эътимод', (admission?.confidence_index ?? 0).toFixed(3), (admission?.confidence_index ?? 0) < 0.6 ? 'Паст' : 'Хуб']
    ];
    UI.table(signalsEl, ['Нишондод', 'Арзиш', 'Баҳо'], rows);
  }

  const driversEl = document.getElementById('forecast-drivers-table');
  if (driversEl) {
    const sm = Array.isArray(semesterMetrics) ? semesterMetrics : [];
    const gpaNow = sm.length ? Number(sm[sm.length - 1].avg_gpa || 0) : 0;
    const failNow = sm.length ? Number(sm[sm.length - 1].fail_pct || 0) : 0;
    const gpaWeight = (gpaNow - 2) * 22;
    const failWeight = -failNow * 1.2;
    const trendWeight = growth * 0.9;
    const confWeight = ((admission?.confidence_index ?? 0) - 0.5) * 40;
    UI.table(driversEl, ['Омил', 'Таъсир'], [
      ['GPA', `${gpaWeight >= 0 ? '+' : ''}${gpaWeight.toFixed(1)}`],
      ['%F', `${failWeight >= 0 ? '+' : ''}${failWeight.toFixed(1)}`],
      ['Тренд', `${trendWeight >= 0 ? '+' : ''}${trendWeight.toFixed(1)}`],
      ['Эътимод', `${confWeight >= 0 ? '+' : ''}${confWeight.toFixed(1)}`]
    ]);
  }

  const diversityEl = document.getElementById('forecast-diversity-table');
  if (diversityEl) {
    const rows = (series || []).map(s => {
      const arr = Array.isArray(s.data) ? s.data : [];
      const start = Number(arr[0] || 0);
      const end = Number(arr[arr.length - 1] || 0);
      const delta = end - start;
      const vol = arr.length ? Math.max(...arr) - Math.min(...arr) : 0;
      return [s.label, start.toFixed(1), end.toFixed(1), `${delta >= 0 ? '+' : ''}${delta.toFixed(1)}`, vol.toFixed(1)];
    });
    UI.table(diversityEl, ['Модел', 'Оғоз', 'Анҷом', 'Δ', 'Диапазон'], rows);
  }

  const backtestEl = document.getElementById('forecast-backtest-table');
  if (backtestEl) {
    const rows = (series || []).map(s => {
      const arr = Array.isArray(s.data) ? s.data : [];
      if (arr.length < 2) return [s.label, '-', '-', '-'];
      const diffs = [];
      for (let i = 1; i < arr.length; i++) {
        diffs.push(Math.abs((Number(arr[i]) || 0) - (Number(arr[i - 1]) || 0)));
      }
      const maeLite = diffs.length ? diffs.reduce((a, b) => a + b, 0) / diffs.length : 0;
      const stability = maeLite < 20 ? 'Устувор' : maeLite < 60 ? 'Миёна' : 'Ноустувор';
      return [s.label, maeLite.toFixed(1), diffs.length ? Math.max(...diffs).toFixed(1) : '0.0', stability];
    });
    UI.table(backtestEl, ['Модел', 'MAE-lite', 'Max step', 'Баҳо'], rows);
  }

  const semSignalsEl = document.getElementById('forecast-semester-signals');
  if (semSignalsEl) {
    const sm = Array.isArray(semesterMetrics) ? semesterMetrics : [];
    const rows = sm.slice(-6).map((m, i, src) => {
      const prev = i > 0 ? src[i - 1] : null;
      const gpa = Number(m.avg_gpa || 0);
      const fail = Number(m.fail_pct || 0);
      const gpaDelta = prev ? (gpa - Number(prev.avg_gpa || 0)) : 0;
      const failDelta = prev ? (fail - Number(prev.fail_pct || 0)) : 0;
      const signal = gpaDelta >= 0 && failDelta <= 0 ? 'Мусбат' : gpaDelta < 0 && failDelta > 0 ? 'Манфӣ' : 'Нейтрал';
      return [m.label, gpa.toFixed(2), `${fail.toFixed(1)}%`, `${gpaDelta >= 0 ? '+' : ''}${gpaDelta.toFixed(2)}`, `${failDelta >= 0 ? '+' : ''}${failDelta.toFixed(1)}%`, signal];
    });
    UI.table(semSignalsEl, ['Давра', 'GPA', 'F %', 'Δ GPA', 'Δ F %', 'Сигнал'], rows);
  }
}

function renderExtraVisuals(facultyDist, topFac, topSubjects, cohorts, risks) {
  const facCanvas = document.getElementById('viz-top-faculties-bar');
  if (facCanvas) {
    const gpaMap = new Map((topFac || []).map(x => [x.label, Number(x.value) || 0]));
    const rows = (facultyDist || [])
      .map(x => ({ label: x.label, count: Number(x.value) || 0, gpa: gpaMap.get(x.label) || 0 }))
      .sort((a, b) => b.count - a.count)
      .slice(0, 8);
    Charts.facultyMix(facCanvas, rows.map(x => x.label), rows.map(x => x.gpa), rows.map(x => x.count));
  }

  const subCanvas = document.getElementById('viz-subjects-radar');
  if (subCanvas) {
    const top = (topSubjects || [])
      .slice()
      .sort((a, b) => (Number(b.value) || 0) - (Number(a.value) || 0))
      .slice(0, 8);
    Charts.subjectsBar(subCanvas, top.map(x => x.label), top.map(x => Number(x.value) || 0));
  }

  const cohortsCanvas = document.getElementById('viz-cohorts-stacked');
  if (cohortsCanvas) {
    const c = cohorts || [];
    if (c.length <= 1) {
      const a = c.reduce((s, x) => s + (x.active || 0), 0);
      const g = c.reduce((s, x) => s + (x.graduated || 0), 0);
      const d = c.reduce((s, x) => s + (x.dropped || 0), 0);
      Charts.cohortsDonut(cohortsCanvas, a, g, d);
    } else {
      Charts.stackedCohorts(
        cohortsCanvas,
        c.map(x => x.label),
        c.map(x => x.active),
        c.map(x => x.graduated),
        c.map(x => x.dropped)
      );
    }
  }

  const riskCanvas = document.getElementById('viz-risk-scatter');
  if (riskCanvas) {
    const bins = new Map();
    (risks || []).forEach(r => {
      const gpa = Math.max(0, Math.min(4, Number(r.avg_gpa) || 0));
      const bandLo = Math.floor(gpa * 2) / 2;
      const bandHi = Math.min(4, bandLo + 0.5);
      const key = `${bandLo.toFixed(1)}-${bandHi.toFixed(1)}`;
      const v = bins.get(key) || { cnt: 0, risk: 0 };
      v.cnt += 1;
      v.risk += (Number(r.probability) || 0) * 100;
      bins.set(key, v);
    });
    const labels = Array.from(bins.keys()).sort((a, b) => {
      const na = Number(a.split('-')[0]);
      const nb = Number(b.split('-')[0]);
      return na - nb;
    });
    const counts = labels.map(k => bins.get(k)?.cnt || 0);
    const avgRisk = labels.map(k => {
      const v = bins.get(k);
      return v && v.cnt ? v.risk / v.cnt : 0;
    });
    Charts.gpaRiskBands(riskCanvas, labels, counts, avgRisk);
  }
}

function riskLabelRu(label) {
  if (label === 'high') return 'Баланд';
  if (label === 'medium') return 'Миёна';
  if (label === 'unknown') return 'Номаълум';
  return 'Паст';
}

function setRiskData(risks) {
  riskState.all = Array.isArray(risks) ? risks : [];
  riskState.page = 1;
  applyRiskFilters();
}

function applyRiskFilters() {
  const q = (riskState.q || '').trim().toLowerCase();
  riskState.filtered = riskState.all.filter(r => {
    if (riskState.level !== 'all' && (r.label || 'unknown') !== riskState.level) return false;
    if (!q) return true;
    const fio = (r.full_name || r.initials || '').toLowerCase();
    return String(r.student_id).includes(q) || fio.includes(q);
  });

  const dir = riskState.sortDir === 'asc' ? 1 : -1;
  riskState.filtered.sort((a, b) => {
    const field = riskState.sortBy || 'probability';
    const av = a[field];
    const bv = b[field];
    if (field === 'full_name') {
      return String(av || '').localeCompare(String(bv || '')) * dir;
    }
    return ((Number(av) || 0) - (Number(bv) || 0)) * dir;
  });

  const maxPage = Math.max(1, Math.ceil(riskState.filtered.length / riskState.pageSize));
  if (riskState.page > maxPage) riskState.page = maxPage;
  renderRiskTable();
}

function renderRiskTable() {
  const el = document.getElementById('risk-table');
  const start = (riskState.page - 1) * riskState.pageSize;
  const rows = riskState.filtered.slice(start, start + riskState.pageSize);
  if (!riskState.filtered.length) {
    el.innerHTML = '<div class="muted">Маълумоти кофӣ барои хатар нест</div>';
    const pageInfo = document.getElementById('risk-page-info');
    if (pageInfo) pageInfo.textContent = '0 / 0';
    return;
  }

  const body = rows.map((r, i) => {
    const pct = (r.probability * 100).toFixed(1);
    const lbl = r.label || 'unknown';
    const chipClass = `risk-chip risk-${lbl}`;
    const barClass = `risk-bar risk-${lbl}`;
    const fio = (r.full_name && r.full_name.trim()) ? r.full_name : r.initials;
    return `
      <tr class="risk-row" data-student-id="${r.student_id}">
        <td>${start + i + 1}</td>
        <td>${r.student_id} ${fio}</td>
        <td>
          <div class="risk-progress-wrap">
            <div class="risk-progress-track"><div class="${barClass}" style="width:${pct}%"></div></div>
            <span>${pct}%</span>
          </div>
        </td>
        <td><span class="${chipClass}">${riskLabelRu(lbl)}</span></td>
        <td>${(r.avg_gpa ?? 0).toFixed(2)}</td>
        <td>${(r.fail_pct ?? 0).toFixed(1)}%</td>
        <td>${r.semesters ?? 0}</td>
      </tr>
    `;
  }).join('');

  el.innerHTML = `
    <table>
      <thead>
        <tr>
          <th>#</th>
          <th>Донишҷӯ</th>
          <th>Хатар</th>
          <th>Сатҳ</th>
          <th>GPA</th>
          <th>F %</th>
          <th>Семестр</th>
        </tr>
      </thead>
      <tbody>${body}</tbody>
    </table>
  `;

  const maxPage = Math.max(1, Math.ceil(riskState.filtered.length / riskState.pageSize));
  const pageInfo = document.getElementById('risk-page-info');
  if (pageInfo) pageInfo.textContent = `${riskState.page} / ${maxPage}`;

  el.querySelectorAll('tbody tr[data-student-id]').forEach(row => {
    row.addEventListener('click', () => {
      const id = Number(row.dataset.studentId);
      if (id > 0) {
        openStudentModal(id);
      }
    });
  });
}

function statusText(v) {
  if (v === 'фаъол' || v === 'active') return 'Фаъол';
  if (v === 'хатмкарда' || v === 'graduated') return 'Хатмкарда';
  if (v === 'хориҷ' || v === 'dropped') return 'Тарккарда';
  return v || '-';
}

function riskText(v) {
  if (v === 'high') return 'Баланд';
  if (v === 'medium') return 'Миёна';
  if (v === 'low') return 'Паст';
  return 'Номаълум';
}

function studentSemesterSeries(marks) {
  const bySem = {};
  (marks || []).forEach(m => {
    const y = Number(String(m.academic_year || '').split('-')[0]) || 0;
    const s = Number(m.semester_no) || 0;
    if (!y || !s) return;
    const key = `${y}-${s}`;
    if (!bySem[key]) bySem[key] = { year: y, sem: s, sum: 0, cnt: 0, fail: 0 };
    bySem[key].sum += Number(m.points) || 0;
    bySem[key].cnt += 1;
    if ((m.letter_grade || '').toUpperCase() === 'F') bySem[key].fail += 1;
  });
  const rows = Object.values(bySem).sort((a, b) => (a.year === b.year ? a.sem - b.sem : a.year - b.year));
  return {
    labels: rows.map(r => `${r.year}-S${r.sem}`),
    gpa: rows.map(r => (r.cnt ? r.sum / r.cnt : 0)),
    failPct: rows.map(r => (r.cnt ? (r.fail / r.cnt) * 100 : 0)),
    periods: rows.map(r => ({ year: r.year, sem: r.sem }))
  };
}

function studentGpaForecast(gpaSeries, periods, steps = 2) {
  if (!Array.isArray(gpaSeries) || !gpaSeries.length || !Array.isArray(periods) || !periods.length) {
    return { labels: [], actual: [], forecast: [] };
  }
  const n = gpaSeries.length;
  let slope = 0;
  if (n >= 2) {
    let sumX = 0, sumY = 0, sumXY = 0, sumX2 = 0;
    for (let i = 0; i < n; i++) {
      const x = i;
      const y = Number(gpaSeries[i]) || 0;
      sumX += x;
      sumY += y;
      sumXY += x * y;
      sumX2 += x * x;
    }
    const den = n * sumX2 - sumX * sumX;
    if (den !== 0) slope = (n * sumXY - sumX * sumY) / den;
  }

  let y = periods[periods.length - 1].year;
  let s = periods[periods.length - 1].sem;
  const nextLabel = () => {
    if (s === 1) s = 2;
    else { s = 1; y += 1; }
    return `${y}-S${s}`;
  };

  const labels = periods.map(p => `${p.year}-S${p.sem}`);
  const actual = gpaSeries.slice();
  const forecast = Array(Math.max(0, n - 1)).fill(null);
  const last = Number(gpaSeries[n - 1]) || 0;
  forecast.push(last);

  for (let i = 1; i <= steps; i++) {
    labels.push(nextLabel());
    actual.push(null);
    const pred = Math.max(0, Math.min(4, last + slope * i));
    forecast.push(pred);
  }
  return { labels, actual, forecast };
}
function renderStudentProfile(profile) {
  const summary = document.getElementById('student-summary');
  const content = document.getElementById('student-content');
  const loading = document.getElementById('student-loading');

  const items = [
    ['ID', profile.student_id],
    ['Ному насаб', profile.full_name || '-'],
    ['Ҳолат', statusText(profile.status)],
    ['Навъи таҳсил', profile.education_type || '-'],
    ['Шакли таҳсил', profile.education_form || '-'],
    ['Факултет', profile.faculty_name || '-'],
    ['Кафедра', profile.department_name || '-'],
    ['Ихтисос', profile.speciality_name || '-'],
    ['Рамзи ихтисос', profile.speciality_code || '-'],
    ['GPA', (profile.avg_gpa ?? 0).toFixed(2)],
    ['F %', `${(profile.fail_pct ?? 0).toFixed(1)}%`],
    ['Семестрҳо', profile.semesters ?? 0],
    ['Хатари тарк', `${((profile.risk_probability ?? 0) * 100).toFixed(1)}% (${riskText(profile.risk_label)})`]
  ];

  summary.innerHTML = items.map(([k, v]) => `
    <div class="student-item">
      <div class="student-label">${k}</div>
      <div class="student-value">${v}</div>
    </div>
  `).join('');

  const markRows = (profile.marks || []).map(m => [
    `${m.academic_year} / S${m.semester_no}`,
    m.subject_name || '-',
    m.credits ?? 0,
    m.letter_grade || '-',
    (m.points ?? 0).toFixed(2)
  ]);
  UI.table(document.getElementById('student-marks-table'), ['Семестр', 'Фан', 'Кредит', 'Баҳо', 'Хол'], markRows);

  const progressCanvas = document.getElementById('student-progress-chart');
  const forecastCanvas = document.getElementById('student-forecast-chart');
  if (progressCanvas && forecastCanvas) {
    const sem = studentSemesterSeries(profile.marks || []);
    Charts.studentProgressLine(progressCanvas, sem.labels, sem.gpa, sem.failPct);
    const f = studentGpaForecast(sem.gpa, sem.periods, 2);
    Charts.studentForecastLine(forecastCanvas, f.labels, f.actual, f.forecast);
  }

  loading.classList.add('hidden');
  content.classList.remove('hidden');
}

async function openStudentModal(studentID) {
  const loading = document.getElementById('student-loading');
  const content = document.getElementById('student-content');
  loading.textContent = `Боргирии донишҷӯ #${studentID}...`;
  loading.classList.remove('hidden');
  content.classList.add('hidden');
  openStudentModalShell();
  try {
    const profile = await API.student(studentID);
    renderStudentProfile(profile);
  } catch (e) {
    loading.textContent = 'Боргирии профил ноком шуд';
    UI.toast(e.message || 'Хато');
  }
}

function bindStudentModal() {
  if (studentModalBound) return;
  const closeBtn = document.getElementById('student-close');
  const backdrop = document.getElementById('student-modal');
  if (closeBtn) closeBtn.addEventListener('click', closeStudentModal);
  if (backdrop) {
    backdrop.addEventListener('click', (e) => {
      if (e.target.id === 'student-modal') {
        closeStudentModal();
      }
    });
  }
  studentModalBound = true;
}

function bindDataEntry() {
  const saveStudent = document.getElementById('save-student');
  const saveMark = document.getElementById('save-mark');

  if (saveStudent) {
    saveStudent.addEventListener('click', async () => {
      try {
        const payload = {
          student_id: Number(document.getElementById('new-student-id').value),
          full_name: (document.getElementById('new-student-name').value || '').trim(),
          status: document.getElementById('new-student-status').value,
          education_type: document.getElementById('new-student-type').value,
          education_form: document.getElementById('new-student-form').value,
          speciality_id: Number(document.getElementById('new-student-speciality').value)
        };
        if (!payload.student_id || !payload.full_name || !payload.speciality_id) {
          UI.toast('ID донишҷӯ, ному насаб ва ихтисос ҳатмист');
          return;
        }
        await API.createStudent(payload);
        UI.toast('Донишҷӯ сабт шуд');
        await loadDashboard();
      } catch (e) {
        UI.toast(e.message);
      }
    });
  }

  if (saveMark) {
    saveMark.addEventListener('click', async () => {
      try {
        const payload = {
          student_id: Number(document.getElementById('new-mark-student-id').value),
          subject_id: Number(document.getElementById('new-mark-subject').value),
          semester_id: Number(document.getElementById('new-mark-semester').value),
          letter_grade: document.getElementById('new-mark-grade').value
        };
        if (!payload.student_id || !payload.subject_id || !payload.semester_id || !payload.letter_grade) {
          UI.toast('Ҳама майдонҳоро пур кунед');
          return;
        }
        await API.createMark(payload);
        UI.toast('Баҳо сабт шуд');
        await loadDashboard();
      } catch (e) {
        UI.toast(e.message);
      }
    });
  }
}

function bindRiskControls() {
  if (riskControlsBound) return;
  const search = document.getElementById('risk-search');
  const level = document.getElementById('risk-level-filter');
  const size = document.getElementById('risk-page-size');
  const sortBy = document.getElementById('risk-sort-by');
  const sortDir = document.getElementById('risk-sort-dir');
  const prev = document.getElementById('risk-prev');
  const next = document.getElementById('risk-next');

  if (search) {
    search.addEventListener('input', () => {
      riskState.q = search.value || '';
      riskState.page = 1;
      applyRiskFilters();
    });
  }
  if (level) {
    level.addEventListener('change', () => {
      riskState.level = level.value || 'all';
      riskState.page = 1;
      applyRiskFilters();
    });
  }
  if (size) {
    size.addEventListener('change', () => {
      const v = Number(size.value) || 50;
      riskState.pageSize = v;
      riskState.page = 1;
      applyRiskFilters();
    });
  }
  if (sortBy) {
    sortBy.addEventListener('change', () => {
      riskState.sortBy = sortBy.value || 'probability';
      riskState.page = 1;
      applyRiskFilters();
    });
  }
  if (sortDir) {
    sortDir.addEventListener('change', () => {
      riskState.sortDir = sortDir.value || 'desc';
      riskState.page = 1;
      applyRiskFilters();
    });
  }
  if (prev) {
    prev.addEventListener('click', () => {
      if (riskState.page > 1) {
        riskState.page -= 1;
        renderRiskTable();
      }
    });
  }
  if (next) {
    next.addEventListener('click', () => {
      const maxPage = Math.max(1, Math.ceil(riskState.filtered.length / riskState.pageSize));
      if (riskState.page < maxPage) {
        riskState.page += 1;
        renderRiskTable();
      }
    });
  }

  riskControlsBound = true;
}

function debounce(fn, wait = 250) {
  let t = null;
  return (...args) => {
    if (t) clearTimeout(t);
    t = setTimeout(() => fn(...args), wait);
  };
}

function setFiltersLoading(loading) {
  document.querySelectorAll('.filters').forEach(section => {
    section.classList.toggle('is-loading', loading);
    const badge = section.querySelector('.filters-loading');
    if (badge) badge.classList.toggle('hidden', !loading);
  });
}

function bindBackgroundParallax() {
  if (window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;
  let ticking = false;
  const onScroll = () => {
    if (ticking) return;
    ticking = true;
    window.requestAnimationFrame(() => {
      const shift = Math.min(40, Math.max(-40, window.scrollY * 0.08));
      document.body.style.setProperty('--bg-shift', `${shift.toFixed(1)}px`);
      ticking = false;
    });
  };
  onScroll();
  window.addEventListener('scroll', onScroll, { passive: true });
}

async function exportCurrentPanelToPDF() {
  const panel = document.querySelector(`[data-panel-page="${activePanel}"]`) || document.querySelector('.dashboard');
  if (!panel) {
    UI.toast('Панел ёфт нашуд');
    return;
  }
  if (!window.html2canvas || !window.jspdf) {
    UI.toast('PDF китобхонаҳо бор нашуданд');
    return;
  }

  try {
    UI.toast('Экспорт ба PDF...');
    const canvas = await window.html2canvas(panel, {
      scale: 2,
      useCORS: true,
      backgroundColor: '#ffffff',
      windowWidth: panel.scrollWidth
    });
    const imgData = canvas.toDataURL('image/png');
    const { jsPDF } = window.jspdf;
    const pdf = new jsPDF('p', 'mm', 'a4');

    const pageW = pdf.internal.pageSize.getWidth();
    const pageH = pdf.internal.pageSize.getHeight();
    const margin = 5;
    const imgW = pageW - margin * 2;
    const imgH = (canvas.height * imgW) / canvas.width;
    const pageContentH = pageH - margin * 2;

    let heightLeft = imgH;
    let position = margin;
    pdf.addImage(imgData, 'PNG', margin, position, imgW, imgH, '', 'FAST');
    heightLeft -= pageContentH;

    while (heightLeft > 0) {
      position = margin - (imgH - heightLeft);
      pdf.addPage();
      pdf.addImage(imgData, 'PNG', margin, position, imgW, imgH, '', 'FAST');
      heightLeft -= pageContentH;
    }

    const stamp = new Date().toISOString().slice(0, 10);
    pdf.save(`dashboard-${activePanel}-${stamp}.pdf`);
    UI.toast('PDF омода шуд');
  } catch (e) {
    UI.toast(e.message || 'Хато ҳангоми экспорт');
  }
}

async function init() {
  bindBackgroundParallax();
  bindRiskControls();
  bindStudentModal();
  bindDataEntry();
  const runDashboardLoad = async () => {
    const seq = ++dashboardLoadSeq;
    setFiltersLoading(true);
    try {
      await loadDashboard();
    } catch (e) {
      UI.toast(e.message);
    } finally {
      if (seq === dashboardLoadSeq) {
        setFiltersLoading(false);
      }
    }
  };
  const refreshDashboard = debounce(runDashboardLoad, 220);
  const navToggle = document.getElementById('nav-toggle');
  const sidebar = document.getElementById('sidebar');
  if (navToggle && sidebar) {
    navToggle.addEventListener('click', () => {
      sidebar.classList.toggle('open');
    });
    sidebar.querySelectorAll('a, .sidebar-panel-btn').forEach(el => {
      el.addEventListener('click', () => sidebar.classList.remove('open'));
    });
  }

  document.querySelectorAll('.sidebar-panel-btn').forEach(btn => {
    btn.addEventListener('click', () => {
      setActivePanel(btn.dataset.panel || 'analytics');
      window.scrollTo({ top: 0, behavior: 'smooth' });
    });
  });
  document.getElementById('theme-toggle')?.addEventListener('click', () => {
    document.body.classList.toggle('dark');
  });
  document.getElementById('export-pdf')?.addEventListener('click', exportCurrentPanelToPDF);

  document.getElementById('open-login')?.addEventListener('click', () => {
    redirectToWelcome();
  });

  document.getElementById('reset-filters')?.addEventListener('click', () => {
    resetFilters();
    refreshDashboard();
  });

  const autoFilterIDs = [
    'filter-year',
    'filter-semester',
    'filter-faculty',
    'filter-department',
    'filter-group',
    'filter-course',
    'filter-form',
    'filter-status'
  ];
  autoFilterIDs.forEach(id => {
    document.getElementById(id)?.addEventListener('change', refreshDashboard);
  });

  document.getElementById('distribution-by')?.addEventListener('change', refreshDashboard);
  document.getElementById('timeseries-metric')?.addEventListener('change', refreshDashboard);
  document.getElementById('forecast-models')?.addEventListener('change', refreshDashboard);
  document.getElementById('forecast-horizon')?.addEventListener('change', refreshDashboard);
  document.getElementById('forecast-history-window')?.addEventListener('change', refreshDashboard);
  document.getElementById('forecast-ma-window')?.addEventListener('change', refreshDashboard);
  document.getElementById('forecast-alpha')?.addEventListener('change', refreshDashboard);
  document.getElementById('forecast-seasonal-lag')?.addEventListener('change', refreshDashboard);
  document.getElementById('adm-latest-score')?.addEventListener('change', refreshDashboard);
  document.getElementById('adm-previous-score')?.addEventListener('change', refreshDashboard);
  document.getElementById('adm-applications')?.addEventListener('change', refreshDashboard);
  document.getElementById('adm-seats')?.addEventListener('change', refreshDashboard);
  document.getElementById('adm-historical-pass-scores')?.addEventListener('change', refreshDashboard);
  document.getElementById('adm-passing-threshold')?.addEventListener('change', refreshDashboard);
  document.getElementById('adm-subject-weight')?.addEventListener('change', refreshDashboard);
  document.getElementById('adm-regional-coef')?.addEventListener('change', refreshDashboard);
  document.getElementById('adm-confidence-index')?.addEventListener('change', refreshDashboard);

  const rememberedPanel = localStorage.getItem('dashboard_panel') || 'analytics';
  setActivePanel(rememberedPanel);

  if (API.token) {
    try {
      await loadMeta();
      await runDashboardLoad();
      document.getElementById('login-status').textContent = 'Ворид шудед';
    } catch (e) {
      localStorage.removeItem('token');
      API.token = '';
      redirectToWelcome();
    }
  } else {
    redirectToWelcome();
  }
}

window.addEventListener('DOMContentLoaded', init);





