import { Routes } from '@angular/router';
import { authGuard } from './core/guards/auth.guard';
import { AboutComponent } from './features/about/about.component';
import { AuthComponent } from './features/auth/auth.component';
import { DashboardComponent } from './features/dashboard/dashboard.component';
import { MonitorFormComponent } from './features/monitor-form/monitor-form.component';

export const routes: Routes = [
  { path: '', pathMatch: 'full', redirectTo: 'about' },
  { path: 'about', component: AboutComponent, title: 'О сервисе' },
  { path: 'login', component: AuthComponent, data: { mode: 'login' }, title: 'Вход' },
  { path: 'register', component: AuthComponent, data: { mode: 'register' }, title: 'Регистрация' },
  { path: 'dashboard', component: DashboardComponent, canActivate: [authGuard], title: 'Мониторы' },
  { path: 'monitors/new', component: MonitorFormComponent, canActivate: [authGuard], title: 'Новый монитор' },
  { path: 'monitors/:id/edit', component: MonitorFormComponent, canActivate: [authGuard], title: 'Редактирование' },
  { path: '**', redirectTo: 'about' },
];