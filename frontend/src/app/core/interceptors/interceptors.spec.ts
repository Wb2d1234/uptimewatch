import { HttpClient, provideHttpClient, withInterceptors } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';

import { errorInterceptor } from './error.interceptor';
import { jwtInterceptor } from './jwt.interceptor';

describe('HTTP interceptors', () => {
  let client: HttpClient;
  let http: HttpTestingController;

  beforeEach(() => {
    localStorage.clear();
    localStorage.setItem('uw_token', 'abc');
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(withInterceptors([jwtInterceptor, errorInterceptor])),
        provideHttpClientTesting(),
        provideRouter([{ path: 'login', children: [] }]),
      ],
    });
    client = TestBed.inject(HttpClient);
    http = TestBed.inject(HttpTestingController);
  });

  afterEach(() => {
    http.verify();
    localStorage.clear();
  });

  it('adds the Bearer token to API calls', () => {
    client.get('/api/monitors').subscribe();
    const req = http.expectOne('/api/monitors');
    expect(req.request.headers.get('Authorization')).toBe('Bearer abc');
    req.flush([]);
  });

  it('does not leak the token to other hosts', () => {
    client.get('https://other.example.com/data').subscribe();
    const req = http.expectOne('https://other.example.com/data');
    expect(req.request.headers.has('Authorization')).toBe(false);
    req.flush({});
  });

  it('logs out on 401 from a protected endpoint', () => {
    client.get('/api/monitors').subscribe({ error: () => undefined });
    http.expectOne('/api/monitors').flush('', { status: 401, statusText: 'Unauthorized' });
    expect(localStorage.getItem('uw_token')).toBeNull();
  });

  it('keeps the session on 401 from the login endpoint (wrong password)', () => {
    client.post('/api/auth/login', {}).subscribe({ error: () => undefined });
    http.expectOne('/api/auth/login').flush('', { status: 401, statusText: 'Unauthorized' });
    expect(localStorage.getItem('uw_token')).toBe('abc');
  });
});