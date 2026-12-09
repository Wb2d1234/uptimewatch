import { Component, inject, signal } from '@angular/core';
import { RouterLink } from '@angular/router';
import { finalize } from 'rxjs';

import { UptimeRow } from '../../core/models/models';
import { ReportsService } from '../../core/services/reports.service';
import { apiError } from '../../core/utils/api-error';

@Component({
  selector: 'app-reports',
  standalone: true,
  imports: [RouterLink],
  template: `
    <div class="head">
      <h1>Отчёт об аптайме</h1>
      <button class="btn secondary" (click)="load()" [disabled]="loading()">Обновить</button>
    </div>
    <p class="muted">
      Аптайм = доля успешных проверок за период. Мониторы отсортированы от самых проблемных.
    </p>

    @if (error()) {
      <p class="error">{{ error() }}</p>
    }

    @if (loading() && rows().length === 0) {
      <p class="muted">Загрузка...</p>
    } @else if (rows().length === 0) {
      <section class="card"><p>Нет данных: добавьте монитор и дождитесь первых проверок.</p></section>
    } @else {
      <table>
        <thead>
          <tr>
            <th>Монитор</th>
            <th>Проверок 24ч</th>
            <th>Аптайм 24ч</th>
            <th>Аптайм 7д</th>
            <th>Аптайм 30д</th>
            <th>Ср. ответ</th>
            <th>Инцидентов 30д</th>
          </tr>
        </thead>
        <tbody>
          @for (r of rows(); track r.monitor_id) {
            <tr>
              <td>
                <a [routerLink]="['/monitors', r.monitor_id]">{{ r.name }}</a>
                <div class="muted url-sub">{{ r.url }}</div>
              </td>
              <td>{{ r.checks_24h }}</td>
              <td [class]="cls(r.uptime_24h)">{{ pct(r.uptime_24h) }}</td>
              <td [class]="cls(r.uptime_7d)">{{ pct(r.uptime_7d) }}</td>
              <td [class]="cls(r.uptime_30d)">{{ pct(r.uptime_30d) }}</td>
              <td>{{ r.avg_response_ms !== null ? r.avg_response_ms + ' мс' : '—' }}</td>
              <td>{{ r.incidents_30d }}</td>
            </tr>
          }
        </tbody>
      </table>
    }
  `,
})
export class ReportsComponent {
  private api = inject(ReportsService);

  readonly rows = signal<UptimeRow[]>([]);
  readonly loading = signal(false);
  readonly error = signal<string | null>(null);

  constructor() {
    this.load();
  }

  load(): void {
    this.loading.set(true);
    this.error.set(null);
    this.api
      .uptime()
      .pipe(finalize(() => this.loading.set(false)))
      .subscribe({
        next: (r) => this.rows.set(r),
        error: (err) => this.error.set(apiError(err, 'Не удалось загрузить отчёт')),
      });
  }

  pct(v: number | null): string {
    return v === null ? '—' : `${v}%`;
  }

  cls(v: number | null): string {
    if (v === null) return 'muted';
    if (v >= 99) return 'good';
    if (v >= 95) return 'warn';
    return 'bad';
  }
}