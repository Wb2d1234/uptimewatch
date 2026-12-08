import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';

import { Monitor, MonitorRequest } from '../models/models';

@Injectable({ providedIn: 'root' })
export class MonitorsService {
  private http = inject(HttpClient);
  private readonly base = '/api/monitors';

  list(): Observable<Monitor[]> {
    return this.http.get<Monitor[]>(this.base);
  }

  get(id: number): Observable<Monitor> {
    return this.http.get<Monitor>(`${this.base}/${id}`);
  }

  create(req: MonitorRequest): Observable<Monitor> {
    return this.http.post<Monitor>(this.base, req);
  }

  update(id: number, req: MonitorRequest): Observable<Monitor> {
    return this.http.put<Monitor>(`${this.base}/${id}`, req);
  }

  remove(id: number): Observable<void> {
    return this.http.delete<void>(`${this.base}/${id}`);
  }
}