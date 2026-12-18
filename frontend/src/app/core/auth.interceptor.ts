import { HttpErrorResponse, HttpInterceptorFn, HttpRequest } from '@angular/common/http';
import { inject } from '@angular/core';
import { catchError, switchMap, throwError } from 'rxjs';
import { AuthService } from './auth.service';

const withHeaders = (req: HttpRequest<unknown>, token: string | null, inbox: number | null) => {
  const headers: Record<string, string> = {};
  if (token) headers['Authorization'] = `Bearer ${token}`;
  if (inbox) headers['X-Inbox-For'] = String(inbox);
  return Object.keys(headers).length ? req.clone({ setHeaders: headers }) : req;
};

export const authInterceptor: HttpInterceptorFn = (req, next) => {
  const auth = inject(AuthService);
  const skip = req.url.includes('/auth/login') || req.url.includes('/auth/refresh');
  const inbox = req.method !== 'GET' && req.url.includes('/api/tasks') && auth.is('super_admin') ? (auth.activeInbox()?.id ?? null) : null;
  const send = (token: string | null) => next(withHeaders(req, token, inbox));
  return send(skip ? null : auth.access).pipe(
    catchError((err: HttpErrorResponse) => {
      if (err.status !== 401 || skip) return throwError(() => err);
      return auth.refreshToken().pipe(switchMap(token => {
        if (!token) { auth.logout(false); return throwError(() => err); }
        return send(token);
      }));
    }),
  );
};
