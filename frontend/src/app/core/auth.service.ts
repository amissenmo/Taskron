import { HttpClient } from '@angular/common/http';
import { Injectable, computed, inject, signal } from '@angular/core';
import { Router } from '@angular/router';
import { Observable, catchError, firstValueFrom, map, of, shareReplay, tap } from 'rxjs';
import { Me } from './models';

const ACCESS = 'crm.access', REFRESH = 'crm.refresh';

@Injectable({ providedIn: 'root' })
export class AuthService {
  private http = inject(HttpClient);
  private router = inject(Router);
  readonly user = signal<Me | null>(null);
  readonly perms = computed(() => this.user()?.perms || {});
  private refreshing$: Observable<string | null> | null = null;

  get access(): string | null { return localStorage.getItem(ACCESS) || sessionStorage.getItem(ACCESS); }
  get refresh(): string | null { return localStorage.getItem(REFRESH) || sessionStorage.getItem(REFRESH); }
  private store(): Storage { return localStorage.getItem(REFRESH) ? localStorage : sessionStorage; }

  can(p: string): boolean { return !!this.perms()[p]; }
  is(...roles: string[]): boolean { return roles.includes(this.user()?.role || ''); }

  login(username: string, password: string, remember: boolean) {
    return this.http.post<any>('/api/auth/login', { username, password }).pipe(tap(r => {
      this.clear();
      const s = remember ? localStorage : sessionStorage;
      s.setItem(ACCESS, r.access); s.setItem(REFRESH, r.refresh);
      this.user.set(r.user);
    }));
  }

  async ensureUser(): Promise<Me | null> {
    if (this.user()) return this.user();
    if (!this.access && !this.refresh) return null;
    try { const me = await firstValueFrom(this.http.get<Me>('/api/auth/me')); this.user.set(me); return me; }
    catch { this.clear(); return null; }
  }

  refreshToken(): Observable<string | null> {
    const rt = this.refresh;
    if (!rt) return of(null);
    if (!this.refreshing$) {
      this.refreshing$ = this.http.post<any>('/api/auth/refresh', { refresh: rt }).pipe(
        map(r => { const s = this.store(); s.setItem(ACCESS, r.access); s.setItem(REFRESH, r.refresh); return r.access as string; }),
        catchError(() => of(null)), tap(() => (this.refreshing$ = null)), shareReplay(1));
    }
    return this.refreshing$;
  }

  logout(callServer = true) {
    if (callServer && this.access) this.http.post('/api/auth/logout', {}).subscribe({ error: () => {} });
    this.clear(); this.user.set(null); this.router.navigate(['/login']);
  }
  clear() { [localStorage, sessionStorage].forEach(s => { s.removeItem(ACCESS); s.removeItem(REFRESH); }); }
}
