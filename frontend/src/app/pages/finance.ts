import { AfterViewInit, Component, ElementRef, OnDestroy, OnInit, ViewChild, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { FormsModule } from '@angular/forms';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { Chart, registerables } from 'chart.js';
import { ApiService } from '../core/api.service';
import { AuthService } from '../core/auth.service';
import { AutoRefreshService } from '../core/auto-refresh.service';
import { MetaService } from '../core/meta.service';
import { ToastService } from '../core/toast.service';
import { JDateInput } from '../shared/jdate-input';
import { FaPipe, MoneyPipe } from '../shared/pipes';
import { Badge, ExcelButton, FieldError, Loading, Modal, Pager, Stars } from '../shared/ui';

Chart.register(...registerables);
Chart.defaults.font.family = 'Vazirmatn, Tahoma, sans-serif';

// ---------------------------------------------------------------- satisfaction
@Component({
  selector: 'app-satisfaction', imports: [FormsModule, RouterLink, ExcelButton, Pager, JDateInput, FaPipe, Stars],
  template: `
<div class="page-head"><div><h1>رضایت‌مندی مشتریان</h1><div class="sub">امتیازهای مشتریان به تیکت‌ها، تسک‌ها و پروژه‌ها</div></div><app-excel path="satisfaction" [params]="f" /></div>
@if (data(); as d) {
<div class="row g-3 mb-3">
  <div class="col-md-3 col-6"><div class="card kpi"><div><div class="l">میانگین امتیاز</div><div class="v">{{ d.summary.avg | fa }} <small class="fs-6 text-muted">از ۵</small></div></div><div class="i" style="background:#fff4e0;color:#9a5b00"><i class="bi bi-star-half"></i></div></div></div>
  <div class="col-md-3 col-6"><div class="card kpi"><div><div class="l">تعداد نظر</div><div class="v">{{ d.summary.n | fa }}</div></div><div class="i" style="background:#e8f0fb;color:#1e4e8c"><i class="bi bi-chat-square-heart"></i></div></div></div>
  <div class="col-md-3 col-6"><div class="card kpi"><div><div class="l">راضی (۴ و ۵)</div><div class="v text-success">{{ d.summary.happy | fa }}</div></div><div class="i" style="background:#e4f6ec;color:#17723f"><i class="bi bi-emoji-smile"></i></div></div></div>
  <div class="col-md-3 col-6"><div class="card kpi"><div><div class="l">ناراضی (۱ و ۲)</div><div class="v text-danger">{{ d.summary.unhappy | fa }}</div></div><div class="i" style="background:#fde8e8;color:#b91c1c"><i class="bi bi-emoji-frown"></i></div></div></div>
</div>
@if (d.staff_rank?.length) {
<div class="row g-3 mb-3">
  <div class="col-lg-6"><div class="card h-100"><div class="card-header">عملکرد کارشناسان (بهترین‌ها)</div>
    <div class="table-responsive"><table class="table table-sm mb-0"><thead><tr><th>#</th><th>کارشناس</th><th>میانگین</th><th>نظر</th><th>ناراضی</th></tr></thead><tbody>
      @for (r of d.staff_rank; track r.id; let i = $index) {<tr><td>{{ i + 1 | fa }}</td><td>{{ r.staff }}<div class="small text-muted">{{ r.role_label }}</div></td>
        <td><app-stars [value]="r.avg" /> <small class="text-muted">{{ r.avg | fa }}</small></td><td>{{ r.n | fa }}</td><td [class.text-danger]="r.unhappy">{{ r.unhappy | fa }}</td></tr>}
    </tbody></table></div></div></div>
  <div class="col-lg-6"><div class="card h-100"><div class="card-header">موارد نیازمند پیگیری (امتیاز ۳ و کمتر)</div>
    <div class="list-group list-group-flush">
      @for (c of d.concerns; track c.id) {<div class="list-group-item small">
        <div class="d-flex justify-content-between"><b>{{ c.staff || '—' }}</b><span class="text-muted">{{ c.created_at | fa }}</span></div>
        <div>امتیاز {{ c.score | fa }} · {{ c.target_label }}
          @if (c.target_type === 'ticket') {<a [routerLink]="['/tickets', c.target_id]">{{ c.target }}</a>} @else if (c.target_type === 'task') {<a [routerLink]="['/tasks', c.target]">{{ c.target }}</a>} @else {<span>{{ c.target }}</span>}
          <span class="text-muted"> · مشتری: {{ c.customer }}</span></div>
        @if (c.comment) {<div class="text-muted">«{{ c.comment }}»</div>}
      </div>}
      @empty {<div class="p-3 small text-muted">مورد نارضایتی ثبت نشده است.</div>}
    </div></div></div>
</div>}
}
<div class="filter-box row g-2 align-items-end">
  <div class="col-md-2"><label>امتیاز</label><select class="form-select form-select-sm" [(ngModel)]="f.score" (change)="load(1)"><option value="">همه</option>@for (i of [5,4,3,2,1]; track i) {<option [value]="i">{{ i | fa }}</option>}</select></div>
  <div class="col-md-3"><label>از تاریخ</label><app-jdate [small]="true" [(ngModel)]="f.from" /></div>
  <div class="col-md-3"><label>تا تاریخ</label><app-jdate [small]="true" [(ngModel)]="f.to" /></div>
  <div class="col-md-2"><button class="btn btn-sm btn-primary w-100" (click)="load(1)">اعمال</button></div>
</div>
<div class="card"><table class="table table-hover mb-0"><thead><tr><th>تاریخ</th><th>مشتری</th><th>موضوع</th><th>کارمند</th><th>امتیاز</th><th>نظر</th></tr></thead><tbody>
  @for (x of data()?.results; track x.id) {<tr><td class="small">{{ x.created_at | fa }}</td><td class="small">{{ x.customer }}<br><span class="text-muted">{{ x.company }}</span></td>
    <td class="small">{{ x.target_label }} @if (x.target_type === 'ticket') {<a [routerLink]="['/tickets', x.target_id]">{{ x.target }}</a>} @else if (x.target_type === 'task') {<a [routerLink]="['/tasks', x.target]">{{ x.target }}</a>} @else {<span>{{ x.target }}</span>}</td>
    <td class="small">{{ x.staff || '—' }}</td><td><app-stars [value]="x.score" /></td><td class="small">{{ x.comment }}</td></tr>}
  @empty {<tr><td colspan="6" class="text-center text-muted py-4">نظری ثبت نشده است.</td></tr>}
</tbody></table><app-pager [page]="data()?.page" [pages]="data()?.pages" [count]="data()?.count" (go)="load($event)" /></div>`,
})
export class Satisfaction implements OnInit {
  private api = inject(ApiService); private toast = inject(ToastService);
  data = signal<any>(null); f: any = { score: '', from: '', to: '' };
  private autoSub = inject(AutoRefreshService).ticks$.pipe(takeUntilDestroyed()).subscribe(() => {
    this.api.get('satisfaction', { ...this.f, page: this.data()?.page || 1 }).subscribe({ next: r => this.data.set(r), error: () => {} });
  });
  ngOnInit() { this.load(1); }
  load(p: number) { this.api.get('satisfaction', { ...this.f, page: p }).subscribe({ next: r => this.data.set(r), error: e => this.toast.error(e) }); }
}

// ---------------------------------------------------------------- payments
@Component({
  selector: 'app-payments', imports: [FormsModule, Badge, ExcelButton, Pager, JDateInput, FaPipe, MoneyPipe, Modal, FieldError],
  template: `
<div class="page-head"><div><h1>واریزی‌ها</h1><div class="sub">{{ auth.is('customer') ? 'ثبت و پیگیری واریزی‌های شما' : 'ثبت، تأیید و گزارش واریزی مشتریان' }}</div></div>
  <div class="d-flex gap-2"><app-excel path="payments" [params]="f" /><button class="btn btn-primary btn-sm" (click)="openForm()"><i class="bi bi-plus-lg ms-1"></i>ثبت واریزی</button></div></div>
@if (data(); as d) {<div class="row g-3 mb-3">
  <div class="col-md-4"><div class="card kpi"><div><div class="l">جمع تأییدشده</div><div class="v fs-5">{{ d.summary.confirmed | money }}</div></div><div class="i" style="background:#e4f6ec;color:#17723f"><i class="bi bi-cash-coin"></i></div></div></div>
  <div class="col-md-4"><div class="card kpi"><div><div class="l">در انتظار تأیید ({{ d.summary.pending_count | fa }})</div><div class="v fs-5">{{ d.summary.pending | money }}</div></div><div class="i" style="background:#fff4e0;color:#9a5b00"><i class="bi bi-hourglass"></i></div></div></div>
</div>}
<div class="filter-box row g-2 align-items-end">
  <div class="col-md-3"><label>جستجو</label><input class="form-control form-control-sm" [(ngModel)]="f.q" (ngModelChange)="load(1)" (keyup.enter)="load(1)" placeholder="شماره پیگیری، مشتری"></div>
  <div class="col-md-2"><label>وضعیت</label><select class="form-select form-select-sm" [(ngModel)]="f.status" (change)="load(1)"><option value="">همه</option>@for (s of meta.list('payment_statuses'); track s.value) {<option [value]="s.value">{{ s.label }}</option>}</select></div>
  <div class="col-md-2"><label>از تاریخ</label><app-jdate [small]="true" [(ngModel)]="f.from" /></div>
  <div class="col-md-2"><label>تا تاریخ</label><app-jdate [small]="true" [(ngModel)]="f.to" /></div>
  <div class="col-md-2"><button class="btn btn-sm btn-primary w-100" (click)="load(1)">اعمال</button></div>
</div>
<div class="card"><div class="table-responsive"><table class="table table-hover mb-0"><thead><tr><th>تاریخ واریز</th>@if (!auth.is('customer')) {<th>مشتری</th>}<th>پروژه</th><th>مبلغ</th><th>روش</th><th>شماره پیگیری</th><th>وضعیت</th><th></th></tr></thead><tbody>
  @for (p of data()?.results; track p.id) {<tr><td class="small">{{ p.paid_on | fa }}</td>@if (!auth.is('customer')) {<td class="small">{{ p.customer }}<br><span class="text-muted">{{ p.company }}</span></td>}
    <td class="small">{{ p.project || '—' }}</td><td class="fw-bold">{{ p.amount | money }}</td><td class="small">{{ p.method_label }}</td><td class="mono small">{{ p.ref_no }}</td>
    <td><app-badge [value]="'p-' + p.status" [label]="p.status_label" /></td>
    <td class="text-nowrap">@if (data()?.can_manage && p.status === 'pending') {<button class="btn btn-sm btn-success ms-1" (click)="decide(p.id, 'confirmed')">تأیید</button><button class="btn btn-sm btn-outline-danger" (click)="decide(p.id, 'rejected')">رد</button>}</td></tr>}
  @empty {<tr><td colspan="8" class="text-center text-muted py-4">واریزی ثبت نشده است.</td></tr>}
</tbody></table></div><app-pager [page]="data()?.page" [pages]="data()?.pages" [count]="data()?.count" (go)="load($event)" /></div>
@if (form) {<app-modal title="ثبت واریزی" (close)="form = null" width="600px">
  @if (err) {<div class="alert alert-danger py-2 small">{{ err }}</div>}
  <div class="row g-2">
    @if (!auth.is('customer')) {<div class="col-12"><label class="form-label">مشتری</label><select class="form-select" [(ngModel)]="form.customer_id"><option [ngValue]="0">انتخاب کنید</option>@for (c of customers; track c.id) {<option [ngValue]="c.id">{{ c.name }}</option>}</select><app-ferr [errors]="errors" name="customer_id" /></div>}
    <div class="col-md-6"><label class="form-label">مبلغ (ریال)</label><input type="number" class="form-control" [(ngModel)]="form.amount"><app-ferr [errors]="errors" name="amount" /></div>
    <div class="col-md-6"><label class="form-label">تاریخ واریز</label><app-jdate [(ngModel)]="form.paid_on" /><app-ferr [errors]="errors" name="paid_on" /></div>
    <div class="col-md-6"><label class="form-label">روش</label><select class="form-select" [(ngModel)]="form.method">@for (s of meta.list('payment_methods'); track s.value) {<option [value]="s.value">{{ s.label }}</option>}</select></div>
    <div class="col-md-6"><label class="form-label">شماره پیگیری</label><input class="form-control" dir="ltr" [(ngModel)]="form.ref_no"></div>
    <div class="col-12"><label class="form-label">پروژه</label><select class="form-select" [(ngModel)]="form.project_id"><option [ngValue]="0">—</option>@for (p of projects; track p.id) {<option [ngValue]="p.id">{{ p.name }}</option>}</select><app-ferr [errors]="errors" name="project_id" /></div>
    <div class="col-12"><label class="form-label">توضیح</label><input class="form-control" [(ngModel)]="form.note"></div>
  </div>
  <button class="btn btn-primary mt-3" (click)="create()">ثبت</button>
  @if (auth.is('customer')) {<span class="small text-muted me-2">پس از تأیید مدیر سازمان در حساب شما منظور می‌شود.</span>}
</app-modal>}`,
})
export class Payments implements OnInit {
  private api = inject(ApiService); private toast = inject(ToastService);
  auth = inject(AuthService); meta = inject(MetaService);
  data = signal<any>(null); f: any = { q: '', status: '', from: '', to: '' };
  form: any = null; errors: any = null; err = ''; customers: any[] = []; projects: any[] = [];
  private route = inject(ActivatedRoute);
  private autoSub = inject(AutoRefreshService).ticks$.pipe(takeUntilDestroyed()).subscribe(() => {
    if (this.form) return;
    this.api.get('payments', { ...this.f, page: this.data()?.page || 1 }).subscribe({ next: r => this.data.set(r), error: () => {} });
  });
  ngOnInit() { this.meta.load(); this.f.status = this.route.snapshot.queryParamMap.get('status') || ''; this.load(1); }
  load(p: number) { this.api.get('payments', { ...this.f, page: p }).subscribe({ next: r => this.data.set(r), error: e => this.toast.error(e) }); }
  openForm() {
    this.errors = null; this.err = '';
    this.api.get('projects').subscribe(p => this.projects = p);
    if (!this.auth.is('customer')) this.api.get('people', { role: 'customer' }).subscribe(c => this.customers = c);
    this.form = { amount: null, paid_on: '', method: 'transfer', ref_no: '', project_id: 0, customer_id: 0, note: '' };
  }
  create() { this.api.post('payments', this.form).subscribe({ next: () => { this.toast.ok('واریزی ثبت شد.'); this.form = null; this.load(1); }, error: e => { this.errors = e.error?.errors; this.err = e.error?.detail; } }); }
  decide(id: number, status: string) { this.api.post(`payments/${id}/decide`, { status }).subscribe({ next: () => { this.toast.ok('ثبت شد.'); this.load(1); }, error: e => this.toast.error(e) }); }
}

// ---------------------------------------------------------------- reports
@Component({
  selector: 'app-reports', imports: [FormsModule, ExcelButton, JDateInput, FaPipe, MoneyPipe, Loading],
  template: `
<div class="page-head"><div><h1>گزارش‌های مدیریتی</h1><div class="sub">پیش‌فرض: ۹۰ روز اخیر · همه گزارش‌ها خروجی اکسل رسمی دارند</div></div><app-excel path="reports" [params]="params()" /></div>
<ul class="nav nav-tabs mb-3">@for (r of data()?.reports; track r.value) {<li class="nav-item"><a class="nav-link" [class.active]="type === r.value" href="javascript:void(0)" (click)="type = r.value; load()">{{ r.label }}</a></li>}</ul>
<div class="filter-box row g-2 align-items-end">
  <div class="col-md-4"><label>جستجو</label><input class="form-control form-control-sm" [(ngModel)]="q" placeholder="نام، پروژه، دسته، ماه…"></div>
  <div class="col-md-3"><label>از تاریخ</label><app-jdate [small]="true" [(ngModel)]="from" /></div>
  <div class="col-md-3"><label>تا تاریخ</label><app-jdate [small]="true" [(ngModel)]="to" /></div>
  <div class="col-md-2"><button class="btn btn-sm btn-primary w-100" (click)="load()">اعمال</button></div>
</div>
@if (data(); as d) {
  @if (['trend','trend_year','finance','satisfaction'].includes(d.type) || d.type === 'staff') {<div class="card mb-3"><div class="card-body"><div class="chart-box"><canvas #chart></canvas></div></div></div>}
  <div class="card"><div class="table-responsive">
  @switch (d.type) {
    @case ('staff') {<table class="table table-hover mb-0"><thead><tr><th>نام</th><th>نقش</th><th>واحد</th><th>کل</th><th>انجام</th><th>باز</th><th>معوق</th><th>به‌موقع</th><th>ساعت</th><th>تیکت</th><th>رضایت</th><th>سورس تأییدشده</th></tr></thead><tbody>
      @for (r of filteredRows(d.rows); track r.id) {<tr><td>{{ r.name }}</td><td class="small">{{ r.role_label }}</td><td class="small">{{ r.unit || '—' }}</td><td>{{ r.total | fa }}</td><td>{{ r.done | fa }}</td><td>{{ r.open | fa }}</td>
        <td [class.due-over]="r.overdue">{{ r.overdue | fa }}</td><td>{{ r.on_time_pct === null ? '—' : (r.on_time_pct | fa) + '٪' }}</td><td>{{ r.hours | fa }}</td><td>{{ r.tickets | fa }}</td><td>{{ (r.satisfaction ?? '—') | fa }}</td><td>{{ r.approved_reviews | fa }}</td></tr>}</tbody></table>}
    @case ('projects') {<table class="table table-hover mb-0"><thead><tr><th>پروژه</th><th>مدیر پروژه</th><th>مشتری</th><th>وضعیت</th><th>پیشرفت</th><th>معوق</th><th>بودجه</th><th>دریافتی</th></tr></thead><tbody>
      @for (r of filteredRows(d.rows); track r.id) {<tr><td><span class="mono text-muted ms-1">{{ r.key }}</span>{{ r.name }}</td><td class="small">{{ r.manager || '—' }}</td><td class="small">{{ r.customer || '—' }}</td><td class="small">{{ r.status_label }}</td>
        <td style="width:18%"><div class="seat-bar"><div [style.width.%]="r.progress"></div></div><small>{{ r.done | fa }}/{{ r.total | fa }}</small></td><td [class.due-over]="r.overdue">{{ r.overdue | fa }}</td><td class="small">{{ r.budget | money }}</td><td class="small">{{ r.paid | money }}</td></tr>}</tbody></table>}
    @case ('tickets') {<table class="table mb-0"><thead><tr><th>دسته</th><th>کل</th><th>بسته</th><th>باز</th><th>میانگین اولین پاسخ (ساعت)</th><th>میانگین زمان حل (ساعت)</th><th>رضایت</th></tr></thead><tbody>
      @for (r of filteredRows(d.rows); track r.category) {<tr><td>{{ r.category }}</td><td>{{ r.total | fa }}</td><td>{{ r.closed | fa }}</td><td>{{ r.open | fa }}</td><td>{{ (r.first_response_h ?? '—') | fa }}</td><td>{{ (r.resolve_h ?? '—') | fa }}</td><td>{{ (r.satisfaction ?? '—') | fa }}</td></tr>}</tbody></table>}
    @case ('trend') {<table class="table mb-0"><thead><tr><th>ماه</th><th>تسک ایجادشده</th><th>تسک انجام‌شده</th><th>تیکت</th></tr></thead><tbody>
      @for (r of filteredRows(d.rows); track r.month) {<tr><td>{{ r.month | fa }}</td><td>{{ r.created | fa }}</td><td>{{ r.done | fa }}</td><td>{{ r.tickets | fa }}</td></tr>}</tbody></table>}
    @case ('trend_year') {<table class="table mb-0"><thead><tr><th>سال</th><th>تسک ایجادشده</th><th>تسک انجام‌شده</th><th>تیکت</th></tr></thead><tbody>
      @for (r of filteredRows(d.rows); track r.year) {<tr><td>{{ r.year | fa }}</td><td>{{ r.created | fa }}</td><td>{{ r.done | fa }}</td><td>{{ r.tickets | fa }}</td></tr>}</tbody></table>}
    @case ('finance') {<table class="table mb-0"><thead><tr><th>ماه</th><th>تأییدشده</th><th>در انتظار</th><th>رد شده</th><th>تعداد</th></tr></thead><tbody>
      @for (r of filteredRows(d.rows); track r.month) {<tr><td>{{ r.month | fa }}</td><td>{{ r.confirmed | money }}</td><td>{{ r.pending | money }}</td><td>{{ r.rejected | money }}</td><td>{{ r.count | fa }}</td></tr>}</tbody></table>
      @if (d.by_customer?.length) {<div class="p-3 border-top"><b class="small">به تفکیک مشتری</b><table class="table table-sm mt-2 mb-0"><tbody>@for (c of d.by_customer; track c.customer) {<tr><td>{{ c.customer }} <span class="text-muted small">{{ c.company }}</span></td><td>{{ c.confirmed | money }}</td><td class="text-muted">{{ c.pending | money }}</td></tr>}</tbody></table></div>}}
    @case ('satisfaction') {<table class="table mb-0"><thead><tr><th>ماه</th><th>میانگین</th><th>تعداد</th><th>راضی</th><th>ناراضی</th></tr></thead><tbody>
      @for (r of filteredRows(d.rows); track r.month) {<tr><td>{{ r.month | fa }}</td><td>{{ r.avg | fa }}</td><td>{{ r.count | fa }}</td><td>{{ r.happy | fa }}</td><td>{{ r.unhappy | fa }}</td></tr>}</tbody></table>
      @if (d.by_staff?.length) {<div class="p-3 border-top"><b class="small">به تفکیک کارمند</b><table class="table table-sm mt-2 mb-0"><tbody>@for (s of d.by_staff; track s.staff) {<tr><td>{{ s.staff }}</td><td>{{ s.avg | fa }} از ۵</td><td class="text-muted">{{ s.n | fa }} نظر</td></tr>}</tbody></table></div>}}
  }
  @if (!d.rows?.length) {<div class="p-4 text-center text-muted">داده‌ای برای این بازه نیست.</div>}
  </div></div>
} @else {<app-loading />}`,
})
export class Reports implements OnInit, OnDestroy {
  private api = inject(ApiService); private toast = inject(ToastService); private route = inject(ActivatedRoute);
  @ViewChild('chart') canvas?: ElementRef<HTMLCanvasElement>;
  data = signal<any>(null); type = 'staff'; q = ''; from = ''; to = ''; private chart?: Chart; private themeObs?: MutationObserver;
  params = signal<any>({ type: 'staff' });
  filteredRows(rows: any[]) {
    const list = rows || [];
    const query = this.q.trim().toLowerCase();
    if (!query) return list;
    return list.filter((r: any) => Object.values(r || {}).some(v => v !== null && v !== undefined && String(v).toLowerCase().includes(query)));
  }
  ngOnInit() {
    this.type = this.route.snapshot.queryParamMap.get('type') || 'staff';
    this.load();
    // Redraw the chart with palette-matched text when the shell switches theme.
    this.themeObs = new MutationObserver(() => { if (this.data()) this.draw(); });
    this.themeObs.observe(document.documentElement, { attributes: true, attributeFilter: ['data-theme'] });
  }
  ngOnDestroy() { this.chart?.destroy(); this.themeObs?.disconnect(); }
  load() {
    const p = { type: this.type, from: this.from, to: this.to };
    this.params.set(p);
    this.api.get('reports', p).subscribe({ next: r => { this.data.set(r); setTimeout(() => this.draw(), 0); }, error: e => this.toast.error(e) });
  }
  draw() {
    this.chart?.destroy();
    const d = this.data(); const el = this.canvas?.nativeElement; if (!el || !d?.rows?.length) return;
    const fa = (s: any) => String(s).replace(/\d/g, x => '۰۱۲۳۴۵۶۷۸۹'[+x]);
    let cfg: any;
    switch (d.type) {
      case 'staff': cfg = { type: 'bar', data: { labels: d.rows.map((r: any) => r.name), datasets: [
        { label: 'انجام‌شده', data: d.rows.map((r: any) => r.done), backgroundColor: '#2f6fb8' }, { label: 'باز', data: d.rows.map((r: any) => r.open), backgroundColor: '#f0b429' },
        { label: 'معوق', data: d.rows.map((r: any) => r.overdue), backgroundColor: '#d64545' }] } }; break;
      case 'trend': cfg = { type: 'line', data: { labels: d.rows.map((r: any) => fa(r.month)), datasets: [
        { label: 'ایجادشده', data: d.rows.map((r: any) => r.created), borderColor: '#2f6fb8', tension: .3 }, { label: 'انجام‌شده', data: d.rows.map((r: any) => r.done), borderColor: '#17723f', tension: .3 },
        { label: 'تیکت', data: d.rows.map((r: any) => r.tickets), borderColor: '#9a5b00', tension: .3 }] } }; break;
      case 'finance': cfg = { type: 'bar', data: { labels: d.rows.map((r: any) => fa(r.month)), datasets: [
        { label: 'تأییدشده', data: d.rows.map((r: any) => r.confirmed), backgroundColor: '#17723f' }, { label: 'در انتظار', data: d.rows.map((r: any) => r.pending), backgroundColor: '#f0b429' }] } }; break;
      case 'satisfaction': cfg = { type: 'line', data: { labels: d.rows.map((r: any) => fa(r.month)), datasets: [{ label: 'میانگین رضایت', data: d.rows.map((r: any) => r.avg), borderColor: '#6b3fb5', tension: .3 }] },
        options: { scales: { y: { min: 0, max: 5 } } } }; break;
      default: return;
    }
    cfg.options = { ...(cfg.options || {}), maintainAspectRatio: false, plugins: { legend: { position: 'bottom', rtl: true } } };
    const dark = document.documentElement.getAttribute('data-theme') === 'dark';
    Chart.defaults.color = dark ? '#cbd5e1' : '#64748b';
    Chart.defaults.borderColor = dark ? '#334155' : '#e3e8ef';
    cfg.options.scales = { ...(cfg.options.scales || {}), x: { ...(cfg.options.scales?.x || {}), ticks: { color: Chart.defaults.color }, grid: { color: Chart.defaults.borderColor } }, y: { ...(cfg.options.scales?.y || {}), ticks: { color: Chart.defaults.color }, grid: { color: Chart.defaults.borderColor } } };
    cfg.options.plugins = { ...(cfg.options.plugins || {}), legend: { position: 'bottom', rtl: true, labels: { color: Chart.defaults.color } } };
    this.chart = new Chart(el, cfg);
  }
}
