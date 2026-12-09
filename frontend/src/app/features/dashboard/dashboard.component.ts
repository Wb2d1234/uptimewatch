import { DatePipe } from '@angular/common';
import { Component, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { RouterLink } from '@angular/router';
import { EMPTY, catchError, switchMap, timer } from 'rxjs';

import { Monitor } from '../../core/models/models';
import { MonitorsService } from '../../core/services/monitors.service';
import { apiError } from '../../core/utils/api-error';

@Component({
  selector: 'app-dashboard',
  standalone: true,
  imports: [RouterLink, DatePipe],
  template: `
    <div class="head">
      <h1>Мониторы</h1>
      <a class="btn" routerLink="/monitors/new">+ Добавить</a>
    </div>

    @if (error()) {
      <p class="error">{{ error() }}</p>
    }

    @if (loading()) {
      <p class="muted">Загрузка...</p>
    } @else if (monitors().length === 0) {
      <section class="card">
        <p>Пока нет ни одного монитора. <a routerLink="/monitors/new">Добавьте первый</a>.</p>
      </section>
    } @else {
      <table>
        <thead>
          <tr>
            <th>Статус</th>
            <th>Название</th>
            <th>URL</th>
            <th>Интервал</th>
            <th>Создан</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          @for (m of monitors(); track m.id) {
            <tr>
              <td>
                @if (!m.is_active) {
                  <span class="badge paused">Пауза</span>
                } @else if (m.last_is_up === null) {
                  <span class="badge pending">Ожидает</span>
                } @else if (m.last_is_up) {
                  <span class="badge up">UP</span>
                } @else {
                  <span class="badge down">DOWN</span>
                }
              </td>
              <!-- ИЗМЕНЕНИЕ ЗДЕСЬ: Сделали название ссылкой на страницу монитора -->
              <td><a [routerLink]="['/monitors', m.id]">{{ m.name }}</a></td>
              
              <td class="url">{{ m.url }}</td>
              <td>{{ m.interval_sec }} c</td>
              <td>{{ m.created_at | date: 'dd.MM.yyyy HH:mm' }}</td>
              <td class="actions">
                <button class="link" (click)="toggle(m)">{{ m.is_active ? 'Пауза' : 'Включить' }}</button>
                <a [routerLink]="['/monitors', m.id, 'edit']">Изменить</a>
                <button class="link danger" (click)="remove(m)">Удалить</button>
              </td>
            </tr>
          }
        </tbody>
      </table>
      <p class="muted">Список обновляется автоматически каждые 10 секунд.</p>
    }
  `,
})
export class DashboardComponent {
  private api = inject(MonitorsService);

  readonly monitors = signal<Monitor[]>([]);
  readonly loading = signal(true);
  readonly error = signal<string | null>(null);

  constructor() {
    timer(0, 10_000)
      .pipe(
        switchMap(() =>
          this.api.list().pipe(
            catchError((err) => {
              this.error.set(apiError(err, 'Не удалось загрузить мониторы'));
              this.loading.set(false);
              return EMPTY;
            }),
          ),
        ),
        takeUntilDestroyed(),
      )
      .subscribe((list) => {
        this.monitors.set(list);
        this.error.set(null);
        this.loading.set(false);
      });
  }

  toggle(m: Monitor): void {
    this.api
      .update(m.id, {
        name: m.name,
        url: m.url,
        interval_sec: m.interval_sec,
        timeout_sec: m.timeout_sec,
        expected_status: m.expected_status,
        is_active: !m.is_active,
      })
      .subscribe({
        next: (updated) => this.monitors.update((l) => l.map((x) => (x.id === updated.id ? updated : x))),
        error: (err) => this.error.set(apiError(err)),
      });
  }

  remove(m: Monitor): void {
    if (!confirm(`Удалить монитор «${m.name}»?`)) {
      return;
    }
    this.api.remove(m.id).subscribe({
      next: () => this.monitors.update((l) => l.filter((x) => x.id !== m.id)),
      error: (err) => this.error.set(apiError(err)),
    });
  }
}