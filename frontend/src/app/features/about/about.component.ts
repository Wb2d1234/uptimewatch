import { Component } from '@angular/core';
import { RouterLink } from '@angular/router';

@Component({
  selector: 'app-about',
  standalone: true,
  imports: [RouterLink],
  template: `
    <section class="card">
      <h1>UptimeWatch</h1>
      <p>
        Сервис мониторинга доступности сайтов и API. Добавьте адрес, и сервер будет регулярно
        проверять его, сохранять время ответа и фиксировать инциденты.
      </p>
      <ul>
        <li>Проверки по расписанию от 30 секунд до 1 часа</li>
        <li>История проверок, аптайм за 24 часа, 7 и 30 дней</li>
        <li>Защита от обращений к внутренним адресам (SSRF)</li>
        <li>Приватные данные: каждый пользователь видит только свои мониторы</li>
      </ul>
      <p class="muted">Стек: Angular, Go + Gin, PostgreSQL, Docker.</p>
      <a class="btn" routerLink="/register">Начать</a>
    </section>
  `,
})
export class AboutComponent {}