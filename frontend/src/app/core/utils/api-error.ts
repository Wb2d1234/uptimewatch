import { HttpErrorResponse } from '@angular/common/http';

export function apiError(err: unknown, fallback = 'Что-то пошло не так, попробуйте ещё раз'): string {
  if (err instanceof HttpErrorResponse) {
    if (err.status === 0) {
      return 'Сервер недоступен';
    }
    const msg = err.error?.error;
    if (typeof msg === 'string' && msg) {
      return msg;
    }
  }
  return fallback;
}