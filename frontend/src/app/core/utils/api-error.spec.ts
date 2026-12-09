import { HttpErrorResponse } from '@angular/common/http';

import { apiError } from './api-error';

describe('apiError', () => {
  it('extracts the backend message', () => {
    const err = new HttpErrorResponse({ status: 400, error: { error: 'bad input' } });
    expect(apiError(err)).toBe('bad input');
  });

  it('reports an unreachable server', () => {
    const err = new HttpErrorResponse({ status: 0 });
    expect(apiError(err)).toBe('Сервер недоступен');
  });

  it('falls back for unknown errors', () => {
    expect(apiError(new Error('x'), 'fallback')).toBe('fallback');
    expect(apiError(new HttpErrorResponse({ status: 500, error: 'oops' }), 'fallback')).toBe('fallback');
  });
});