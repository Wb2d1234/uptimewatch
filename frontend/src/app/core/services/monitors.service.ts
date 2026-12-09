import { HttpClient, HttpParams } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';

import { Check, Incident, Monitor, MonitorRequest, Range, SeriesPoint } from '../models/models';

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

  series(id: number, range: Range): Observable<SeriesPoint[]> {
    return this.http.get<SeriesPoint[]>(`${this.base}/${id}/series`, { params: new HttpParams().set('range', range) });
  }

  checks(id: number, limit = 50): Observable<Check[]> {
    return this.http.get<Check[]>(`${this.base}/${id}/checks`, { params: new HttpParams().set('limit', limit) });
  }

  incidents(id: number, limit = 20): Observable<Incident[]> {
    return this.http.get<Incident[]>(`${this.base}/${id}/incidents`, { params: new HttpParams().set('limit', limit) });
  }
}