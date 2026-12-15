import { HttpErrorResponse, HttpInterceptorFn, HttpRequest } from '@angular/common/http';
import { inject } from '@angular/core';
import { catchError, switchMap, throwError } from 'rxjs';
import { AuthService } from './auth.service';

const withToken = (req: HttpRequest<unknown>, token: string | null) =>
  token ? req.clone({ setHeaders: { Authorization: `Bearer ${token}` } }) : req;

export const authInterceptor: HttpInterceptorFn = (req, next) => {
  const auth = inject(AuthService);
  const skip = req.url.includes('/auth/login') || req.url.includes('/auth/refresh');
  return next(skip ? req : withToken(req, auth.access)).pipe(
    catchError((err: HttpErrorResponse) => {
      if (err.status !== 401 || skip) return throwError(() => err);
      return auth.refreshToken().pipe(switchMap(token => {
        if (!token) { auth.logout(false); return throwError(() => err); }
        return next(withToken(req, token));
      }));
    }),
  );
};
