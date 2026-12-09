import { Component, inject } from '@angular/core';
import { RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';
import { AuthService } from './core/services/auth.service';

@Component({
  selector: 'app-root',
  standalone: true,
  imports: [RouterOutlet, RouterLink, RouterLinkActive],
  template: `
    <header class="nav">
      <a class="brand" routerLink="/about">UptimeWatch</a>
      <nav>
        <a routerLink="/about" routerLinkActive="active">О сервисе</a>
        @if (auth.isLoggedIn()) {
          <a routerLink="/dashboard" routerLinkActive="active">Мониторы</a>
          <a routerLink="/reports" routerLinkActive="active">Отчёт</a>
          <span class="muted">{{ auth.user()?.email }}</span>
          <button class="link" (click)="auth.logout()">Выйти</button>
        } @else {
          <a routerLink="/login" routerLinkActive="active">Вход</a>
          <a routerLink="/register" routerLinkActive="active">Регистрация</a>
        }
      </nav>
    </header>
    <main>
      <router-outlet />
    </main>
  `,
})
export class App {
  readonly auth = inject(AuthService);
}