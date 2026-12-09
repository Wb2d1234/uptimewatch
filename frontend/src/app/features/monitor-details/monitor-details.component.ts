import { DatePipe } from '@angular/common';
import { Component, inject, signal } from '@angular/core';
import { takeUntilDestroyed, toObservable } from '@angular/core/rxjs-interop';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { EMPTY, catchError, forkJoin, switchMap, timer } from 'rxjs';

import { Check, Incident, Monitor, Range, SeriesPoint } from '../../core/models/models';
import { MonitorsService } from '../../core/services/monitors.service';
import { apiError } from '../../core/utils/api-error';
import { formatDuration } from '../../core/utils/format';
import { ResponseChartComponent } from '../../shared/response-chart.component';

@Component({
  selector: 'app-monitor-details',
  standalone: true,
  imports: [RouterLink, DatePipe, ResponseChartComponent],
  template: `
    <p><a routerLink="/dashboard">← К списку</a></p>

    @if (error()) {
      <p class="error">{{ error() }}</p>
    }

    @if (monitor(); as m) {
      <div class="head">
        <div>
          <h1>
            {{ m.name }}
            @if (!m.is_active) {
              <span class="badge paused">Пауза</span>
            } @else if (m.last_is_up === null) {
              <span class="badge pending">Ожидает</span>
            } @else if (m.last_is_up) {
              <span class="badge up">UP</span>
            } @else {
              <span class="badge down">DOWN</span>
            }
          </h1>
          <p class="muted">{{ m.url }} · каждые {{ m.interval_sec }} с · ожидается {{ m.expected_status }}</p>
        </div>
        <a class="btn secondary" [routerLink]="['/monitors', m.id, 'edit']">Изменить</a>
      </div>

      <section class="card">
        <div class="tabs">
          @for (r of ranges; track r) {
            <button type="button" class="tab" [class.active]="range() === r" (click)="range.set(r)">
              {{ r }}
            </button>
          }
        </div>
        <app-response-chart [points]="series()" [range]="range()" />
        @if (series().length === 0) {
          <p class="muted">За выбранный период проверок пока нет.</p>
        }
      </section>

      <h2>Инциденты</h2>
      @if (incidents().length === 0) {
        <p class="muted">Инцидентов не было.</p>
      } @else {
        <table>
          <thead>
            <tr><th>Начало</th><th>Конец</th><th>Длительность</th><th>Причина</th></tr>
          </thead>
          <tbody>
            @for (i of incidents(); track i.id) {
              <tr>
                <td>{{ i.started_at | date: 'dd.MM.yyyy HH:mm:ss' }}</td>
                <td>
                  @if (i.resolved_at) {
                    {{ i.resolved_at | date: 'dd.MM.yyyy HH:mm:ss' }}
                  } @else {
                    <span class="badge down">идёт</span>
                  }
                </td>
                <td>{{ fmt(i.duration_sec) }}</td>
                <td>{{ i.reason }}</td>
              </tr>
            }
          </tbody>
        </table>
      }

      <h2>Последние проверки</h2>
      @if (checks().length === 0) {
        <p class="muted">Проверок пока нет. Воркер выполнит первую в течение нескольких секунд.</p>
      } @else {
        <table>
          <thead>
            <tr><th>Время</th><th>Результат</th><th>HTTP</th><th>Ответ</th><th>Ошибка</th></tr>
          </thead>
          <tbody>
            @for (c of checks(); track c.id) {
              <tr>
                <td>{{ c.checked_at | date: 'dd.MM HH:mm:ss' }}</td>
                <td>
                  <span class="badge" [class.up]="c.is_up" [class.down]="!c.is_up">{{ c.is_up ? 'UP' : 'DOWN' }}</span>
                </td>
                <td>{{ c.status_code ?? '—' }}</td>
                <td>{{ c.response_ms !== null ? c.response_ms + ' мс' : '—' }}</td>
                <td>{{ c.error }}</td>
              </tr>
            }
          </tbody>
        </table>
      }
      <p class="muted">Данные обновляются автоматически каждые 10 секунд.</p>
    } @else if (loading()) {
      <p class="muted">Загрузка...</p>
    }
  `,
})
export class MonitorDetailsComponent {
  private api = inject(MonitorsService);
  private route = inject(ActivatedRoute);

  readonly id = Number(this.route.snapshot.paramMap.get('id'));
  readonly ranges: Range[] = ['24h', '7d', '30d'];
  readonly fmt = formatDuration;

  readonly range = signal<Range>('24h');
  readonly monitor = signal<Monitor | null>(null);
  readonly series = signal<SeriesPoint[]>([]);
  readonly checks = signal<Check[]>([]);
  readonly incidents = signal<Incident[]>([]);
  readonly loading = signal(true);
  readonly error = signal<string | null>(null);

  constructor() {
    toObservable(this.range)
      .pipe(
        switchMap((range) =>
          timer(0, 10_000).pipe(
            switchMap(() =>
              forkJoin({
                monitor: this.api.get(this.id),
                series: this.api.series(this.id, range),
                checks: this.api.checks(this.id, 50),
                incidents: this.api.incidents(this.id, 20),
              }).pipe(
                catchError((err) => {
                  this.error.set(apiError(err, 'Не удалось загрузить данные монитора'));
                  this.loading.set(false);
                  return EMPTY;
                }),
              ),
            ),
          ),
        ),
        takeUntilDestroyed(),
      )
      .subscribe((d) => {
        this.monitor.set(d.monitor);
        this.series.set(d.series);
        this.checks.set(d.checks);
        this.incidents.set(d.incidents);
        this.error.set(null);
        this.loading.set(false);
      });
  }
}