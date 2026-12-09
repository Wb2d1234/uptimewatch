import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';

import { AuthService } from './auth.service';

describe('AuthService', () => {
  let service: AuthService;
  let http: HttpTestingController;

  beforeEach(() => {
    localStorage.clear();
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        provideRouter([{ path: 'login', children: [] }]),
      ],
    });
    service = TestBed.inject(AuthService);
    http = TestBed.inject(HttpTestingController);
  });

  afterEach(() => {
    http.verify();
    localStorage.clear();
  });

  function doLogin(): void {
    service.login({ email: 'a@b.co', password: 'password123' }).subscribe();
    const req = http.expectOne('/api/auth/login');
    expect(req.request.method).toBe('POST');
    expect(req.request.body).toEqual({ email: 'a@b.co', password: 'password123' });
    req.flush({ token: 'tok', user: { id: 1, email: 'a@b.co' } });
  }

  it('starts logged out', () => {
    expect(service.isLoggedIn()).toBe(false);
    expect(service.token()).toBeNull();
  });

  it('stores token and user after login', () => {
    doLogin();
    expect(service.isLoggedIn()).toBe(true);
    expect(service.token()).toBe('tok');
    expect(service.user()?.email).toBe('a@b.co');
    expect(localStorage.getItem('uw_token')).toBe('tok');
  });

  it('clears everything on logout', () => {
    doLogin();
    service.logout();
    expect(service.isLoggedIn()).toBe(false);
    expect(service.user()).toBeNull();
    expect(localStorage.getItem('uw_token')).toBeNull();
    expect(localStorage.getItem('uw_user')).toBeNull();
  });
});