import { inject } from '@angular/core';
import { Routes } from '@angular/router';
import { catchError, of } from 'rxjs';
import { ApiService } from './core/api.service';
import { authGuard, loginGuard, permGuard } from './core/guards';
import { Shell } from './layout/shell';
import { Login } from './pages/login';

const page = (perm?: string) => ({ canActivate: [permGuard], data: perm ? { perm } : {} });

export const routes: Routes = [
  { path: 'login', component: Login, canActivate: [loginGuard], title: 'ورود' },
  {
    path: '', component: Shell, canActivate: [authGuard], children: [
      { path: '', pathMatch: 'full', redirectTo: 'dashboard' },
      { path: 'dashboard', loadComponent: () => import('./pages/dashboard').then(m => m.Dashboard), title: 'داشبورد' },
      { path: 'tasks', loadComponent: () => import('./pages/tasks').then(m => m.TaskList), title: 'تسک‌ها' },
      { path: 'tasks/new', loadComponent: () => import('./pages/tasks').then(m => m.TaskForm), title: 'تعریف تسک' },
      { path: 'tasks/:key', loadComponent: () => import('./pages/tasks').then(m => m.TaskDetail), title: 'تسک' },
      { path: 'tasks/:key/edit', loadComponent: () => import('./pages/tasks').then(m => m.TaskForm), resolve: {
        taskData: (route: any) => {
          const api = inject(ApiService);
          const key = route.paramMap.get('key') || '';
          return api.get(`tasks/${key}`).pipe(catchError((e: any) => of({ __error: e })));
        }
      }, title: 'ویرایش تسک' },
      { path: 'task-store', loadComponent: () => import('./pages/task-store').then(m => m.TaskStore), title: 'انبار تسک', ...page('task_store') },
      { path: 'projects', loadComponent: () => import('./pages/projects').then(m => m.Projects), title: 'پروژه‌ها', ...page('projects') },
      { path: 'projects/:id', pathMatch: 'full', redirectTo: 'projects/:id/board' },
      { path: 'projects/:id/board', loadComponent: () => import('./pages/projects').then(m => m.Board), title: 'برد پروژه', ...page('board') },
      { path: 'projects/:id/board/board', redirectTo: 'projects/:id/board' },
      { path: 'tickets', loadComponent: () => import('./pages/tickets').then(m => m.Tickets), title: 'تیکت‌ها' },
      { path: 'tickets/new', loadComponent: () => import('./pages/tickets').then(m => m.TicketNew), title: 'تیکت جدید' },
      { path: 'tickets/:id', loadComponent: () => import('./pages/tickets').then(m => m.TicketDetail), title: 'تیکت' },
      { path: 'mail', loadComponent: () => import('./pages/tickets').then(m => m.Mail), title: 'پیام‌ها' },
      { path: 'mail/:id', loadComponent: () => import('./pages/tickets').then(m => m.Mail), title: 'پیام‌ها' },
      { path: 'chat', loadComponent: () => import('./pages/chat').then(m => m.Chat), title: 'چت باکس' },
      { path: 'letters', loadComponent: () => import('./pages/supervision').then(m => m.Letters), title: 'نامه‌ها', ...page('letters') },
      { path: 'letters/:id', loadComponent: () => import('./pages/supervision').then(m => m.Letters), title: 'نامه‌ها', ...page('letters') },
      { path: 'reviews', loadComponent: () => import('./pages/supervision').then(m => m.Reviews), title: 'بررسی سورس', ...page('code_reviews') },
      { path: 'followups', loadComponent: () => import('./pages/supervision').then(m => m.Followups), title: 'پیگیری‌ها' },
      { path: 'satisfaction', loadComponent: () => import('./pages/finance').then(m => m.Satisfaction), title: 'رضایت‌مندی', ...page('satisfaction') },
      { path: 'points', loadComponent: () => import('./pages/points').then(m => m.Points), title: 'امتیاز و پاداش', ...page('my_score') },
      { path: 'payments', loadComponent: () => import('./pages/finance').then(m => m.Payments), title: 'واریزی‌ها', ...page('payments') },
      { path: 'reports', loadComponent: () => import('./pages/finance').then(m => m.Reports), title: 'گزارش‌ها', ...page('reports') },
      { path: 'agent', loadComponent: () => import('./pages/admin').then(m => m.AgentPage), title: 'ایجنت راهکار' },
      { path: 'admin/orgs', loadComponent: () => import('./pages/admin').then(m => m.Orgs), title: 'سازمان‌ها', ...page('orgs') },
      { path: 'admin/units', loadComponent: () => import('./pages/admin').then(m => m.Units), title: 'واحدها', ...page('units') },
      { path: 'admin/users', loadComponent: () => import('./pages/admin').then(m => m.Users), title: 'کاربران', ...page('users') },
      { path: 'admin/audit', loadComponent: () => import('./pages/admin').then(m => m.Audit), title: 'لاگ ممیزی', ...page('audit') },
      { path: 'admin/api', loadComponent: () => import('./pages/admin').then(m => m.ApiExplorer), title: 'API', ...page('api_explorer') },
      { path: 'admin/agent', loadComponent: () => import('./pages/admin').then(m => m.AgentConsole), title: 'کنسول ایجنت', ...page('agent_console') },
      { path: 'notifications', loadComponent: () => import('./pages/admin').then(m => m.Notifications), title: 'اعلان‌ها' },
      { path: 'trash', loadComponent: () => import('./pages/trash').then(m => m.Trash), title: 'سطل زباله' },
      { path: 'profile', loadComponent: () => import('./pages/admin').then(m => m.Profile), title: 'پروفایل' },
      { path: '**', loadComponent: () => import('./pages/not-found').then(m => m.NotFound), title: 'صفحه پیدا نشد' },
    ],
  },
  { path: '**', redirectTo: 'login' },
];