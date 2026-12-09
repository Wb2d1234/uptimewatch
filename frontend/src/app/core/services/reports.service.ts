import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';

import { UptimeRow } from '../models/models';

@Injectable({ providedIn: 'root' })
export class ReportsService {
  private http = inject(HttpClient);

  uptime(): Observable<UptimeRow[]> {
    return this.http.get<UptimeRow[]>('/api/reports/uptime');
  }
}