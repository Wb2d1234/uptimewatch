import { Component, inject, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { ActivatedRoute, Router, RouterLink } from '@angular/router';
import { finalize } from 'rxjs';

import { AuthService } from '../../core/services/auth.service';
import { apiError } from '../../core/utils/api-error';

@Component({
  selector: 'app-auth',
  standalone: true,
  imports: [ReactiveFormsModule, RouterLink],
  template: `
    <section class="card narrow">
      <h1>{{ isRegister ? 'Регистрация' : 'Вход' }}</h1>
      <form [formGroup]="form" (ngSubmit)="submit()">
        <label>
          Email
          <input type="email" formControlName="email" autocomplete="email" />
        </label>
        @if (form.controls.email.touched && form.controls.email.invalid) {
          <p class="field-error">Введите корректный email</p>
        }
        <label>
          Пароль
          <input type="password" formControlName="password" [attr.autocomplete]="isRegister ? 'new-password' : 'current-password'" />
        </label>
        @if (form.controls.password.touched && form.controls.password.invalid) {
          <p class="field-error">Пароль: от 8 до 72 символов</p>
        }
        @if (error()) {
          <p class="error">{{ error() }}</p>
        }
        <button class="btn" type="submit" [disabled]="loading()">
          {{ loading() ? 'Подождите...' : isRegister ? 'Зарегистрироваться' : 'Войти' }}
        </button>
      </form>
      <p class="muted">
        @if (isRegister) {
          Уже есть аккаунт? <a routerLink="/login">Войти</a>
        } @else {
          Нет аккаунта? <a routerLink="/register">Зарегистрироваться</a>
        }
      </p>
    </section>
  `,
})
export class AuthComponent {
  private fb = inject(FormBuilder);
  private auth = inject(AuthService);
  private router = inject(Router);
  private route = inject(ActivatedRoute);

  readonly isRegister = this.route.snapshot.data['mode'] === 'register';
  readonly loading = signal(false);
  readonly error = signal<string | null>(null);

  readonly form = this.fb.nonNullable.group({
    email: ['', [Validators.required, Validators.email, Validators.maxLength(254)]],
    password: ['', [Validators.required, Validators.minLength(8), Validators.maxLength(72)]],
  });

  submit(): void {
    if (this.form.invalid) {
      this.form.markAllAsTouched();
      return;
    }
    this.loading.set(true);
    this.error.set(null);

    const req = this.form.getRawValue();
    const call$ = this.isRegister ? this.auth.register(req) : this.auth.login(req);

    call$.pipe(finalize(() => this.loading.set(false))).subscribe({
      next: () => this.router.navigateByUrl(this.returnUrl()),
      error: (err) => this.error.set(apiError(err)),
    });
  }

  private returnUrl(): string {
    const url = this.route.snapshot.queryParamMap.get('returnUrl');
    return url && url.startsWith('/') && !url.startsWith('//') ? url : '/dashboard';
  }
}