import { inject } from '@angular/core';
import { CanActivateFn, Router } from '@angular/router';
import { AdminAccessService } from '../services/admin-access.service';
import { AuthService } from '../services/auth.service';
import { safeReturnUrl } from '../services/auth-session';
import { ModeService } from '../services/mode.service';
import { OnboardingService } from '../services/onboarding.service';

export const authGuard: CanActivateFn = async (route, state) => {
  const auth = inject(AuthService);
  const router = inject(Router);
  const onboarding = inject(OnboardingService);
  const sessionId = auth.sessionId();
  if (!sessionId)
    return router.createUrlTree(['/login'], {
      queryParams: { returnUrl: safeReturnUrl(state.url) },
    });
  const path = route.routeConfig?.path;
  if (path === 'admin') return true;

  const isAdmin = await inject(AdminAccessService).canAccess();
  if (auth.sessionId() !== sessionId) return false;
  if (isAdmin) return router.parseUrl('/admin');
  if (path === 'onboarding') return true;

  try {
    if (!(await onboarding.required())) return true;
  } catch {
    // A failed status check must not turn an existing account into a new account.
    return true;
  }
  return router.createUrlTree(['/onboarding'], {
    queryParams: { returnUrl: safeReturnUrl(state.url) },
  });
};

export const guestGuard: CanActivateFn = async (route) => {
  const auth = inject(AuthService);
  const router = inject(Router);
  const mode = inject(ModeService);
  const sessionId = auth.sessionId();
  if (!sessionId) return true;

  const isAdmin = await inject(AdminAccessService).canAccess();
  if (auth.sessionId() !== sessionId) return false;
  if (isAdmin) return router.parseUrl('/admin');

  return router.parseUrl(safeReturnUrl(route.queryParamMap.get('returnUrl')) || mode.home());
};
