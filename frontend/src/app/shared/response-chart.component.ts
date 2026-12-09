import {
  AfterViewInit, Component, ElementRef, Input, OnChanges, OnDestroy, ViewChild,
} from '@angular/core';
import { Chart, ChartConfiguration, ChartData, registerables } from 'chart.js';

import { Range, SeriesPoint } from '../core/models/models';

Chart.register(...registerables);

@Component({
  selector: 'app-response-chart',
  standalone: true,
  template: `<div class="chart-box"><canvas #cv></canvas></div>`,
})
export class ResponseChartComponent implements AfterViewInit, OnChanges, OnDestroy {
  @Input() points: SeriesPoint[] = [];
  @Input() range: Range = '24h';
  @ViewChild('cv') private canvas!: ElementRef<HTMLCanvasElement>;

  private chart?: Chart<'bar' | 'line'>;

  ngAfterViewInit(): void {
    const cfg: ChartConfiguration<'bar' | 'line'> = {
      type: 'line',
      data: this.buildData(),
      options: {
        responsive: true,
        maintainAspectRatio: false,
        interaction: { mode: 'index', intersect: false },
        scales: {
          y: { beginAtZero: true, title: { display: true, text: 'мс' } },
          y1: {
            position: 'right',
            beginAtZero: true,
            ticks: { precision: 0 },
            grid: { drawOnChartArea: false },
            title: { display: true, text: 'ошибок' },
          },
          x: { ticks: { maxTicksLimit: 8, maxRotation: 0 } },
        },
      },
    };
    this.chart = new Chart(this.canvas.nativeElement, cfg);
  }

  ngOnChanges(): void {
    if (!this.chart) return;
    this.chart.data = this.buildData();
    this.chart.update('none');
  }

  ngOnDestroy(): void {
    this.chart?.destroy();
  }

  private buildData(): ChartData<'bar' | 'line'> {
    const fmt = new Intl.DateTimeFormat('ru-RU',
      this.range === '24h'
        ? { hour: '2-digit', minute: '2-digit' }
        : { day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit' });

    return {
      labels: this.points.map((p) => fmt.format(new Date(p.bucket))),
      datasets: [
        {
          type: 'line',
          label: 'Среднее, мс',
          data: this.points.map((p) => p.avg_ms),
          borderColor: '#2563eb',
          backgroundColor: '#2563eb',
          tension: 0.25,
          pointRadius: 2,
          spanGaps: false,
        },
        {
          type: 'line',
          label: 'Максимум, мс',
          data: this.points.map((p) => p.max_ms),
          borderColor: '#9ca3af',
          backgroundColor: '#9ca3af',
          borderDash: [5, 4],
          pointRadius: 0,
          spanGaps: false,
        },
        {
          type: 'bar',
          label: 'Ошибки',
          data: this.points.map((p) => p.failed),
          backgroundColor: '#dc2626',
          yAxisID: 'y1',
        },
      ],
    };
  }
}