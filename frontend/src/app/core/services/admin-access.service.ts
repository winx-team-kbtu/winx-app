import { HttpClient, HttpErrorResponse } from '@angular/common/http';
import { Injectable } from '@angular/core';
import { firstValueFrom, timeout } from 'rxjs';
import { AuthService } from './auth.service';
import type { ApiResponse } from './profile.service';

@Injectable({ providedIn: 'root' })
export class AdminAccessService {
  private checked?: { sessionId: string; allowed: Promise<boolean> };

  constructor(
    private http: HttpClient,
    private auth: AuthService,
  ) {}

  canAccess(): Promise<boolean> {
    const sessionId = this.auth.sessionId();
    if (!sessionId) return Promise.resolve(false);
    if (this.checked?.sessionId === sessionId) return this.checked.allowed;

    const allowed = firstValueFrom(
      this.http.get<ApiResponse<unknown[]>>('/api/v1/admin/catalog').pipe(timeout(15000)),
    ).then(
      (response) =>
        this.auth.sessionId() === sessionId && response?.success === true && Array.isArray(response.data),
      (error) => {
        const denied = error instanceof HttpErrorResponse && error.status === 403;
        if (!denied && this.checked?.sessionId === sessionId) this.checked = undefined;
        return false;
      },
    );
    this.checked = { sessionId, allowed };
    return allowed;
  }
}
