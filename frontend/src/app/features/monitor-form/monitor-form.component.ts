import { Component, inject, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { ActivatedRoute, Router, RouterLink } from '@angular/router';
import { finalize } from 'rxjs';

import { MonitorsService } from '../../core/services/monitors.service';
import { apiError } from '../../core/utils/api-error';

@Component({
  selector: 'app-monitor-form',
  standalone: true,
  imports: [ReactiveFormsModule, RouterLink],
  template: `
    <section class="card narrow">
      <h1>{{ editId ? 'Редактирование монитора' : 'Новый монитор' }}</h1>
      <form [formGroup]="form" (ngSubmit)="submit()">
        <label>
          Название
          <input type="text" formControlName="name" placeholder="Мой сайт" />
        </label>
        @if (form.controls.name.touched && form.controls.name.invalid) {
          <p class="field-error">Обязательное поле, до 100 символов</p>
        }
        <label>
          URL
          <input type="url" formControlName="url" placeholder="https://example.com" />
        </label>
        @if (form.controls.url.touched && form.controls.url.invalid) {
          <p class="field-error">Адрес должен начинаться с http:// или https://</p>
        }
        <div class="row">
          <label>
            Интервал, сек
            <input type="number" formControlName="interval_sec" />
          </label>
          <label>
            Таймаут, сек
            <input type="number" formControlName="timeout_sec" />
          </label>
          <label>
            Ожидаемый статус
            <input type="number" formControlName="expected_status" />
          </label>
        </div>
        @if (form.controls.interval_sec.invalid || form.controls.timeout_sec.invalid || form.controls.expected_status.invalid) {
          <p class="field-error">Интервал 30-3600, таймаут 1-30, статус 100-599</p>
        }
        <label class="check">
          <input type="checkbox" formControlName="is_active" />
          Проверять автоматически
        </label>
        @if (error()) {
          <p class="error">{{ error() }}</p>
        }
        <div class="row">
          <button class="btn" type="submit" [disabled]="loading()">
            {{ loading() ? 'Сохранение...' : 'Сохранить' }}
          </button>
          <a class="btn secondary" routerLink="/dashboard">Отмена</a>
        </div>
      </form>
    </section>
  `,
})
export class MonitorFormComponent {
  private fb = inject(FormBuilder);
  private api = inject(MonitorsService);
  private router = inject(Router);
  private route = inject(ActivatedRoute);

  readonly editId = Number(this.route.snapshot.paramMap.get('id')) || null;
  readonly loading = signal(false);
  readonly error = signal<string | null>(null);

  readonly form = this.fb.nonNullable.group({
    name: ['', [Validators.required, Validators.maxLength(100)]],
    url: ['', [Validators.required, Validators.maxLength(2048), Validators.pattern(/^https?:\/\/\S+$/i)]],
    interval_sec: [60, [Validators.required, Validators.min(30), Validators.max(3600)]],
    timeout_sec: [10, [Validators.required, Validators.min(1), Validators.max(30)]],
    expected_status: [200, [Validators.required, Validators.min(100), Validators.max(599)]],
    is_active: [true],
  });

  constructor() {
    if (this.editId) {
      this.loading.set(true);
      this.api.get(this.editId).pipe(finalize(() => this.loading.set(false))).subscribe({
        next: (m) => this.form.patchValue(m),
        error: (err) => this.error.set(apiError(err, 'Монитор не найден')),
      });
    }
  }

  submit(): void {
    if (this.form.invalid) {
      this.form.markAllAsTouched();
      return;
    }
    this.loading.set(true);
    this.error.set(null);

    const body = this.form.getRawValue();
    const call$ = this.editId ? this.api.update(this.editId, body) : this.api.create(body);

    call$.pipe(finalize(() => this.loading.set(false))).subscribe({
      next: () => this.router.navigateByUrl('/dashboard'),
      error: (err) => this.error.set(apiError(err)),
    });
  }
}