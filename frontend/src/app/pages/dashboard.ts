import { Component, OnInit, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { ApiService } from '../core/api.service';
import { AuthService } from '../core/auth.service';
import { AutoRefreshService } from '../core/auto-refresh.service';
import { ToastService } from '../core/toast.service';
import { AgentPanel } from '../shared/agent-panel';
import { FaPipe, MoneyPipe } from '../shared/pipes';
import { Badge, Loading, TaskTable } from '../shared/ui';

@Component({ selector: 'app-dashboard', imports: [RouterLink, TaskTable, Badge, Loading, FaPipe, MoneyPipe, AgentPanel], templateUrl: './dashboard.html' })
export class Dashboard implements OnInit {
  private api = inject(ApiService); private toast = inject(ToastService); private route = inject(ActivatedRoute);
  auth = inject(AuthService);
  d = signal<any>(null);
  titles: Record<string, string> = { super_admin: 'داشبورد مدیر ارشد پلتفرم', org_manager: 'داشبورد مدیر سازمان', project_manager: 'داشبورد مدیر پروژه',
    supervisor: 'میز نظارت', developer: 'میز کار مهندس نرم‌افزار', support: 'میز پشتیبانی و عملیات', customer: 'پنل مشتری' };
  private autoSub = inject(AutoRefreshService).ticks$.pipe(takeUntilDestroyed()).subscribe(() => this.refresh());
  ngOnInit() {
    if (this.route.snapshot.queryParamMap.get('denied')) this.toast.show('شما به آن بخش دسترسی ندارید.', 'warning');
    this.refresh();
  }
  refresh() { this.api.get('dashboard').subscribe({ next: r => this.d.set(r), error: e => { if (!this.d()) this.toast.error(e); } }); }
  max(rows: any[]) { return Math.max(1, ...(rows || []).map(r => +r.n)); }
  pct(a: number, b: number) { return b ? Math.min(100, Math.round(100 * a / b)) : 0; }
}
