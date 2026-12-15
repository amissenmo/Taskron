import { inject } from '@angular/core';
import { CanActivateFn, Router } from '@angular/router';
import { AuthService } from './auth.service';

export const authGuard: CanActivateFn = async (_r, state) => {
  const auth = inject(AuthService), router = inject(Router);
  return (await auth.ensureUser()) ? true : router.createUrlTree(['/login'], { queryParams: { next: state.url } });
};

/** route data: { perm: 'audit' } — the server checks again on every request. */
export const permGuard: CanActivateFn = async (route) => {
  const auth = inject(AuthService), router = inject(Router);
  const me = await auth.ensureUser();
  if (!me) return router.createUrlTree(['/login']);
  const perm = route.data['perm'] as string | undefined;
  return !perm || me.perms[perm] ? true : router.createUrlTree(['/dashboard'], { queryParams: { denied: 1 } });
};

export const loginGuard: CanActivateFn = async () => {
  const auth = inject(AuthService), router = inject(Router);
  return (await auth.ensureUser()) ? router.createUrlTree(['/dashboard']) : true;
};
