const Charts = {
  distribution: null,
  timeseries: null,
  enrollment: null,
  semesterMetrics: null,
  topFacultiesBar: null,
  subjectsRadar: null,
  cohortsStacked: null,
  riskScatter: null,
  studentProgress: null,
  studentForecast: null,

  donut(ctx, labels, data) {
    if (this.distribution) this.distribution.destroy();
    this.distribution = new Chart(ctx, {
      type: 'doughnut',
      data: {
        labels,
        datasets: [{
          data,
          backgroundColor: ['#0f766e', '#f59e0b', '#3b82f6', '#ef4444', '#22c55e', '#8b5cf6']
        }]
      },
      options: { responsive: true, plugins: { legend: { position: 'bottom' } } }
    });
  },

  distributionBar(ctx, labels, data) {
    if (this.distribution) this.distribution.destroy();
    const sum = data.reduce((a, b) => a + (Number(b) || 0), 0);
    this.distribution = new Chart(ctx, {
      type: 'bar',
      data: {
        labels,
        datasets: [{
          label: 'Шумора',
          data,
          backgroundColor: ['#0f766e', '#f59e0b', '#3b82f6', '#ef4444', '#22c55e', '#8b5cf6']
        }]
      },
      options: {
        indexAxis: 'y',
        responsive: true,
        plugins: {
          legend: { display: false },
          tooltip: {
            callbacks: {
              label: (ctx) => {
                const v = Number(ctx.parsed.x || 0);
                const pct = sum > 0 ? (v / sum) * 100 : 0;
                return `${v} (${pct.toFixed(1)}%)`;
              }
            }
          }
        }
      }
    });
  },

  line(ctx, labels, data, label) {
    if (this.timeseries) this.timeseries.destroy();
    this.timeseries = new Chart(ctx, {
      type: 'line',
      data: {
        labels,
        datasets: [{
          label,
          data,
          borderColor: '#0f766e',
          backgroundColor: 'rgba(15, 118, 110, 0.2)',
          tension: 0.35,
          fill: true
        }]
      },
      options: { responsive: true, plugins: { legend: { display: false } } }
    });
  },

  timeseriesCompare(ctx, labels, admissions, dropouts, net) {
    if (this.timeseries) this.timeseries.destroy();
    this.timeseries = new Chart(ctx, {
      data: {
        labels,
        datasets: [
          {
            type: 'bar',
            label: 'Қабул',
            data: admissions,
            backgroundColor: 'rgba(59, 130, 246, 0.65)',
            borderColor: '#3b82f6'
          },
          {
            type: 'bar',
            label: 'Тарк',
            data: dropouts,
            backgroundColor: 'rgba(239, 68, 68, 0.6)',
            borderColor: '#ef4444'
          },
          {
            type: 'line',
            label: 'Тавозун (Қабул-Тарк)',
            data: net,
            borderColor: '#0f766e',
            backgroundColor: 'rgba(15, 118, 110, 0.18)',
            tension: 0.35,
            yAxisID: 'y1'
          }
        ]
      },
      options: {
        responsive: true,
        plugins: { legend: { position: 'bottom' } },
        scales: {
          y: { beginAtZero: true },
          y1: { position: 'right', grid: { drawOnChartArea: false } }
        }
      }
    });
  },

  forecast(ctx, labels, data) {
    if (this.enrollment) this.enrollment.destroy();
    this.enrollment = new Chart(ctx, {
      type: 'bar',
      data: {
        labels,
        datasets: [{
          label: 'Peshgui',
          data,
          backgroundColor: '#f59e0b'
        }]
      },
      options: { responsive: true, plugins: { legend: { display: false } } }
    });
  },

  forecastMulti(ctx, labels, series) {
    if (this.enrollment) this.enrollment.destroy();
    const palette = ['#f59e0b', '#0f766e', '#3b82f6', '#ef4444', '#8b5cf6', '#22c55e'];
    const datasets = (series || []).map((s, i) => ({
      label: s.label,
      data: s.data,
      borderColor: palette[i % palette.length],
      backgroundColor: 'transparent',
      tension: 0.35
    }));
    this.enrollment = new Chart(ctx, {
      type: 'line',
      data: { labels, datasets },
      options: {
        responsive: true,
        maintainAspectRatio: false,
        plugins: {
          legend: {
            display: true,
            position: 'bottom',
            labels: {
              boxWidth: 14,
              boxHeight: 10,
              padding: 10,
              font: { size: 12 }
            }
          }
        },
        scales: {
          x: {
            ticks: { maxRotation: 0, autoSkip: true, maxTicksLimit: 8 }
          }
        }
      }
    });
  },

  semester(ctx, labels, gpaData, failData) {
    if (this.semesterMetrics) this.semesterMetrics.destroy();
    const safe = (arr) => (arr || []).map(v => Number(v) || 0);
    const g = safe(gpaData);
    const f = safe(failData);
    const minMax = (arr) => {
      if (!arr.length) return { min: 0, max: 1 };
      return { min: Math.min(...arr), max: Math.max(...arr) };
    };
    const gr = minMax(g);
    const fr = minMax(f);
    const gSpan = Math.max(0.25, gr.max - gr.min);
    const fSpan = Math.max(2, fr.max - fr.min);
    const gMin = Math.max(0, gr.min - gSpan*0.35);
    const gMax = Math.min(4, gr.max + gSpan*0.35);
    const fMin = Math.max(0, fr.min - fSpan*0.45);
    const fMax = Math.min(100, fr.max + fSpan*0.45);

    this.semesterMetrics = new Chart(ctx, {
      type: 'line',
      data: {
        labels,
        datasets: [
          {
            label: 'GPA',
            data: gpaData,
            borderColor: '#0f766e',
            backgroundColor: 'rgba(15, 118, 110, 0.10)',
            tension: 0.25,
            pointRadius: 3,
            pointHoverRadius: 5,
            fill: false,
            yAxisID: 'y'
          },
          {
            label: '%F',
            data: failData,
            borderColor: '#ef4444',
            backgroundColor: 'rgba(239, 68, 68, 0.10)',
            tension: 0.25,
            pointRadius: 3,
            pointHoverRadius: 5,
            fill: false,
            yAxisID: 'y1'
          }
        ]
      },
      options: {
        responsive: true,
        maintainAspectRatio: false,
        plugins: {
          legend: {
            labels: {
              boxWidth: 14,
              boxHeight: 10,
              padding: 10,
              font: { size: 12 }
            }
          }
        },
        scales: {
          x: { ticks: { autoSkip: true, maxTicksLimit: 6, maxRotation: 35, minRotation: 0 } },
          y: {
            position: 'left',
            min: gMin,
            max: gMax,
            title: { display: true, text: 'GPA' }
          },
          y1: {
            position: 'right',
            min: fMin,
            max: fMax,
            title: { display: true, text: 'F %' },
            grid: { drawOnChartArea: false }
          }
        }
      }
    });
  },

  studentProgressLine(ctx, labels, gpaData, failData) {
    if (this.studentProgress) this.studentProgress.destroy();
    this.studentProgress = new Chart(ctx, {
      type: 'line',
      data: {
        labels,
        datasets: [
          {
            label: 'GPA',
            data: gpaData,
            borderColor: '#0f766e',
            backgroundColor: 'rgba(15, 118, 110, 0.15)',
            tension: 0.35,
            yAxisID: 'y'
          },
          {
            label: 'F %',
            data: failData,
            borderColor: '#ef4444',
            backgroundColor: 'rgba(239, 68, 68, 0.12)',
            tension: 0.35,
            yAxisID: 'y1'
          }
        ]
      },
      options: {
        responsive: true,
        scales: {
          y: { position: 'left', min: 0, max: 4 },
          y1: { position: 'right', min: 0, max: 100, grid: { drawOnChartArea: false } }
        }
      }
    });
  },

  studentForecastLine(ctx, labels, factData, forecastData) {
    if (this.studentForecast) this.studentForecast.destroy();
    this.studentForecast = new Chart(ctx, {
      type: 'line',
      data: {
        labels,
        datasets: [
          {
            label: 'Actual GPA',
            data: factData,
            borderColor: '#0f766e',
            backgroundColor: 'rgba(15, 118, 110, 0.12)',
            tension: 0.35
          },
          {
            label: 'Пешгӯии GPA',
            data: forecastData,
            borderColor: '#f59e0b',
            borderDash: [6, 4],
            pointRadius: 3,
            tension: 0.35
          }
        ]
      },
      options: {
        responsive: true,
        scales: { y: { min: 0, max: 4 } }
      }
    });
  },

  barTopFaculties(ctx, labels, data) {
    if (this.topFacultiesBar) this.topFacultiesBar.destroy();
    this.topFacultiesBar = new Chart(ctx, {
      type: 'bar',
      data: {
        labels,
        datasets: [{
          label: 'GPA',
          data,
          backgroundColor: '#3b82f6'
        }]
      },
      options: {
        indexAxis: 'y',
        responsive: true,
        plugins: { legend: { display: false } },
        scales: { x: { min: 0, max: 4 } }
      }
    });
  },

  facultyMix(ctx, labels, gpaData, studentCounts) {
    if (this.topFacultiesBar) this.topFacultiesBar.destroy();
    this.topFacultiesBar = new Chart(ctx, {
      data: {
        labels,
        datasets: [
          {
            type: 'bar',
            label: 'Донишҷӯён',
            data: studentCounts,
            backgroundColor: 'rgba(59, 130, 246, 0.55)',
            borderColor: '#3b82f6',
            yAxisID: 'y'
          },
          {
            type: 'line',
            label: 'GPA',
            data: gpaData,
            borderColor: '#0f766e',
            backgroundColor: 'rgba(15, 118, 110, 0.15)',
            tension: 0.35,
            yAxisID: 'y1'
          }
        ]
      },
      options: {
        responsive: true,
        plugins: { legend: { position: 'bottom' } },
        scales: {
          y: { beginAtZero: true },
          y1: { position: 'right', min: 0, max: 4, grid: { drawOnChartArea: false } }
        }
      }
    });
  },

  radarSubjects(ctx, labels, data) {
    if (this.subjectsRadar) this.subjectsRadar.destroy();
    this.subjectsRadar = new Chart(ctx, {
      type: 'radar',
      data: {
        labels,
        datasets: [{
          label: 'F %',
          data,
          borderColor: '#ef4444',
          backgroundColor: 'rgba(239, 68, 68, 0.2)'
        }]
      },
      options: { responsive: true, scales: { r: { min: 0, max: 100 } } }
    });
  },

  subjectsBar(ctx, labels, data) {
    if (this.subjectsRadar) this.subjectsRadar.destroy();
    this.subjectsRadar = new Chart(ctx, {
      type: 'bar',
      data: {
        labels,
        datasets: [{
          label: 'F %',
          data,
          backgroundColor: 'rgba(239, 68, 68, 0.6)',
          borderColor: '#ef4444'
        }]
      },
      options: {
        indexAxis: 'y',
        responsive: true,
        plugins: { legend: { display: false } },
        scales: { x: { min: 0, max: 100 } }
      }
    });
  },

  stackedCohorts(ctx, labels, active, graduated, dropped) {
    if (this.cohortsStacked) this.cohortsStacked.destroy();
    this.cohortsStacked = new Chart(ctx, {
      type: 'bar',
      data: {
        labels,
        datasets: [
          { label: 'Фаъол', data: active, backgroundColor: '#22c55e' },
          { label: 'Хатм', data: graduated, backgroundColor: '#3b82f6' },
          { label: 'Тарк', data: dropped, backgroundColor: '#ef4444' }
        ]
      },
      options: {
        responsive: true,
        plugins: { legend: { position: 'bottom' } },
        scales: { x: { stacked: true }, y: { stacked: true, beginAtZero: true } }
      }
    });
  },

  cohortsDonut(ctx, active, graduated, dropped) {
    if (this.cohortsStacked) this.cohortsStacked.destroy();
    this.cohortsStacked = new Chart(ctx, {
      type: 'doughnut',
      data: {
        labels: ['Фаъол', 'Хатм', 'Тарк'],
        datasets: [{
          data: [active, graduated, dropped],
          backgroundColor: ['#22c55e', '#3b82f6', '#ef4444']
        }]
      },
      options: { responsive: true, plugins: { legend: { position: 'bottom' } } }
    });
  },

  scatterRisk(ctx, points) {
    if (this.riskScatter) this.riskScatter.destroy();
    this.riskScatter = new Chart(ctx, {
      type: 'scatter',
      data: {
        datasets: [{
          label: 'Донишҷӯ',
          data: points,
          borderColor: '#0f766e',
          backgroundColor: 'rgba(15, 118, 110, 0.45)'
        }]
      },
      options: {
        responsive: true,
        scales: {
          x: { title: { display: true, text: 'GPA' }, min: 0, max: 4 },
          y: { title: { display: true, text: 'Хатар, %' }, min: 0, max: 100 }
        },
        plugins: { legend: { display: false } }
      }
    });
  },

  gpaRiskBands(ctx, labels, counts, avgRisk) {
    if (this.riskScatter) this.riskScatter.destroy();
    this.riskScatter = new Chart(ctx, {
      data: {
        labels,
        datasets: [
          {
            type: 'bar',
            label: 'Шумора',
            data: counts,
            backgroundColor: 'rgba(99, 102, 241, 0.55)',
            borderColor: '#6366f1',
            yAxisID: 'y'
          },
          {
            type: 'line',
            label: 'Хатари миёна, %',
            data: avgRisk,
            borderColor: '#0f766e',
            backgroundColor: 'rgba(15, 118, 110, 0.2)',
            tension: 0.35,
            yAxisID: 'y1'
          }
        ]
      },
      options: {
        responsive: true,
        plugins: { legend: { position: 'bottom' } },
        scales: {
          y: { beginAtZero: true },
          y1: { position: 'right', min: 0, max: 100, grid: { drawOnChartArea: false } }
        }
      }
    });
  }
};

