import { Component, OnInit, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { FormsModule } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { ApiService } from '../core/api.service';
import { AuthService } from '../core/auth.service';
import { AutoRefreshService } from '../core/auto-refresh.service';
import { ToastService } from '../core/toast.service';
import { FaPipe } from '../shared/pipes';
import { Loading, Pager } from '../shared/ui';

// Performance points come only from the 1-5 star rating the task creator sets.
// They are awarded automatically to the completer when the task is marked done.
@Component({
  selector: 'app-points', imports: [FormsModule, RouterLink, FaPipe, Pager, Loading],
  template: `
<div class="page-head"><div><h1>گزارش امتیازها و عملکرد</h1>
  <div class="sub">امتیازها فقط از ستارههایی که ایجادکننده هنگام تعریف تسک میدهد بهدست میآیند و پس از انجام تسک به مسئول آن افزوده میشوند.</div></div></div>
@if (data(); as d) {
<div class="row g-3 mb-4">
  <div class="col-md-4"><div class="card kpi"><div><div class="l">امتیاز من</div><div class="v">{{ d.my_total | fa }}</div>
    <small class="text-muted">هر تسک انجامشده تا ۵ امتیاز</small></div>
    <div class="i" style="background:#fff4e0;color:#9a5b00"><i class="bi bi-star-fill"></i></div></div></div>
  <div class="col-md-4"><div class="card kpi"><div><div class="l">مجموع امتیاز ثبت‌شده</div><div class="v">{{ totalPoints(d.summary) | fa }}</div>
    <small class="text-muted">بدون سقف امتیاز</small></div>
    <div class="i" style="background:#e4f6ec;color:#17723f"><i class="bi bi-trophy"></i></div></div></div>
  <div class="col-md-4"><div class="card kpi"><div><div class="l">تعداد ارزیابیها</div><div class="v">{{ d.summary?.length ? (d.summary[0].entries | fa) : '۰' }}</div>
    <small class="text-muted">تعداد تسکهای امتیازدار</small></div>
    <div class="i" style="background:#e8f0fb;color:#1e4e8c"><i class="bi bi-list-check"></i></div></div></div>
</div>

<div class="card mb-2"><div class="card-body py-2"><input class="form-control form-control-sm" style="max-width:340px" [(ngModel)]="q" placeholder="جستجوی زنده در کارشناسان، تسک‌ها و توضیحات…"></div></div>

@if (d.can_report) {
<div class="card mb-4"><div class="card-header"><i class="bi bi-people ms-1"></i>عملکرد کارکنان</div>
  <div class="table-responsive"><table class="table table-hover mb-0"><thead><tr>
    <th>رتبه</th><th>کارشناس</th><th>نقش</th><th>واحد</th><th>امتیاز</th><th>تسک های امتیازدار</th><th>نوع عملکرد</th>
  </tr></thead><tbody>
    @for (r of filteredSummary(d.summary); track r.id; let i = $index) {<tr style="cursor:pointer" [class.table-active]="selectedUser() === r.name" [class.rank-1]="i === 0 && r.points > 0" (click)="toggleUser(r.name)">
      <td>{{ i + 1 | fa }}</td><td><b>{{ r.name }}</b></td><td class="small">{{ r.role_label }}</td><td class="small">{{ r.unit || '—' }}</td>
      <td><b class="pts">{{ r.points | fa }}</b></td><td>{{ r.entries | fa }}</td>
      <td><span class="badge" [class.bg-success-subtle]="r.points >= d.threshold" [class.text-success-emphasis]="r.points >= d.threshold" [class.bg-primary-subtle]="r.points > 0 && r.points < d.threshold" [class.text-primary-emphasis]="r.points > 0 && r.points < d.threshold" [class.bg-secondary-subtle]="r.points === 0" [class.text-secondary-emphasis]="r.points === 0">{{ performance(r.points, d.threshold) }}</span></td></tr>}
    @empty {<tr><td colspan="7" class="text-center text-muted py-4">کارکنانی برای نمایش وجود ندارند.</td></tr>}
  </tbody></table></div>
</div>
}

<div class="card"><div class="card-header d-flex justify-content-between align-items-center"><span class="d-inline-flex align-items-center gap-2"><span>{{ d.can_report ? 'آخرین امتیازهای تسک ها' : 'امتیازهای تسک های من' }}</span>@if (selectedUser()) {<span class="badge bg-primary-subtle text-primary">{{ selectedUser() }}</span>}</span>@if (selectedUser()) {<button type="button" class="btn btn-sm btn-outline-secondary" (click)="selectedUser.set('')">نمایش همه</button>}</div>
  <div class="table-responsive"><table class="table table-hover mb-0"><thead><tr><th>تسک</th><th>کارشناس</th><th>امتیاز</th><th>توضیح</th><th>تاریخ</th></tr></thead><tbody>
    @for (p of filteredEntries(d.results); track p.id) {<tr [style.cursor]="p.task_key ? 'pointer' : 'default'" [routerLink]="p.task_key ? ['/tasks', p.task_key] : null">
      <td class="small">@if (p.task_key) {<a class="mono" [routerLink]="['/tasks', p.task_key]">{{ p.task_key }}</a>@if (p.task_title) {<div class="text-muted">{{ p.task_title }}</div>}} @else {<span class="text-muted">—</span>}</td>
      <td class="small">{{ p.user }}</td><td><span class="pts">+{{ p.points | fa }}</span></td><td class="small">{{ p.note || '—' }}</td><td class="small text-nowrap">{{ p.created_at | fa }}</td></tr>}
    @empty {<tr><td colspan="5" class="text-center text-muted py-4">هنوز امتیازی ثبت نشده است.</td></tr>}
  </tbody></table></div>
  <app-pager [page]="d.page" [pages]="d.pages" [count]="d.count" (go)="load($event)" />
</div>
} @else {<app-loading />}`,
})
export class Points implements OnInit {
  private api = inject(ApiService); private toast = inject(ToastService);
  data = signal<any>(null);
  q = '';
  selectedUser = signal('');
  toggleUser(name: string) {
    this.selectedUser.set(this.selectedUser() === name ? '' : name);
  }
  filteredSummary(list: any[]) {
    const query = this.q.trim().toLowerCase();
    if (!query) return list || [];
    return (list || []).filter((r: any) => `${r.name || ''} ${r.role_label || ''} ${r.unit || ''}`.toLowerCase().includes(query));
  }
  filteredEntries(list: any[]) {
    const query = this.q.trim().toLowerCase();
    const sel = this.selectedUser();
    return (list || []).filter((p: any) => {
      if (sel && p.user !== sel) return false;
      if (!query) return true;
      return `${p.task_key || ''} ${p.task_title || ''} ${p.user || ''} ${p.note || ''}`.toLowerCase().includes(query);
    });
  }

  private autoSub = inject(AutoRefreshService).ticks$.pipe(takeUntilDestroyed()).subscribe(() => {
    this.api.get('points', { page: this.data()?.page || 1 }).subscribe({ next: r => this.data.set(r), error: () => {} });
  });
  ngOnInit() { this.load(1); }
  load(p: number) { this.api.get('points', { page: p }).subscribe({ next: r => this.data.set(r), error: e => this.toast.error(e) }); }
  pct(a: number, b: number) { return b ? Math.min(100, Math.round(100 * a / b)) : 0; }
  totalPoints(rows: any[]) { return (rows || []).reduce((acc, r) => acc + Number(r?.points || 0), 0); }
  performance(points: number, threshold: number) {
    if (!points) return 'بدون تسک تکمیل‌شده در دوره';
    if (points >= threshold) return 'عالی';
    if (points >= Math.ceil(threshold / 2)) return 'خوب';
    return 'در حال پیشرفت';
  }
}
