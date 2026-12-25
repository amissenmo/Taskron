import { DecimalPipe } from '@angular/common';
import { HttpClient, HttpHeaders } from '@angular/common/http';
import { Component, OnInit, computed, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { FormsModule } from '@angular/forms';
import { Router, RouterLink } from '@angular/router';
import { forkJoin } from 'rxjs';
import { ApiService } from '../core/api.service';
import { AuthService } from '../core/auth.service';
import { AutoRefreshService } from '../core/auto-refresh.service';
import { MetaService } from '../core/meta.service';
import { DialogService } from '../core/dialog.service';
import { ToastService } from '../core/toast.service';
import { AgentPanel } from '../shared/agent-panel';
import { JDateInput } from '../shared/jdate-input';
import { FaPipe } from '../shared/pipes';
import { ExcelButton, FieldError, Loading, Modal, Pager } from '../shared/ui';

// ---------------------------------------------------------------- organizations (super admin)
@Component({
  selector: 'app-orgs', imports: [FormsModule, ExcelButton, Modal, FaPipe],
  template: `
<div class="page-head"><div><h1>سازمان‌ها</h1><div class="sub">سقف کاربران هر سازمان را مدیر ارشد تعیین می‌کند و می‌تواند کم یا زیاد کند.</div></div>
  <div class="d-flex gap-2"><app-excel path="orgs" /><button class="btn btn-primary btn-sm" (click)="form = {name:'', seat_limit: 20, active: true}; err = ''"><i class="bi bi-plus-lg ms-1"></i>سازمان جدید</button></div></div>
<div class="filter-box row g-2 align-items-end">
  <div class="col-md-5"><label>جستجو</label><input class="form-control form-control-sm" [(ngModel)]="q" placeholder="نام سازمان…"></div>
</div>
<div class="card"><table class="table table-hover mb-0"><thead><tr><th>سازمان</th><th>کارکنان / سقف</th><th style="width:25%">ظرفیت</th><th>مشتریان</th><th>پروژه</th><th>تسک باز</th><th>فعال</th><th></th></tr></thead><tbody>
  @for (o of filteredItems(); track o.id) {<tr><td>{{ o.name }}</td><td>{{ o.staff | fa }} / {{ o.seat_limit | fa }}</td><td><div class="seat-bar" [class.full]="o.staff >= o.seat_limit"><div [style.width.%]="o.seat_limit > 0 ? (100 * o.staff / o.seat_limit) : 0"></div></div></td>
    <td>{{ o.customers | fa }}</td><td>{{ o.projects | fa }}</td><td>{{ o.open_tasks | fa }}</td><td>@if (o.active) {<i class="bi bi-check-circle text-success"></i>} @else {<i class="bi bi-x-circle text-danger"></i>}</td>
    <td><div class="d-flex gap-1">
      <button class="btn btn-sm btn-light" title="ویرایش سازمان" (click)="form = {...o}; err = ''"><i class="bi bi-pencil"></i></button>
      <button class="btn btn-sm btn-light text-danger" title="حذف سازمان" (click)="remove(o)"><i class="bi bi-trash"></i></button>
    </div></td></tr>}
  @empty {<tr><td colspan="8" class="text-center text-muted py-4">سازمانی یافت نشد.</td></tr>}
</tbody></table></div>
@if (form) {<app-modal [title]="form.id ? 'ویرایش سازمان' : 'سازمان جدید'" (close)="form = null" width="520px">
  @if (err) {<div class="alert alert-danger py-2 small">{{ err }}</div>}
  <label class="form-label">نام سازمان</label><input class="form-control mb-2" [(ngModel)]="form.name">
  <label class="form-label">سقف کاربران (ظرفیت)</label>
  <input type="text" inputmode="numeric" class="form-control mb-1" list="org-seat-options" [(ngModel)]="form.seat_limit" placeholder="مثلاً ۲۰">
  <datalist id="org-seat-options"><option value="10"></option><option value="20"></option><option value="30"></option><option value="50"></option><option value="100"></option><option value="200"></option></datalist>
  <div class="small text-muted mb-2">عدد ظرفیت را بنویسید یا از گزینه‌های آماده انتخاب کنید.</div>
  <div class="form-check mb-3"><input class="form-check-input" type="checkbox" id="oact" [(ngModel)]="form.active"><label class="form-check-label" for="oact">سازمان فعال است</label></div>
  <button class="btn btn-primary" (click)="save()">ذخیره</button>
</app-modal>}`,
})
export class Orgs implements OnInit {
  private api = inject(ApiService); private dialog = inject(DialogService); private toast = inject(ToastService);
  items = signal<any[]>([]); q = ''; form: any = null; err = '';
  filteredItems() {
    const query = this.q.trim().toLowerCase();
    if (!query) return this.items();
    return this.items().filter((o: any) => `${o.name || ''}`.toLowerCase().includes(query));
  }
  private autoSub = inject(AutoRefreshService).ticks$.pipe(takeUntilDestroyed()).subscribe(() => this.load());
  ngOnInit() { this.load(); }
  load() { this.api.get('orgs').subscribe(r => this.items.set(r)); }
  save() {
    this.err = '';
    const payload = {
      name: (this.form.name || '').trim(),
      seat_limit: Number(this.form.seat_limit) || 0,
      active: !!this.form.active,
    };
    const req = this.form.id ? this.api.patch(`orgs/${this.form.id}`, payload) : this.api.post('orgs', payload);
    req.subscribe({
      next: () => { this.toast.ok('ذخیره شد.'); this.form = null; this.load(); },
      error: e => this.err = e.error?.errors?.seat_limit?.[0] || e.error?.errors?.name?.[0] || e.error?.detail || 'خطا در ذخیره سازمان.',
    });
  }
  async remove(o: any) {
    const typed = await this.dialog.prompt(`این حذف برگشت‌پذیر نیست. برای تأیید حذف سازمان، نام «${o.name}» را دقیقاً وارد کنید:`, {
      title: 'تأیید حذف سازمان',
      expected: String(o.name),
      placeholder: o.name,
    });
    if (typed === null || typed.trim() !== String(o.name).trim()) {
      return;
    }
    this.api.delete(`orgs/${o.id}`).subscribe({
      next: (r: any) => { this.toast.ok(r?.detail || 'سازمان حذف شد.'); this.load(); },
      error: e => this.toast.error(e.error?.errors?.id?.[0] || e.error?.detail || 'حذف سازمان انجام نشد.'),
    });
  }
}

// ---------------------------------------------------------------- units
@Component({
  selector: 'app-units', imports: [FormsModule, ExcelButton, Modal, FaPipe, FieldError],
  template: `
<div class="page-head"><div><h1>واحدها و ظرفیت</h1><div class="sub">هر واحد سقف کاربر جداگانه دارد.</div></div>
  <div class="d-flex gap-2"><app-excel path="units" /><button class="btn btn-primary btn-sm" (click)="open()"><i class="bi bi-plus-lg ms-1"></i>واحد جدید</button></div></div>
<div class="card"><table class="table table-hover mb-0"><thead><tr>@if (auth.is('super_admin')) {<th>سازمان</th>}<th>واحد</th><th>نوع</th><th>ناظر</th><th>کاربران</th><th style="width:22%">ظرفیت</th><th></th></tr></thead><tbody>
  @for (u of items(); track u.id) {<tr>@if (auth.is('super_admin')) {<td class="small">{{ u.org }}</td>}<td>{{ u.name }}</td><td class="small">{{ u.kind_label }}</td><td class="small">{{ u.supervisors || '—' }}</td>
    <td>{{ u.active | fa }} / {{ u.seat_limit | fa }}</td><td><div class="seat-bar" [class.full]="u.active >= u.seat_limit"><div [style.width.%]="u.seat_limit > 0 ? (100 * u.active / u.seat_limit) : 0"></div></div></td>
    <td><div class="d-flex gap-1">
      <button class="btn btn-sm btn-light" title="ویرایش واحد" (click)="open(u)"><i class="bi bi-pencil"></i></button>
      <button class="btn btn-sm btn-light text-danger" title="حذف واحد" [disabled]="deletingId === u.id" (click)="remove(u)"><i class="bi bi-trash"></i></button>
    </div></td></tr>}
</tbody></table></div>
@if (form) {<app-modal [title]="form.id ? 'ویرایش واحد' : 'واحد جدید'" (close)="form = null" width="520px">
  @if (err) {<div class="alert alert-danger py-2 small">{{ err }}</div>}
  @if (auth.is('super_admin') && !form.id) {<label class="form-label">سازمان</label><select class="form-select mb-2" [(ngModel)]="form.org_id">@for (o of orgs; track o.id) {<option [ngValue]="o.id">{{ o.name }}</option>}</select>}
  <label class="form-label">نام واحد</label><input class="form-control mb-2" [(ngModel)]="form.name"><app-ferr [errors]="errors" name="name" />
  <label class="form-label">نوع واحد</label>
  <input class="form-control mb-1" list="unit-kind-options" [(ngModel)]="form.kind" placeholder="مثلاً: تضمین کیفیت یا نوع دلخواه">
  <datalist id="unit-kind-options">@for (k of meta.list('unit_kinds'); track k.value) {<option [value]="k.value">{{ k.label }}</option>}</datalist>
  <div class="small text-muted mb-2">نوع دلخواه بنویسید یا از گزینههای آماده انتخاب کنید.</div>
  <label class="form-label">سقف کاربران</label>
  <input type="number" min="1" class="form-control mb-1" list="unit-seat-options" [(ngModel)]="form.seat_limit" placeholder="مثلاً ۲۰">
  <datalist id="unit-seat-options"><option value="5"></option><option value="10"></option><option value="20"></option><option value="50"></option><option value="100"></option></datalist>
  <app-ferr [errors]="errors" name="seat_limit" />
  <button class="btn btn-primary" (click)="save()">ذخیره</button></app-modal>}`,
})
export class Units implements OnInit {
  private api = inject(ApiService); private dialog = inject(DialogService); private toast = inject(ToastService);
  auth = inject(AuthService); meta = inject(MetaService);
  items = signal<any[]>([]); form: any = null; errors: any = null; err = ''; orgs: any[] = []; deletingId: number | null = null;
  private autoSub = inject(AutoRefreshService).ticks$.pipe(takeUntilDestroyed()).subscribe(() => this.load());
  ngOnInit() { this.meta.load(); this.load(); if (this.auth.is('super_admin')) this.api.get('orgs').subscribe(o => this.orgs = o); }
  load() { this.api.get('units').subscribe(r => this.items.set(r)); }
  open(u?: any) {
    this.errors = null; this.err = '';
    this.form = u
      ? { id: u.id, name: u.name || '', kind: u.kind || 'dev', seat_limit: Number(u.seat_limit) || 10, org_id: Number(u.org_id) || 0 }
      : { name: '', kind: 'dev', seat_limit: 10, org_id: Number(this.auth.user()?.org_id || this.orgs[0]?.id || 0) };
  }
  save() {
    this.errors = null; this.err = '';
    const payload = {
      name: (this.form.name || '').trim(),
      kind: (this.form.kind || 'dev').trim(),
      seat_limit: Number(this.form.seat_limit) || 0,
      org_id: Number(this.form.org_id) || 0,
    };
    const req = this.form.id ? this.api.patch(`units/${this.form.id}`, payload) : this.api.post('units', payload);
    req.subscribe({
      next: () => { this.toast.ok('ذخیره شد.'); this.form = null; this.load(); },
      error: e => { this.errors = e.error?.errors; this.err = e.error?.detail || 'خطا در ذخیره واحد.'; },
    });
  }
  async remove(u: any) {
    if (!u?.id || this.deletingId === u.id) return;
    if (!await this.dialog.confirm(`واحد «${u.name}» حذف شود؟ این کار برگشت‌پذیر نیست.`, { title: 'حذف واحد', okText: 'حذف' })) return;
    this.deletingId = u.id;
    this.api.delete(`units/${u.id}`).subscribe({
      next: (r: any) => { this.deletingId = null; this.toast.ok(r?.detail || 'واحد حذف شد.'); this.load(); },
      error: e => { this.deletingId = null; this.toast.error(e.error?.errors?.id?.[0] || e.error?.detail || 'حذف واحد انجام نشد.'); },
    });
  }
}

// ---------------------------------------------------------------- users
@Component({
  selector: 'app-users', imports: [FormsModule, ExcelButton, Modal, Pager, FaPipe, FieldError],
  template: `
<div class="page-head"><div><h1>کاربران و نقش‌ها</h1><div class="sub">{{ (data()?.count ?? 0) | fa }} کاربر</div></div>
  <div class="d-flex gap-2"><app-excel path="users" [params]="f" /><button class="btn btn-light btn-sm" (click)="load(data()?.page || 1)" title="به‌روزرسانی فهرست کاربران"><i class="bi bi-arrow-clockwise ms-1"></i>به‌روزرسانی</button><button class="btn btn-primary btn-sm" (click)="open()"><i class="bi bi-person-plus ms-1"></i>کاربر جدید</button></div></div>
<div class="filter-box row g-2 align-items-end">
  <div class="col-md-4"><label>جستجو</label><input class="form-control form-control-sm" [(ngModel)]="f.q" (ngModelChange)="load(1)" (keyup.enter)="load(1)" placeholder="نام، نام کاربری، ایمیل، شرکت"></div>
  <div class="col-md-3"><label>نقش</label><select class="form-select form-select-sm" [(ngModel)]="f.role" (change)="load(1)"><option value="">همه</option>@for (r of roles(); track r.value) {<option [value]="r.value">{{ r.label }}</option>}</select></div>
  <div class="col-md-2"><label>وضعیت</label><select class="form-select form-select-sm" [(ngModel)]="f.active" (change)="load(1)"><option value="">همه</option><option value="1">فعال</option><option value="0">غیرفعال</option></select></div>
</div>
<div class="card"><div class="table-responsive"><table class="table table-hover mb-0"><thead><tr><th>نام</th><th>نام کاربری</th><th>نقش</th>@if (auth.is('super_admin')) {<th>سازمان</th>}<th>واحد</th><th>سمت / شرکت</th><th>تسک باز</th>@if (auth.can('points_report')) {<th>امتیاز عملکرد</th>}<th>آخرین ورود</th><th>وضعیت</th><th></th></tr></thead><tbody>
  @for (u of data()?.results; track u.id) {<tr [class.text-muted]="!u.active"><td>{{ u.name }}</td><td class="mono small">{{ u.username }}</td><td class="small">{{ u.role_label }}</td>@if (auth.is('super_admin')) {<td class="small">{{ u.org || '—' }}</td>}
    <td class="small">{{ u.unit || '—' }}</td><td class="small">{{ u.job_title }}@if (u.company) {<br>{{ u.company }}}</td><td>{{ u.open_tasks | fa }}</td>@if (auth.can('points_report')) {<td><span class="badge bg-primary-subtle text-primary"><i class="bi bi-star ms-1"></i>{{ u.points | fa }}</span></td>}<td class="small">{{ (u.last_login || '—') | fa }}</td>
    <td>@if (u.active) {<span class="badge bg-success-subtle text-success">فعال</span>} @else {<span class="badge bg-secondary-subtle text-secondary">غیرفعال</span>}</td>
    <td class="text-nowrap">
      @if (auth.is('super_admin')) {
        @if (u.id !== auth.user()?.id) {<button class="btn btn-sm btn-outline-primary ms-1" (click)="openInbox(u)" title="کارتابل: ورود به کارتابل این کارمند"><i class="bi bi-inbox"></i><span class="d-none d-xl-inline ms-1">کارتابل</span></button>}
        @else {<button class="btn btn-sm invisible ms-1" tabindex="-1" aria-hidden="true"><i class="bi bi-inbox"></i><span class="d-none d-xl-inline ms-1">کارتابل</span></button>}
      }
      <button class="btn btn-sm btn-light ms-1" (click)="open(u)" title="ویرایش"><i class="bi bi-pencil"></i></button>
      @if (auth.can('users')) {<button class="btn btn-sm btn-outline-danger ms-1" (click)="removeUser(u)" title="حذف کاربر"><i class="bi bi-trash"></i></button>}</td></tr>}
</tbody></table></div><app-pager [page]="data()?.page" [pages]="data()?.pages" [count]="data()?.count" (go)="load($event)" /></div>
@if (form) {<app-modal [title]="form.id ? 'ویرایش کاربر' : 'کاربر جدید'" (close)="form = null">
  @if (err) {<div class="alert alert-danger py-2 small">{{ err }}</div>}
  <div class="row g-2">
    <div class="col-md-6"><label class="form-label">نام و نام خانوادگی</label><input class="form-control" [(ngModel)]="form.name"><app-ferr [errors]="errors" name="name" /></div>
    <div class="col-md-6"><label class="form-label">نام کاربری</label><input class="form-control" dir="ltr" [(ngModel)]="form.username" [disabled]="!!form.id"><app-ferr [errors]="errors" name="username" /></div>
    <div class="col-md-6"><label class="form-label">نقش</label><select class="form-select" [(ngModel)]="form.role" (change)="onRoleChange()">@for (r of roles(); track r.value) {<option [value]="r.value">{{ r.label }}</option>}</select><app-ferr [errors]="errors" name="role" /></div>
    @if (auth.is('super_admin')) {<div class="col-md-6"><label class="form-label">سازمان</label><select class="form-select" [(ngModel)]="form.org_id" (change)="onOrgChange()"><option [ngValue]="0">—</option>@for (o of orgs; track o.id) {<option [ngValue]="o.id">{{ o.name }}</option>}</select><app-ferr [errors]="errors" name="org_id" /></div>}
    <div class="col-md-6"><label class="form-label">واحد</label><select class="form-select" [(ngModel)]="form.unit_id"><option [ngValue]="0">—</option>@for (u of units; track u.id) {<option [ngValue]="u.id">{{ u.name }} ({{ u.active | fa }}/{{ u.seat_limit | fa }})</option>}</select><app-ferr [errors]="errors" name="unit_id" /></div>
    <div class="col-md-6"><label class="form-label">{{ form.role === 'customer' ? 'شرکت مشتری' : 'سمت' }}</label>
      @if (form.role === 'customer') {<input class="form-control" [(ngModel)]="form.company">} @else {
        <div class="input-group"><select class="form-select" [(ngModel)]="form.job_title">
          <option value="">— انتخاب سمت —</option>
          @for (j of jobTitles(); track j.id) {<option [value]="j.name">{{ j.name }}</option>}
        </select>
        @if (selectedTitle(); as st) {
          <button class="btn btn-outline-secondary" type="button" (click)="startTitleEdit(st)" title="ویرایش سمت انتخاب‌شده"><i class="bi bi-pencil"></i></button>
          <button class="btn btn-outline-danger" type="button" (click)="deleteTitle(st)" title="حذف سمت انتخاب‌شده"><i class="bi bi-trash"></i></button>
        }
        <button class="btn btn-outline-primary" type="button" (click)="startTitleAdd()" title="تعریف سمت جدید"><i class="bi bi-plus-lg"></i></button></div>
        @if (titleMode) {<div class="input-group input-group-sm mt-1">
          <input class="form-control" [(ngModel)]="newTitle" (keyup.enter)="saveTitle()" [placeholder]="titleMode === 'edit' ? 'نام اصلاح‌شده سمت' : 'نام سمت جدید، مثلاً: مدیر محصول'">
          <button class="btn btn-outline-primary" type="button" (click)="saveTitle()" [disabled]="titleBusy">{{ titleMode === 'edit' ? 'ذخیره' : 'افزودن' }}</button>
          <button class="btn btn-outline-secondary" type="button" (click)="titleMode = ''">انصراف</button></div>}
      }</div>
    <div class="col-md-6"><label class="form-label">ایمیل</label><input class="form-control" dir="ltr" [(ngModel)]="form.email"></div>
    <div class="col-md-6"><label class="form-label">تلفن</label><input class="form-control" dir="ltr" [(ngModel)]="form.phone"></div>
    <div class="col-md-6"><label class="form-label">{{ form.id ? 'رمز جدید (اختیاری)' : 'رمز عبور' }}</label><input class="form-control" dir="ltr" type="password" [(ngModel)]="form.password" autocomplete="new-password"><app-ferr [errors]="errors" name="password" /></div>
    <div class="col-md-6 d-flex align-items-end"><div class="form-check"><input class="form-check-input" type="checkbox" id="ua" [(ngModel)]="form.active"><label class="form-check-label" for="ua">حساب فعال</label></div></div>
  </div>
  <button class="btn btn-primary mt-3" (click)="save()">ذخیره</button></app-modal>}`,
})
export class Users implements OnInit {
  private api = inject(ApiService); private dialog = inject(DialogService); private toast = inject(ToastService); private router = inject(Router);
  auth = inject(AuthService); meta = inject(MetaService);
  data = signal<any>(null); f: any = { q: '', role: '', active: '' }; form: any = null; errors: any = null; err = ''; orgs: any[] = []; units: any[] = [];
  jobTitles = signal<any[]>([]); titleMode = ''; editingTitle: any = null; newTitle = ''; titleBusy = false;
  roles = computed(() => this.meta.list('roles').filter(r => this.auth.is('super_admin') || !['super_admin', 'org_manager'].includes(r.value)));
  private autoSub = inject(AutoRefreshService).ticks$.pipe(takeUntilDestroyed()).subscribe(() => this.load(this.data()?.page || 1));
  ngOnInit() { this.auth.clearInbox(); this.meta.load(); this.load(1); this.loadTitles(); if (this.auth.is('super_admin')) this.api.get('orgs').subscribe(o => this.orgs = o); }
  load(p: number) { this.api.get('users', { ...this.f, page: p }).subscribe({ next: r => this.data.set(r), error: e => this.toast.error(e) }); }
  openInbox(u: any) {
    this.api.post(`users/${u.id}/inbox-access`, {}).subscribe({
      next: () => { this.auth.setInbox(u.id, u.name); this.router.navigate(['/tasks'], { queryParams: { mine: 'inbox', inbox_for: u.id } }); },
      error: e => this.toast.error(e, 'ثبت ورود به کارتابل انجام نشد.'),
    });
  }
  loadTitles() { this.api.get('job-titles').subscribe({ next: r => this.jobTitles.set(r || []), error: () => {} }); }
  selectedTitle() { return this.jobTitles().find(j => j.name === this.form?.job_title) || null; }
  startTitleAdd() { this.titleMode = 'new'; this.editingTitle = null; this.newTitle = ''; }
  startTitleEdit(t: any) { this.titleMode = 'edit'; this.editingTitle = t; this.newTitle = t.name; }
  saveTitle() {
    const name = (this.newTitle || '').trim();
    if (!name || this.titleBusy) return;
    this.titleBusy = true;
    const editing = this.titleMode === 'edit' && this.editingTitle?.id;
    const req = editing ? this.api.patch(`job-titles/${this.editingTitle.id}`, { name }) : this.api.post('job-titles', { name });
    req.subscribe({
      next: (r: any) => {
        this.titleBusy = false;
        const finalName = r.name || name;
        if (editing) {
          this.jobTitles.update(list => list.map(j => j.id === this.editingTitle.id ? { ...j, name: finalName } : j).sort((a, b) => a.name.localeCompare(b.name)));
        } else {
          this.jobTitles.update(list => [...list.filter(j => j.name !== finalName), { id: r.id, name: finalName }].sort((a, b) => a.name.localeCompare(b.name)));
        }
        this.form.job_title = finalName; this.newTitle = ''; this.titleMode = ''; this.editingTitle = null;
        this.toast.ok(editing ? 'سمت اصلاح و روی کاربران مربوط اعمال شد.' : 'سمت جدید اضافه شد و انتخاب شد.');
      },
      error: e => { this.titleBusy = false; this.toast.error(e); },
    });
  }
  async deleteTitle(t: any) {
    if (!await this.dialog.confirm(`سمت «${t.name}» حذف شود؟ از کاربرانی که این سمت را دارند پاک می‌شود.`, { title: 'حذف سمت', okText: 'حذف' })) return;
    this.api.delete(`job-titles/${t.id}`).subscribe({
      next: () => {
        this.jobTitles.update(list => list.filter(j => j.id !== t.id));
        if (this.form?.job_title === t.name) this.form.job_title = '';
        this.toast.ok('سمت حذف شد.');
      },
      error: e => this.toast.error(e),
    });
  }
  async removeUser(u: any) {
    const typed = await this.dialog.prompt(`این عمل قابل بازگشت نیست. برای تأیید حذف کاربر، نام «${u.name}» را دقیقاً وارد کنید:`, {
      title: 'تأیید حذف کاربر',
      expected: String(u.name),
      placeholder: u.name,
    });
    if (typed === null || typed.trim() !== String(u.name).trim()) {
      return;
    }
    this.api.delete(`users/${u.id}`).subscribe({
      next: (r: any) => { this.toast.ok(r.detail || 'کاربر حذف شد.'); this.load(this.data()?.page || 1); },
      error: e => this.toast.error(e),
    });
  }
  loadUnits(resetUnit = false) {
    if (!this.form) { this.units = []; return; }
    if (resetUnit) this.form.unit_id = 0;
    const targetOrg = Number(this.form.org_id) || (this.auth.is('super_admin') ? 0 : Number(this.auth.user()?.org_id || 0));
    this.api.get('units', targetOrg ? { org: targetOrg } : {}).subscribe(u => {
      this.units = u || [];
      if (this.form?.unit_id && !this.units.some((item: any) => Number(item.id) === Number(this.form.unit_id))) {
        this.form.unit_id = 0;
      }
    });
  }
  onOrgChange() {
    this.loadUnits(true);
  }
  onRoleChange() {
    if (!this.form) return;
    this.loadUnits(false);
  }
  open(u?: any) {
    this.errors = null; this.err = ''; this.titleMode = ''; this.editingTitle = null; this.newTitle = '';
    const defaultOrgId = Number(u?.org_id) || (u ? 0 : Number(this.auth.user()?.org_id || 0));
    this.form = u
      ? {
          id: u.id,
          name: u.name || '',
          username: u.username || '',
          role: u.role || 'developer',
          org_id: defaultOrgId,
          unit_id: Number(u.unit_id) || 0,
          job_title: u.job_title || '',
          company: u.company || '',
          email: u.email || '',
          phone: u.phone || '',
          password: '',
          active: u.active !== false,
        }
      : { name: '', username: '', role: 'developer', org_id: Number(this.auth.user()?.org_id || 0), unit_id: 0, job_title: '', company: '', email: '', phone: '', password: '', active: true };
    this.loadUnits(false);
  }
  save() {
    this.errors = null; this.err = '';
    const payload: any = {
      name: (this.form.name || '').trim(),
      username: (this.form.username || '').trim(),
      role: this.form.role,
      org_id: Number(this.form.org_id) || 0,
      unit_id: Number(this.form.unit_id) || 0,
      job_title: (this.form.job_title || '').trim(),
      company: (this.form.company || '').trim(),
      email: (this.form.email || '').trim(),
      phone: (this.form.phone || '').trim(),
      active: !!this.form.active,
    };
    if (this.form.password) {
      payload.password = this.form.password;
    }
    const req = this.form.id ? this.api.patch(`users/${this.form.id}`, payload) : this.api.post('users', payload);
    req.subscribe({
      next: () => { this.toast.ok('ذخیره شد.'); this.form = null; this.load(this.data()?.page || 1); },
      error: e => { this.errors = e.error?.errors; this.err = e.error?.detail || 'خطا در ذخیره اطلاعات کاربر.'; },
    });
  }
}

// ---------------------------------------------------------------- audit log (grouped by period + search)
@Component({
  selector: 'app-audit', imports: [FormsModule, ExcelButton, Pager, JDateInput, FaPipe],
  template: `
<div class="page-head"><div><h1>لاگ ممیزی</h1><div class="sub">همه رویدادهای امنیتی و عملیاتی، دسته‌بندی‌شده بر اساس زمان و نوع</div></div><app-excel path="audit" [params]="params()" /></div>
<div class="period-tabs mb-3">
  <button class="ptab" [class.active]="live()" (click)="setLive(!live())"><b>لایو</b><small>۱۰ رویداد آخر، به‌روزرسانی خودکار</small><span class="cnt">زنده</span></button>
  @for (p of data()?.periods; track p.key) {<button class="ptab" [class.active]="f.period === p.key && !f.day && !live()" (click)="setPeriod(p.key)"><b>{{ p.label }}</b><small>{{ p.from | fa }}@if (p.from !== p.to) { تا {{ p.to | fa }}}</small><span class="cnt">{{ p.count | fa }}</span></button>}
  <button class="ptab" [class.active]="f.period === 'custom' && !live()" (click)="setPeriod('custom')"><b>بازه دلخواه</b><small>از … تا …</small></button>
</div>
<div class="filter-box row g-2 align-items-end">
  <div class="col-lg-3"><label>جستجو (کاربر، عملیات، جزئیات)</label><input class="form-control form-control-sm" [(ngModel)]="f.q" (ngModelChange)="load(1)" (keyup.enter)="load(1)"></div>
  <div class="col-lg-2 col-6"><label>دسته</label><select class="form-select form-select-sm" [(ngModel)]="f.category" (change)="load(1)"><option value="">همه</option>@for (c of meta.list('audit_categories'); track c.value) {<option [value]="c.value">{{ c.label }}</option>}</select></div>
  <div class="col-lg-2 col-6"><label>نقش</label><select class="form-select form-select-sm" [(ngModel)]="f.role" (change)="load(1)"><option value="">همه</option>@for (r of meta.list('roles'); track r.value) {<option [value]="r.value">{{ r.label }}</option>}</select></div>
  @if (!live() && f.period === 'custom') {
    <div class="col-lg-2 col-6"><label>از تاریخ</label><app-jdate [small]="true" [(ngModel)]="f.from" /></div>
    <div class="col-lg-1 col-6"><label>از ساعت</label><input type="time" class="form-control form-control-sm" [(ngModel)]="f.from_time"></div>
    <div class="col-lg-2 col-6"><label>تا تاریخ</label><app-jdate [small]="true" [(ngModel)]="f.to" /></div>
    <div class="col-lg-1 col-6"><label>تا ساعت</label><input type="time" class="form-control form-control-sm" [(ngModel)]="f.to_time"></div>
  }
  <div class="col-lg-2 col-6"><div class="form-check"><input class="form-check-input" type="checkbox" id="ff" [(ngModel)]="failed" (change)="load(1)"><label class="form-check-label small" for="ff">فقط ورودهای ناموفق</label></div></div>
  <div class="col-lg-2 col-6"><button class="btn btn-sm btn-primary w-100" (click)="load(1)">جستجو</button></div>
</div>
@if (data()?.categories?.length) {<div class="mb-3">@for (c of data()!.categories; track c.category) {<button class="chip border-0 ms-1" [class.chip-on]="f.category === c.category" (click)="f.category = f.category === c.category ? '' : c.category; load(1)">{{ c.label }} · {{ c.n | fa }}</button>}</div>}
@if (live()) {<div class="alert alert-success py-2 small mb-2"><i class="bi bi-broadcast ms-1"></i>حالت لایو: فقط ۱۰ رویداد آخر نمایش داده می‌شود و هر چند ثانیه بروز می‌شود.</div>}
<div class="card"><div class="table-responsive"><table class="table table-hover table-sm mb-0"><thead><tr><th>زمان</th><th>کاربر</th><th>نقش</th><th>دسته</th><th>عملیات</th><th>جزئیات</th><th>IP</th><th>مسیر</th></tr></thead><tbody>
  @for (l of data()?.results; track l.id) {<tr [class.table-danger]="l.action === 'ورود ناموفق'"><td class="small text-nowrap">{{ l.created_at | fa }}</td><td class="mono small">{{ l.username || '—' }}</td><td class="small">{{ l.role_label }}</td>
    <td class="small">{{ l.category_label }}</td><td class="small">{{ l.action }}</td><td class="small">{{ l.entity_id }} {{ l.detail }}</td><td class="mono small">{{ l.ip }}</td><td class="mono small" dir="ltr">{{ l.method }} {{ l.path }}</td></tr>}
  @empty {<tr><td colspan="8" class="text-center text-muted py-4">رویدادی یافت نشد.</td></tr>}
</tbody></table></div>
@if (!live()) {<app-pager [page]="data()?.page" [pages]="data()?.pages" [count]="data()?.count" (go)="load($event)" />}
</div>`,
})
export class Audit implements OnInit {
  private api = inject(ApiService); private dialog = inject(DialogService); private toast = inject(ToastService);
  meta = inject(MetaService);
  data = signal<any>(null); live = signal(true); private timer: any;
  f: any = { period: 'live', q: '', category: '', role: '', from: '', to: '', from_time: '', to_time: '', day: '' }; failed = false;
  params = signal<any>({});
  ngOnInit() { this.meta.load(); this.load(1); if (this.live()) this.timer = setInterval(() => this.load(1), 4000); }
  ngOnDestroy() { clearInterval(this.timer); }
  setPeriod(p: string) {
    if (this.live()) this.setLive(false);
    this.f.period = p; this.f.day = '';
    if (p !== 'custom') this.load(1);
  }
  setLive(on: boolean) {
    clearInterval(this.timer);
    this.live.set(on);
    if (on) { this.f.period = 'live'; this.f.day = ''; this.load(1); this.timer = setInterval(() => this.load(1), 4000); }
    else { this.f.period = 'today'; this.load(1); }
  }
  load(page: number) {
    const p = { ...this.f, failed: this.failed ? 1 : '' };
    this.params.set(p);
    this.api.get('audit', { ...p, page, page_size: this.live() ? 10 : 50 })
      .subscribe({ next: r => this.data.set(r), error: e => this.toast.error(e) });
  }
}

// ---------------------------------------------------------------- API explorer & tester (super admin)
@Component({
  selector: 'app-api', imports: [FormsModule, FaPipe, Loading],
  template: `
<div class="page-head"><div><h1>API و تست سرویس‌ها</h1><div class="sub">همه سرویس‌های سامانه با نقش‌های مجاز؛ هر سرویس را با توکن خودتان امتحان کنید.</div></div></div>

<div class="card mb-3">
  <div class="card-header d-flex justify-content-between align-items-center flex-wrap gap-2">
    <span><i class="bi bi-robot ms-1"></i>اتصال هوش مصنوعی (GapGPT)</span>
    <span class="small" [class.text-success]="llm()?.has_key" [class.text-muted]="!llm()?.has_key">
      @if (llm()?.has_key) {<i class="bi bi-check-circle ms-1"></i>کلید ذخیره‌شده: <span class="mono" dir="ltr">{{ llm()?.key_hint }}</span>} @else {کلیدی ثبت نشده است؛ ایجنت از پایگاه دانش پاسخ می‌دهد.}
    </span>
  </div>
  <div class="card-body">
    <div class="row g-2 align-items-end">
      <div class="col-lg-4"><label class="form-label small">کلید API</label>
        <input type="password" class="form-control form-control-sm" dir="ltr" autocomplete="new-password" [(ngModel)]="llmForm.api_key"
          [placeholder]="llm()?.has_key ? 'برای تغییر، کلید جدید را وارد کنید' : 'کلید ساخته‌شده در gapgpt.ir/platform-v2/tokens'"></div>
      <div class="col-lg-3"><label class="form-label small">آدرس سرویس</label><input class="form-control form-control-sm" dir="ltr" [(ngModel)]="llmForm.base_url" placeholder="https://api.gapgpt.ir/v1"></div>
      <div class="col-lg-3"><label class="form-label small">مدل فعلی</label><input class="form-control form-control-sm mono" dir="ltr" [value]="llm()?.model || ''" readonly></div>
      <div class="col-lg-2 d-flex gap-2 flex-wrap">
        <button class="btn btn-sm btn-outline-primary" (click)="changeModel()" [disabled]="llmBusy()"><i class="bi bi-arrow-repeat ms-1"></i>تغییر مدل</button>
        <button class="btn btn-sm btn-outline-danger" (click)="clearKey()" [disabled]="llmBusy() || !llm()?.has_key"><i class="bi bi-key-x ms-1"></i>برداشتن کلید</button>
      </div>
    </div>
    @if (modelPicker()) {
      <div class="card mt-2"><div class="card-body py-2">
        <div class="small mb-2">مدل مورد نظر را انتخاب کنید تا واقعاً جایگزین مدل فعلی شود:</div>
        <div class="d-flex flex-wrap gap-2">@for (m of models(); track m) {
          <button type="button" class="btn btn-sm" [class.btn-primary]="m === llm()?.model" [class.btn-outline-primary]="m !== llm()?.model" (click)="pickModel(m)">{{ m }}</button>}
        </div>
      </div></div>
    }
    <div class="d-flex flex-wrap align-items-center gap-2 mt-2">
      <button class="btn btn-sm btn-primary" (click)="saveLlm()" [disabled]="llmBusy()"><i class="bi bi-save ms-1"></i>ذخیره کلید و آدرس</button>
      <button class="btn btn-sm btn-success" (click)="testLlm()" [disabled]="llmBusy()">
        @if (llmBusy()) {<span class="spinner-border spinner-border-sm ms-1"></span>} تست اتصال</button>
      @if (llmResult(); as r) {
        <span class="small" [class.text-success]="r.ok" [class.text-danger]="!r.ok">
          <i class="bi" [class.bi-check2-circle]="r.ok" [class.bi-exclamation-triangle]="!r.ok"></i> {{ r.detail }}
        </span>
        @if (r.ok) {<span class="small text-muted">پاسخ آزمایشی: «{{ r.reply }}» · {{ r.chat_latency_ms | fa }} میلی‌ثانیه</span>}
      }
    </div>
    @if (models().length) {<div class="small text-muted mt-1">مدل‌های در دسترس: <span dir="ltr" class="mono">{{ models().join(' · ') }}</span></div>}
  </div>
</div>

<div class="card mb-3">
  <div class="card-header d-flex justify-content-between align-items-center flex-wrap gap-2">
    <span><i class="bi bi-envelope-at ms-1"></i>ایمیل، گزارش سه‌ساعته کاربران و ایمیل هر نامه</span>
    <span class="small" [class.text-success]="email()?.configured" [class.text-danger]="!email()?.configured">
      @if (email()?.configured) {<i class="bi bi-check-circle ms-1"></i>فعال — گیرنده گزارش و نامه‌ها: <span class="mono" dir="ltr">{{ email()?.report_email }}</span>} @else {تنظیم نشده؛ مشخصات SMTP را وارد کنید.}
    </span>
  </div>
  <div class="card-body">
    <div class="row g-2 align-items-end">
      <div class="col-lg-3"><label class="form-label small">میزبان SMTP</label><input class="form-control form-control-sm" dir="ltr" [(ngModel)]="emailForm.host" placeholder="smtp.gmail.com"></div>
      <div class="col-lg-2"><label class="form-label small">پورت</label><input class="form-control form-control-sm" dir="ltr" [(ngModel)]="emailForm.port" placeholder="465"></div>
      <div class="col-lg-2"><label class="form-label small">امنیت</label><select class="form-select form-select-sm" [(ngModel)]="emailForm.tls"><option value="ssl">SSL (۴۶۵)</option><option value="starttls">STARTTLS (۵۸۷)</option><option value="none">بدون رمزنگاری</option></select></div>
      <div class="col-lg-2"><label class="form-label small">نام کاربری</label><input class="form-control form-control-sm" dir="ltr" autocomplete="off" [(ngModel)]="emailForm.user"></div>
      <div class="col-lg-3"><label class="form-label small">رمز / App Password</label><input type="password" class="form-control form-control-sm" dir="ltr" autocomplete="new-password" [(ngModel)]="emailForm.pass" [placeholder]="email()?.has_pass ? 'ذخیره‌شده ' + (email()?.pass_hint || '') + ' — برای تغییر وارد کنید' : 'رمز اپلیکیشن'"></div>
      <div class="col-lg-3"><label class="form-label small">فرستنده (From)</label><input class="form-control form-control-sm" dir="ltr" [(ngModel)]="emailForm.from" placeholder="nextron.team@gmail.com"></div>
      <div class="col-lg-3"><label class="form-label small">گیرنده گزارش سه‌ساعته و نامه‌ها</label><input class="form-control form-control-sm" dir="ltr" [(ngModel)]="emailForm.report_email" placeholder="nextron.team@gmail.com"></div>
      <div class="col-lg-6 d-flex gap-2 flex-wrap">
        <button class="btn btn-sm btn-primary" (click)="saveEmail()" [disabled]="emailBusy()"><i class="bi bi-save ms-1"></i>ذخیره تنظیمات ایمیل</button>
        <button class="btn btn-sm btn-success" (click)="testEmail()" [disabled]="emailBusy()"><i class="bi bi-send ms-1"></i>ایمیل آزمایشی</button>
        <button class="btn btn-sm btn-outline-primary" (click)="sendReport()" [disabled]="emailBusy()"><i class="bi bi-bar-chart ms-1"></i>ارسال فوری گزارش کاربران</button>
      </div>
    </div>
    <div class="small text-muted mt-2">گزارش کلی کاربران هر ۳ ساعت یک‌بار به‌صورت خودکار ارسال می‌شود و برای هر نامه یا پیام جدید یک ایمیل جداگانه با جزئیات فرستنده، گیرنده، موضوع و متن فرستاده می‌شود.@if (email()?.last_report_at) { آخرین گزارش: {{ email()?.last_report_at | fa }}}</div>
  </div>
</div>

@if (data(); as d) {
<div class="row g-3 mb-3">
  <div class="col-md-3 col-6"><div class="card kpi"><div><div class="l">دیتابیس</div><div class="v fs-5" [class.text-success]="d.health.db" [class.text-danger]="!d.health.db">{{ d.health.db ? 'سالم' : 'قطع' }}</div></div><div class="i" style="background:#e4f6ec;color:#17723f"><i class="bi bi-database-check"></i></div></div></div>
  <div class="col-md-3 col-6"><div class="card kpi"><div><div class="l">Ping دیتابیس</div><div class="v fs-5">{{ d.health.db_ping_ms | fa }} ms</div></div><div class="i" style="background:#e8f0fb;color:#1e4e8c"><i class="bi bi-speedometer"></i></div></div></div>
  <div class="col-md-3 col-6"><div class="card kpi"><div><div class="l">اتصال‌های pool</div><div class="v fs-5">{{ d.health.pool_total | fa }} / {{ d.health.pool_max | fa }}</div></div><div class="i" style="background:#fff4e0;color:#9a5b00"><i class="bi bi-diagram-3"></i></div></div></div>
  <div class="col-md-3 col-6"><div class="card kpi"><div><div class="l">ایجنت (GapGPT)</div><div class="v fs-6">{{ d.health.llm ? 'فعال · ' + d.health.llm_model : 'غیرفعال (پایگاه دانش)' }}</div></div><div class="i" style="background:#f1e9fd;color:#6b3fb5"><i class="bi bi-robot"></i></div></div></div>
</div>
<div class="row g-3">
  <div class="col-lg-5"><div class="card"><div class="card-header"><input class="form-control form-control-sm" [(ngModel)]="q" placeholder="جستجو در {{ d.routes.length | fa }} سرویس…"></div>
    <div class="api-list">@for (g of groups(); track g.name) {<div class="sect-h">{{ g.name }}</div>
      @for (r of g.items; track r.method + r.path) {<a href="javascript:void(0)" class="api-row" [class.sel]="sel === r" (click)="pick(r)">
        <span class="m m-{{ r.method }}">{{ r.method }}</span><span class="p" dir="ltr">{{ r.path }}</span><span class="t">{{ r.title }}</span></a>}}</div></div></div>
  <div class="col-lg-7">
    @if (health(); as h) {
    <div class="card mb-3"><div class="card-header"><i class="bi bi-clock-history ms-1"></i>زمانبندی تست سلامت سرویسها</div><div class="card-body">
      <div class="row g-2 align-items-end">
        <div class="col-md-4"><div class="form-check form-switch mb-2"><input class="form-check-input" type="checkbox" id="hcen" [(ngModel)]="healthForm.enabled"><label class="form-check-label small" for="hcen">پایش خودکار فعال</label></div></div>
        <div class="col-md-4"><label class="form-label small mb-1">هر چند دقیقه</label><input type="number" min="1" max="1440" class="form-control form-control-sm" [(ngModel)]="healthForm.interval_minutes"></div>
        <div class="col-md-4 d-flex gap-2"><button class="btn btn-sm btn-primary" (click)="saveHealth()" [disabled]="healthBusy()">ذخیره زمانبندی</button>
          <button class="btn btn-sm btn-outline-success" (click)="runHealth()" [disabled]="healthBusy()">@if (healthBusy()) {<span class="spinner-border spinner-border-sm ms-1"></span>} اجرای الان</button></div>
      </div>
      <div class="small text-muted mt-2">آخرین اجرا: {{ (h.last_run || '—') | fa }} · موارد حیاتی: API، دیتابیس و تنظیمات ایجنت</div>
    </div></div>
    <div class="card"><div class="card-header d-flex justify-content-between align-items-center"><span>نتایج تست‌ها</span>@if (h.checks?.length) {<span class="badge" [class.bg-success]="allHealthOk(h.checks)" [class.bg-danger]="!allHealthOk(h.checks)">{{ allHealthOk(h.checks) ? 'همهٔ سرویس‌ها سالم' : 'نیاز به بررسی' }}</span>}</div><div class="table-responsive"><table class="table table-hover mb-0"><thead><tr>
      <th scope="col">بخش</th><th scope="col">کد وضعیت</th><th scope="col">نتیجه</th><th scope="col">مشکل</th><th scope="col">راهکار</th><th scope="col">جزئیات</th><th scope="col">زمان</th>
    </tr></thead><tbody>
      @for (c of h.checks; track $index) {<tr>
        <td class="small fw-bold">{{ c.endpoint }}</td>
        <td><span class="badge" [class.bg-success]="c.ok" [class.bg-danger]="!c.ok">{{ c.status_code }}</span></td>
        <td>@if (c.ok) {<span class="text-success small">سالم</span>} @else {<span class="text-danger small">مشکل دارد</span>}</td>
        <td class="small">{{ c.problem || '—' }}</td><td class="small">{{ c.solution || '—' }}</td>
        <td class="small text-muted">{{ c.detail || '—' }}</td><td class="small text-nowrap">{{ c.checked_at | fa }}</td></tr>}
      @empty {<tr><td colspan="7" class="text-center text-muted py-4">هنوز تستی اجرا نشده است.</td></tr>}
    </tbody></table></div></div>
    } @else {<div class="card card-body text-center text-muted py-5"><span class="spinner-border"></span></div>}
  </div>
</div>
} @else {<app-loading />}`,
})
export class ApiExplorer implements OnInit {
  private api = inject(ApiService); private http = inject(HttpClient); private auth = inject(AuthService); private dialog = inject(DialogService); private toast = inject(ToastService);
  data = signal<any>(null); q = ''; sel: any = null; path = ''; body = ''; resp: any = null; busy = false;
  llm = signal<any>(null); llmResult = signal<any>(null); models = signal<string[]>([]); llmBusy = signal(false); modelPicker = signal(false);
  llmForm: any = { api_key: '', base_url: '', model: '' };
  email = signal<any>(null); emailBusy = signal(false);
  emailForm: any = { host: '', port: '465', tls: 'ssl', user: '', pass: '', from: '', report_email: 'nextron.team@gmail.com' };
  health = signal<any>(null); healthBusy = signal(false); healthForm: any = { enabled: false, interval_minutes: 60 };
  allHealthOk(checks: any[]) { return (checks || []).every((c: any) => !!c?.ok); }
  private autoSub = inject(AutoRefreshService).ticks$.pipe(takeUntilDestroyed()).subscribe(() => {
    this.api.get('admin/api/health').subscribe({ next: (r: any) => this.health.set(r), error: () => {} });
  });
  groupNames: Record<string, string> = { auth: 'احراز هویت', system: 'سیستم', notifications: 'اعلان', orgs: 'سازمان و واحد', users: 'کاربران', projects: 'پروژه', tasks: 'تسک و ارجاع',
    tickets: 'تیکت', mail: 'پیام', letters: 'نامه', reviews: 'بررسی سورس', followups: 'پیگیری', satisfaction: 'رضایت‌مندی', finance: 'مالی', reports: 'گزارش', agent: 'ایجنت', points: 'امتیاز و پاداش' };
  groups() {
    const q = this.q.trim().toLowerCase(); const out: any = {};
    for (const r of this.data()?.routes || []) {
      if (q && !(r.path.toLowerCase().includes(q) || r.title.includes(q))) continue;
      const g = this.groupNames[r.group] || r.group; (out[g] ||= []).push(r);
    }
    return Object.entries(out).map(([name, items]) => ({ name, items: items as any[] }));
  }
  ngOnInit() { this.api.get('admin/api').subscribe(r => this.data.set(r)); this.loadLlm(); this.loadEmail(); this.loadHealth(); }
  loadEmail() {
    this.api.get('admin/email').subscribe({
      next: (r: any) => {
        this.email.set(r);
        this.emailForm = { host: r.host || '', port: r.port || '465', tls: r.tls || 'ssl', user: r.user || '', pass: '', from: r.from || '', report_email: r.report_email || 'nextron.team@gmail.com' };
      },
      error: () => {},
    });
  }
  saveEmail() {
    this.emailBusy.set(true);
    this.api.post('admin/email', this.emailForm).subscribe({
      next: () => { this.emailBusy.set(false); this.emailForm.pass = ''; this.toast.ok('تنظیمات ایمیل ذخیره شد.'); this.loadEmail(); },
      error: e => { this.emailBusy.set(false); this.toast.error(e); },
    });
  }
  testEmail() {
    this.emailBusy.set(true);
    this.api.post('admin/email/test', { to: this.emailForm.report_email || '' }).subscribe({
      next: (r: any) => { this.emailBusy.set(false); this.toast.ok(`ایمیل آزمایشی به ${r.to} ارسال شد.`); },
      error: e => { this.emailBusy.set(false); this.toast.error(e); },
    });
  }
  sendReport() {
    this.emailBusy.set(true);
    this.api.post('admin/email/report', {}).subscribe({
      next: (r: any) => { this.emailBusy.set(false); this.toast.ok(`گزارش کاربران به ${r.to} ارسال شد.`); this.loadEmail(); },
      error: e => { this.emailBusy.set(false); this.toast.error(e); },
    });
  }
  loadHealth() {
    this.api.get('admin/api/health').subscribe({
      next: (r: any) => { this.health.set(r); this.healthForm = { enabled: !!r.enabled, interval_minutes: r.interval || 60 }; },
      error: e => this.toast.error(e),
    });
  }
  saveHealth() {
    this.healthBusy.set(true);
    this.api.post('admin/api/health/config', this.healthForm).subscribe({
      next: (r: any) => { this.healthBusy.set(false); this.toast.ok(r.detail || 'زمانبندی ذخیره شد.'); this.loadHealth(); },
      error: e => { this.healthBusy.set(false); this.toast.error(e); },
    });
  }
  runHealth() {
    this.healthBusy.set(true);
    this.api.post('admin/api/health/run', {}).subscribe({
      next: (r: any) => { this.healthBusy.set(false); this.toast.ok('تست سلامت اجرا شد.'); this.loadHealth(); },
      error: e => { this.healthBusy.set(false); this.toast.error(e); },
    });
  }
  loadLlm() {
    this.api.get('admin/llm').subscribe({
      next: (r: any) => { this.llm.set(r); this.llmForm = { api_key: '', base_url: r.base_url, model: r.model }; },
      error: e => this.toast.error(e),
    });
  }
  saveLlm() {
    this.llmBusy.set(true);
    this.api.post('admin/llm', this.llmForm).subscribe({
      next: (r: any) => { this.llmBusy.set(false); this.toast.ok(r.detail || 'ذخیره شد.'); this.loadLlm(); },
      error: e => { this.llmBusy.set(false); this.toast.error(e); },
    });
  }
  fetchModels() {
    this.llmBusy.set(true);
    this.api.get('admin/llm/models', { api_key: this.llmForm.api_key, base_url: this.llmForm.base_url }).subscribe({
      next: (r: any) => { this.llmBusy.set(false); this.models.set(r.models || []); this.toast.ok(`${(r.models || []).length} مدل دریافت شد.`); },
      error: e => { this.llmBusy.set(false); this.toast.error(e); },
    });
  }
  changeModel() {
    this.modelPicker.set(false);
    this.llmBusy.set(true);
    this.api.get('admin/llm/models', { api_key: this.llmForm.api_key, base_url: this.llmForm.base_url }).subscribe({
      next: (r: any) => { this.llmBusy.set(false); this.models.set(r.models || []); this.modelPicker.set(true); },
      error: e => { this.llmBusy.set(false); this.toast.error(e); },
    });
  }
  pickModel(m: string) {
    this.llmBusy.set(true);
    this.api.post('admin/llm/set-model', { model: m }).subscribe({
      next: (r: any) => { this.llmBusy.set(false); this.toast.ok(r.detail || 'مدل تغییر یافت.'); this.modelPicker.set(false); this.loadLlm(); },
      error: e => { this.llmBusy.set(false); this.toast.error(e); },
    });
  }
  async clearKey() {
    if (!await this.dialog.confirm('کلید API به‌طور کامل برداشته شود؟ ایجنت فقط از پایگاه دانش پاسخ می‌دهد.', { title: 'برداشتن کلید API', okText: 'برداشتن کلید' })) return;
    this.llmBusy.set(true);
    this.api.post('admin/llm/clear-key', {}).subscribe({
      next: (r: any) => { this.llmBusy.set(false); this.toast.ok(r.detail || 'کلید برداشته شد.'); this.llmForm.api_key = ''; this.modelPicker.set(false); this.loadLlm(); },
      error: e => { this.llmBusy.set(false); this.toast.error(e); },
    });
  }
  testLlm() {
    this.llmBusy.set(true); this.llmResult.set(null);
    this.api.post('admin/llm/test', this.llmForm).subscribe({
      next: (r: any) => { this.llmBusy.set(false); this.llmResult.set(r); if (r.models?.length) this.models.set(r.models); },
      error: e => { this.llmBusy.set(false); this.toast.error(e); },
    });
  }
  pick(r: any) {
    this.sel = r; this.resp = null;
    this.path = r.path.replace('{id}', '1').replace('{key}', 'CRM-1') + (r.sample?.startsWith('?') ? r.sample : '');
    this.body = r.sample && !r.sample.startsWith('?') ? JSON.stringify(JSON.parse(r.sample), null, 2) : '{}';
  }
  send() {
    let payload: any = null;
    if (this.sel.method !== 'GET') { try { payload = JSON.parse(this.body || '{}'); } catch { this.resp = { status: 0, ms: 0, text: 'JSON نامعتبر است.' }; return; } }
    this.busy = true; const t0 = performance.now();
    const headers = new HttpHeaders({ 'Content-Type': 'application/json' });
    this.http.request(this.sel.method, this.path, { body: payload, headers, observe: 'response', responseType: 'text' }).subscribe({
      next: r => this.done(r.status, r.body, t0), error: e => this.done(e.status, e.error, t0),
    });
  }
  private done(status: number, text: any, t0: number) {
    this.busy = false;
    let pretty = typeof text === 'string' ? text : JSON.stringify(text);
    try { pretty = JSON.stringify(JSON.parse(pretty), null, 2); } catch { }
    if (pretty && pretty.length > 20000) pretty = pretty.slice(0, 20000) + '\n…';
    this.resp = { status, ms: Math.round(performance.now() - t0), text: pretty };
  }
}

// ---------------------------------------------------------------- agent console + knowledge base
@Component({
  selector: 'app-agent-console', imports: [DecimalPipe, FormsModule, AgentPanel, Pager, Modal, FaPipe, RouterLink],
  template: `
<div class="page-head"><div><h1>کنسول ایجنت راهکار</h1><div class="sub">کیفیت پیشنهادها، آنچه ایجنت از بازخوردها یاد گرفته و مدیریت پایگاه دانش هر سازمان</div></div>
  <div class="d-flex gap-2 align-items-center">
    @if (isSA) {
      <select class="form-select form-select-sm" style="min-width:190px" [(ngModel)]="f.org" (change)="onOrgChange()">
        <option value="">— انتخاب سازمان —</option>
        <option value="0">دانش مشترک (همه سازمان‌ها)</option>
        @for (o of orgs; track o.id) {<option [value]="o.id">{{ o.name }}</option>}
      </select>
    }
    <button class="btn btn-primary btn-sm" (click)="openForm()"><i class="bi bi-plus-lg ms-1"></i>افزودن دانش</button>
  </div></div>
@if (stats(); as s) {
<div class="row g-3 mb-3">
  <div class="col-md-3 col-6"><div class="card kpi" role="button" tabindex="0" style="cursor:pointer" (click)="openCard('knowledge')" (keydown.enter)="openCard('knowledge')"><div><div class="l">آیتم‌های دانش</div><div class="v">{{ s.stats.knowledge | fa }}</div><small class="text-muted">{{ s.stats.learned | fa }} مورد از بازخورد کاربران</small></div><div class="i" style="background:#e8f0fb;color:#1e4e8c"><i class="bi bi-journal-bookmark"></i></div></div></div>
  <div class="col-md-3 col-6"><div class="card kpi" role="button" tabindex="0" style="cursor:pointer" (click)="openCard('suggestions')" (keydown.enter)="openCard('suggestions')"><div><div class="l">پیشنهادها</div><div class="v">{{ s.stats.suggestions | fa }}</div><small class="text-muted">{{ s.stats.suggestions_week | fa }} در ۷ روز اخیر</small></div><div class="i" style="background:#f1e9fd;color:#6b3fb5"><i class="bi bi-lightbulb"></i></div></div></div>
  <div class="col-md-3 col-6"><div class="card kpi" role="button" tabindex="0" style="cursor:pointer" (click)="openCard('satisfaction')" (keydown.enter)="openCard('satisfaction')"><div><div class="l">رضایت از پاسخ‌ها</div><div class="v text-success">{{ s.stats.likes + s.stats.dislikes ? (100 * s.stats.likes / (s.stats.likes + s.stats.dislikes) | number:'1.0-0') + '٪' : '—' }}</div><small class="text-muted">{{ s.stats.likes | fa }} لایک · {{ s.stats.dislikes | fa }} دیسلایک</small></div><div class="i" style="background:#e4f6ec;color:#17723f"><i class="bi bi-hand-thumbs-up"></i></div></div></div>
  <div class="col-md-3 col-6"><div class="card kpi" role="button" tabindex="0" style="cursor:pointer" (click)="openCard('engine')" (keydown.enter)="openCard('engine')"><div><div class="l">موتور پاسخ</div><div class="v fs-6">{{ s.stats.llm_enabled ? 'GapGPT · ' + s.stats.llm_model : 'پایگاه دانش (بدون کلید API)' }}</div><small class="text-muted" dir="ltr">{{ s.stats.llm_base }}</small></div><div class="i" style="background:#fff4e0;color:#9a5b00"><i class="bi bi-cpu"></i></div></div></div>
</div>
<div class="row g-3 mb-4">
  <div class="col-lg-6"><app-agent targetType="free" /></div>
  <div class="col-lg-6"><div class="card h-100"><div class="card-header d-flex justify-content-between align-items-center"><span>آخرین بازخوردها</span><small class="text-muted fw-normal">برای دیدن تسک، روی هر بازخورد کلیک کنید</small></div><div class="list-group list-group-flush small">
    @for (f of s.recent_feedback; track $index) {<button type="button" class="list-group-item list-group-item-action text-start w-100 fb-row" (click)="openFeedback(f)">
      <i class="bi" [class.bi-hand-thumbs-up-fill]="f.vote === 1" [class.text-success]="f.vote === 1" [class.bi-hand-thumbs-down-fill]="f.vote === -1" [class.text-danger]="f.vote === -1"></i>
      <b>{{ f.user }}</b> · {{ f.query }} <span class="text-muted">{{ f.created_at | fa }}</span>
      @if (f.target_type === 'task' && f.task_key) {<span class="badge text-bg-light border ms-1">{{ f.task_key }}</span>}
      @if (f.comment) {<div class="text-muted">«{{ f.comment }}»</div>}
      <i class="bi bi-chevron-left text-muted float-end" aria-hidden="true"></i>
    </button>}
    @empty {<div class="list-group-item text-muted">هنوز بازخوردی ثبت نشده است.</div>}</div></div></div>
</div>}
<div class="filter-box row g-2 align-items-end">
  <div class="col-md-5"><label>جستجو در پایگاه دانش</label><input class="form-control form-control-sm" [(ngModel)]="f.q" (ngModelChange)="load(1)" (keyup.enter)="load(1)"></div>
  <div class="col-md-3"><label>منبع</label><select class="form-select form-select-sm" [(ngModel)]="f.source" (change)="load(1)"><option value="">همه</option><option value="task">تسک‌های حل‌شده</option><option value="ticket">تیکت‌های بسته‌شده</option><option value="feedback">بازخورد کاربران</option><option value="manual">ثبت دستی</option></select></div>
  <div class="col-md-2"><div class="form-check"><input class="form-check-input" type="checkbox" id="ki" [(ngModel)]="f.inactive" (change)="load(1)"><label class="form-check-label small" for="ki">نمایش غیرفعال‌ها</label></div></div>
</div>
@if (f.org === '') {
  <div class="card"><div class="card-body text-center text-muted py-5">
    <i class="bi bi-building fs-2 d-block mb-2"></i>
    برای دیدن پایگاه دانش، ابتدا یک سازمان را از فهرست بالا انتخاب کنید.
  </div></div>
} @else {
<div class="card"><table class="table table-hover mb-0"><thead><tr><th>عنوان</th>@if (isSA) {<th>سازمان</th>}<th>موضوع</th><th>منبع</th><th>لایک</th><th>دیسلایک</th><th>استفاده</th><th></th></tr></thead><tbody>
  @for (k of data()?.results; track k.id) {<tr [class.text-muted]="!k.active"><td><b>{{ k.title }}</b><div class="small text-muted text-truncate" style="max-width:520px">{{ k.solution }}</div></td>
    @if (isSA) {<td class="small">{{ k.org || 'مشترک' }}</td>}<td class="small">{{ k.category }}</td>
    <td class="small">{{ k.source_label }} {{ k.source_ref }}<br><span class="text-muted">{{ k.author }}</span></td><td>{{ k.likes | fa }}</td><td>{{ k.dislikes | fa }}</td><td>{{ k.uses | fa }}</td>
    <td class="text-nowrap"><button class="btn btn-sm btn-light" title="ویرایش" (click)="openForm(k)"><i class="bi bi-pencil"></i></button>@if (isSA) {<button class="btn btn-sm btn-outline-danger me-1" title="حذف دانش" (click)="removeKnowledge(k)"><i class="bi bi-trash"></i></button>}</td></tr>}
  @empty {<tr><td colspan="8" class="text-center text-muted py-4">برای این سازمان دانشی ثبت نشده است.</td></tr>}
</tbody></table><app-pager [page]="data()?.page" [pages]="data()?.pages" [count]="data()?.count" (go)="load($event)" /></div>
}
@if (form) {<app-modal [title]="form.id ? 'ویرایش دانش' : 'افزودن دانش'" (close)="form = null">
  <label class="form-label">عنوان</label><input class="form-control mb-2" [(ngModel)]="form.title">
  <label class="form-label">موضوع</label><input class="form-control mb-2" [(ngModel)]="form.category">
  <label class="form-label">شرح مشکل</label><textarea class="form-control mb-2" rows="3" [(ngModel)]="form.problem"></textarea>
  <label class="form-label">راه‌حل</label><textarea class="form-control mb-2" rows="5" [(ngModel)]="form.solution"></textarea>
  @if (form.id) {<div class="form-check mb-2"><input class="form-check-input" type="checkbox" id="kact" [(ngModel)]="form.active"><label class="form-check-label" for="kact">فعال (در پیشنهادها استفاده شود)</label></div>}
  @else if (isSA) {
    <div class="form-check mb-2"><input class="form-check-input" type="checkbox" id="kg" [(ngModel)]="form.global"><label class="form-check-label" for="kg">مشترک برای همه سازمان‌ها</label></div>
    @if (!form.global) {<label class="form-label">سازمان</label><select class="form-select mb-2" [(ngModel)]="form.org_id"><option [ngValue]="0">— انتخاب سازمان —</option>@for (o of orgs; track o.id) {<option [ngValue]="o.id">{{ o.name }}</option>}</select>}
  }
  <div class="d-flex gap-2 align-items-center">
    <button class="btn btn-primary" (click)="save()">ذخیره</button>
    @if (form.id && isSA) {
      <button type="button" class="btn btn-outline-danger me-auto" (click)="removeKnowledge(form)"><i class="bi bi-trash ms-1"></i>حذف دانش</button>
    }
  </div>

  @if (!form.id) {
  <hr class="my-4">
  <div class="upload-box">
    <div class="fw-bold small mb-2"><i class="bi bi-file-earmark-arrow-up ms-1"></i>بارگذاری فایل دانش</div>
    <input type="file" class="form-control form-control-sm" (change)="pickFile($event)">
    <div class="hint mt-1">هر نوع فایل متنی/سند قابل بارگذاری است (CSV با ستون‌های title, problem, solution, category یا متن آزاد).</div>
    @if (isSA) {<label class="form-label small mt-2">سازمان مقصد فایل</label>
      <select class="form-select form-select-sm mb-2" [(ngModel)]="upOrg"><option value="">دانش مشترک</option>@for (o of orgs; track o.id) {<option [value]="o.id">{{ o.name }}</option>}</select>}
    <button class="btn btn-sm btn-outline-primary mt-2" [disabled]="!file || uploading()" (click)="upload()">
      @if (uploading()) {<span class="spinner-border spinner-border-sm ms-1"></span>} بارگذاری فایل</button>
  </div>}
</app-modal>}
@if (fb) {<app-modal title="جزئیات بازخورد" (close)="fb = null">
  <div class="d-flex align-items-center gap-2 flex-wrap mb-2">
    <i class="bi fs-5" [class.bi-hand-thumbs-up-fill]="fb.vote === 1" [class.text-success]="fb.vote === 1" [class.bi-hand-thumbs-down-fill]="fb.vote === -1" [class.text-danger]="fb.vote === -1"></i>
    <b>{{ fb.user }}</b>
    <span class="small text-muted">{{ fb.created_at | fa }}</span>
  </div>
  <div class="mb-2"><div class="small text-muted">پرسش / موضوع:</div><div>{{ fb.query }}</div></div>
  <div class="mb-2"><div class="small text-muted">نظر کاربر:</div><div>@if (fb.comment) {«{{ fb.comment }}»} @else {<span class="text-muted">بدون توضیح</span>}</div></div>
  <hr>
  <div class="mb-3">
    <div class="small text-muted">این بازخورد برای این مورد ثبت شده است:</div>
    @if (fb.target_type === 'task' && fb.task_key) {
      <div class="fw-bold"><i class="bi bi-kanban ms-1"></i>تسک {{ fb.task_key }}: {{ fb.task_title }}</div>
    } @else if (fb.target_type === 'task') {
      <div class="fw-bold">تسک (حذف‌شده یا بدون شناسه)</div>
    } @else if (fb.target_type === 'ticket' && fb.ticket_number) {
      <div class="fw-bold"><i class="bi bi-headset ms-1"></i>تیکت {{ fb.ticket_number }}: {{ fb.ticket_subject }}</div>
    } @else if (fb.target_type === 'ticket') {
      <div class="fw-bold">تیکت (حذف‌شده یا بدون شناسه)</div>
    } @else {
      <div class="fw-bold">سؤال آزاد از ایجنت (بدون تسک)</div>
    }
  </div>
  <div class="d-flex gap-2">
    @if (fb.target_type === 'task' && fb.task_key) {<a class="btn btn-sm btn-primary" [routerLink]="['/tasks', fb.task_key]" (click)="fb = null"><i class="bi bi-box-arrow-up-left ms-1"></i>مشاهده تسک</a>}
    @else if (fb.target_type === 'ticket' && fb.ticket_number) {<a class="btn btn-sm btn-primary" [routerLink]="['/tickets', fb.target_id]" (click)="fb = null"><i class="bi bi-box-arrow-up-left ms-1"></i>مشاهده تیکت</a>}
    <button class="btn btn-sm btn-light" type="button" (click)="fb = null">بستن</button>
  </div>
</app-modal>}
@if (cardModal(); as cm) {
<app-modal [title]="cm === 'knowledge' ? 'آیتم‌های دانش' : cm === 'suggestions' ? 'جزئیات پیشنهادها' : cm === 'satisfaction' ? 'رضایت از پاسخ‌ها' : 'مشخصات موتور پاسخ'" (close)="cardModal.set(null)">
  @if (cm === 'knowledge') {
    <div class="small text-muted mb-2">مجموع: {{ stats()?.stats?.knowledge | fa }} آیتم ({{ stats()?.stats?.learned | fa }} مورد از بازخورد کاربران)</div>
    <div class="list-group list-group-flush small" style="max-height:55vh;overflow-y:auto">
      @for (k of knowledgeModalItems(); track k.id) {
        <button type="button" class="list-group-item list-group-item-action text-start d-flex justify-content-between align-items-center gap-2" (click)="cardModal.set(null); openForm(k)">
          <div><div class="fw-bold">{{ k.title }}</div><div class="text-muted text-truncate" style="max-width:420px">{{ k.solution }}</div></div>
          <span class="badge text-bg-light border text-nowrap">{{ k.source_label }}</span>
        </button>
      } @empty {<div class="list-group-item text-muted">آیتمی برای نمایش وجود ندارد.</div>}
    </div>
  } @else if (cm === 'suggestions') {
    <div class="row g-2 mb-3">
      <div class="col-6"><div class="card card-body py-2 text-center"><div class="small text-muted">کل پیشنهادها</div><div class="fs-4 fw-bold">{{ stats()?.stats?.suggestions | fa }}</div></div></div>
      <div class="col-6"><div class="card card-body py-2 text-center"><div class="small text-muted">۷ روز اخیر</div><div class="fs-4 fw-bold text-primary">{{ stats()?.stats?.suggestions_week | fa }}</div></div></div>
    </div>
    <div class="small text-muted mb-2">آخرین پرسش‌ها و بازخوردهای ثبت‌شده:</div>
    <div class="list-group list-group-flush small" style="max-height:38vh;overflow-y:scroll">
      @for (f of stats()?.recent_feedback || []; track $index) {
        <button type="button" class="list-group-item list-group-item-action text-start" (click)="cardModal.set(null); openFeedback(f)">
          <b>{{ f.user }}</b> · {{ f.query }} <span class="text-muted">{{ f.created_at | fa }}</span>
        </button>
      } @empty {<div class="list-group-item text-muted">هنوز موردی ثبت نشده است.</div>}
    </div>
  } @else if (cm === 'satisfaction') {
    <div class="row g-2 mb-3">
      <div class="col-4"><div class="card card-body py-2 text-center"><div class="small text-muted">درصد رضایت</div><div class="fs-5 fw-bold text-success">{{ stats()?.stats?.likes + stats()?.stats?.dislikes ? (100 * stats()?.stats?.likes / (stats()?.stats?.likes + stats()?.stats?.dislikes) | number:'1.0-0') + '٪' : '—' }}</div></div></div>
      <div class="col-4"><div class="card card-body py-2 text-center"><div class="small text-muted">لایک</div><div class="fs-5 fw-bold text-success">{{ stats()?.stats?.likes | fa }}</div></div></div>
      <div class="col-4"><div class="card card-body py-2 text-center"><div class="small text-muted">دیسلایک</div><div class="fs-5 fw-bold text-danger">{{ stats()?.stats?.dislikes | fa }}</div></div></div>
    </div>
    <div class="list-group list-group-flush small" style="max-height:38vh;overflow-y:scroll">
      @for (f of stats()?.recent_feedback || []; track $index) {
        <button type="button" class="list-group-item list-group-item-action text-start" (click)="cardModal.set(null); openFeedback(f)">
          <i class="bi ms-1" [class.bi-hand-thumbs-up-fill]="f.vote === 1" [class.text-success]="f.vote === 1" [class.bi-hand-thumbs-down-fill]="f.vote === -1" [class.text-danger]="f.vote === -1"></i>
          <b>{{ f.user }}</b> · {{ f.query }}
          @if (f.comment) {<div class="text-muted">«{{ f.comment }}»</div>}
        </button>
      } @empty {<div class="list-group-item text-muted">هنوز بازخوردی ثبت نشده است.</div>}
    </div>
  } @else if (cm === 'engine') {
    <div class="mb-2"><span class="text-muted small">وضعیت: </span><b>{{ stats()?.stats?.llm_enabled ? 'متصل به GapGPT' : 'پایگاه دانش (بدون کلید API)' }}</b></div>
    <div class="mb-2"><span class="text-muted small">مدل فعال: </span><span class="mono" dir="ltr">{{ stats()?.stats?.llm_model || '—' }}</span></div>
    <div class="mb-3"><span class="text-muted small">آدرس سرویس: </span><span class="mono" dir="ltr">{{ stats()?.stats?.llm_base || '—' }}</span></div>
    @if (isSA) {<a class="btn btn-sm btn-primary" routerLink="/admin/api" (click)="cardModal.set(null)">مدیریت کلید و مدل در صفحه API</a>}
  }
</app-modal>}
`,
})
export class AgentConsole implements OnInit {
  private api = inject(ApiService); private dialog = inject(DialogService); private toast = inject(ToastService); private auth = inject(AuthService); private http = inject(HttpClient);
  stats = signal<any>(null); data = signal<any>(null); f: any = { q: '', source: '', inactive: false, org: '' }; form: any = null; fb: any = null;
  cardModal = signal<'knowledge' | 'suggestions' | 'satisfaction' | 'engine' | null>(null);
  knowledgeModalItems = signal<any[]>([]);
  openFeedback(f: any) { this.fb = f; }
  openCard(kind: 'knowledge' | 'suggestions' | 'satisfaction' | 'engine') {
    if (kind === 'knowledge') {
      this.api.get('agent/knowledge', { inactive: 1, page: 1 }).subscribe({
        next: (r: any) => this.knowledgeModalItems.set(r?.results || []),
        error: () => this.knowledgeModalItems.set(this.data()?.results || []),
      });
    }
    this.cardModal.set(kind);
  }
  isSA = this.auth.is('super_admin');
  orgs: any[] = []; file: File | null = null; upOrg = ''; uploading = signal(false);
  private autoSub = inject(AutoRefreshService).ticks$.pipe(takeUntilDestroyed()).subscribe(() => {
    this.loadStats();
    if (this.data()) this.load(this.data()?.page || 1);
  });
  ngOnInit() {
    this.loadStats();
    if (this.isSA) this.api.get('orgs').subscribe(o => this.orgs = o); else this.f.org = '0';
  }
  onOrgChange() { if (this.f.org === '') { this.data.set(null); return; } this.load(1); this.loadStats(); }
  loadStats() { this.api.get('agent/stats', { org: this.f.org }).subscribe({ next: s => this.stats.set(s), error: () => {} }); }
  load(p: number) { this.api.get('agent/knowledge', { ...this.f, inactive: this.f.inactive ? 1 : '', page: p }).subscribe({ next: r => this.data.set(r), error: e => this.toast.error(e) }); }
  async removeKnowledge(k: any) {
    if (!k?.id) return;
    const ok = await this.dialog.confirm(`آیتم دانش «${k.title}» از پایگاه دانش ایجنت حذف شود؟`, {
      title: 'حذف دانش ایجنت',
      okText: 'حذف',
    });
    if (!ok) return;
    this.api.delete(`agent/knowledge/${k.id}`).subscribe({
      next: (r: any) => {
        this.toast.ok(r?.detail || 'آیتم دانش حذف شد.');
        this.form = null;
        this.loadStats();
        if (this.data()) this.load(this.data()?.page || 1);
      },
      error: e => this.toast.error(e),
    });
  }
  openForm(k?: any) {
    this.file = null; this.upOrg = '';
    this.form = k
      ? { ...k }
      : { title: '', category: '', problem: '', solution: '', description: '', global: false, org_id: this.f.org && this.f.org !== '0' ? +this.f.org : 0 };
  }
  pickFile(e: Event) { this.file = (e.target as HTMLInputElement).files?.[0] || null; }
  upload() {
    if (!this.file) return;
    const fd = new FormData();
    fd.append('file', this.file);
    if (this.form.description) fd.append('description', this.form.description);
    if (this.isSA && this.upOrg) fd.append('org_id', this.upOrg);
    this.uploading.set(true);
    this.http.post<any>('/api/agent/knowledge/upload', fd).subscribe({
      next: r => { this.uploading.set(false); this.toast.ok(r.detail); this.form = null; this.file = null; this.load(1); this.loadStats(); },
      error: e => { this.uploading.set(false); this.toast.error(e); },
    });
  }
  save() {
    if (!this.form.id) return;
    this.api.patch(`agent/knowledge/${this.form.id}`, this.form)
      .subscribe({ next: () => { this.toast.ok('ذخیره شد.'); this.form = null; this.load(1); this.loadStats(); }, error: e => this.toast.error(e) });
  }
}

// ---------------------------------------------------------------- agent page for everyone
@Component({
  selector: 'app-agent-page', imports: [AgentPanel, RouterLink],
  template: `<div class="page-head"><div><h1>ایجنت راهکار</h1><div class="sub">مشکل را بنویسید؛ ایجنت تجربه‌های ثبت‌شده همکاران را جستجو می‌کند و راهکار می‌دهد.</div></div></div>
  <div class="row"><div class="col-lg-9"><app-agent targetType="free" /></div>
  <div class="col-lg-3"><div class="card card-body small text-muted">برای پیشنهاد دقیق‌تر روی یک تسک یا تیکت مشخص، دکمه «پیشنهاد راهکار» را در صفحه همان تسک بزنید. با لایک، دیسلایک و نوشتن راه‌حل واقعی، ایجنت برای همکاران بعدی بهتر می‌شود.
  <a class="mt-2" routerLink="/tasks" [queryParams]="{mine:'inbox'}">کارتابل من</a></div></div></div>`,
})
export class AgentPage {}

// ---------------------------------------------------------------- notifications & profile
@Component({
  selector: 'app-notifications', imports: [FormsModule, RouterLink, Pager, FaPipe],
  template: `<div class="page-head"><div><h1>اعلان‌ها</h1><div class="sub">{{ (data()?.unread ?? 0) | fa }} خوانده‌نشده</div></div>
  <div class="d-flex gap-2 flex-wrap">
    @if (selected.size > 0) {<button class="btn btn-sm btn-danger" [disabled]="deleting" (click)="deleteSelected()"><i class="bi bi-trash ms-1"></i>حذف انتخاب‌شده‌ها ({{ selected.size | fa }})</button>}
    <button class="btn btn-sm btn-outline-primary" (click)="readAll()">علامت همه به‌عنوان خوانده‌شده</button>
  </div></div>
<div class="mb-2"><input class="form-control form-control-sm" style="max-width:340px" [(ngModel)]="q" placeholder="جستجوی زنده در اعلان‌ها…"></div>
<div class="card">
  @if (filteredResults().length > 0) {<div class="card-header d-flex align-items-center gap-2 py-2">
    <input type="checkbox" class="form-check-input m-0" [checked]="allSelected()" (change)="toggleAll()" id="notif-select-all" aria-label="انتخاب همه اعلان‌ها">
    <label for="notif-select-all" class="small mb-0" style="cursor:pointer">انتخاب همه</label>
  </div>}
  <div class="list-group list-group-flush">@for (n of filteredResults(); track n.id) {
  <div class="list-group-item d-flex align-items-center gap-2" [class.fw-bold]="!n.read_at">
    <input type="checkbox" class="form-check-input m-0 flex-shrink-0" [checked]="selected.has(n.id)" (change)="toggle(n.id)" [attr.aria-label]="'انتخاب اعلان: ' + n.text">
    <a class="list-group-item-action d-flex justify-content-between flex-grow-1" [routerLink]="n.link || null" (click)="read(n)"><span>{{ n.text }}</span><small class="text-muted text-nowrap me-3">{{ n.created_at | fa }}</small></a>
    <button class="btn btn-sm btn-outline-danger" type="button" title="حذف از نمای من" aria-label="حذف اعلان از نمای من" (click)="dismiss(n.id)"><i class="bi bi-trash"></i></button>
  </div>}
  @empty {<div class="p-4 text-center text-muted">اعلانی نیست.</div>}</div>
<app-pager [page]="data()?.page" [pages]="data()?.pages" [count]="data()?.count" (go)="load($event)" /></div>`,
})
export class Notifications implements OnInit {
  private api = inject(ApiService); private router = inject(Router); private dialog = inject(DialogService); private toast = inject(ToastService); data = signal<any>(null);
  selected = new Set<number>(); deleting = false; q = '';
  filteredResults() {
    const list = this.data()?.results || [];
    const query = this.q.trim().toLowerCase();
    if (!query) return list;
    return list.filter((n: any) => `${n.text || ''} ${n.link || ''}`.toLowerCase().includes(query));
  }
  private autoSub = inject(AutoRefreshService).ticks$.pipe(takeUntilDestroyed()).subscribe(() => { if (!this.deleting) this.load(this.data()?.page || 1); });
  ngOnInit() { this.load(1); }
  load(p: number) {
    this.api.get('notifications', { page: p }).subscribe({
      next: r => {
        this.data.set(r);
        const ids = new Set((r?.results || []).map((x: any) => x.id));
        for (const id of Array.from(this.selected)) { if (!ids.has(id)) this.selected.delete(id); }
      },
      error: e => this.toast.error(e),
    });
  }
  allSelected() {
    const list = this.filteredResults();
    return list.length > 0 && list.every((n: any) => this.selected.has(n.id));
  }
  toggle(id: number) { if (this.selected.has(id)) this.selected.delete(id); else this.selected.add(id); }
  toggleAll() {
    const list = this.filteredResults();
    if (this.allSelected()) { this.selected.clear(); } else { for (const n of list) this.selected.add(n.id); }
  }
  async deleteSelected() {
    const ids = Array.from(this.selected);
    if (!ids.length) return;
    if (!await this.dialog.confirm(`آیا از حذف ${ids.length} اعلان انتخاب‌شده مطمئن هستید؟`, { title: 'حذف اعلان‌ها', okText: 'حذف' })) return;
    this.deleting = true;
    forkJoin(ids.map(id => this.api.delete(`my-messages/notification/${id}`))).subscribe({
      next: () => {
        this.deleting = false;
        this.selected.clear();
        this.toast.ok(`${ids.length} اعلان حذف شد.`);
        this.load(this.data()?.page || 1);
      },
      error: e => { this.deleting = false; this.toast.error(e); this.load(this.data()?.page || 1); },
    });
  }
  read(n: any) {
    if (!n.read_at) {
      const now = new Date().toISOString();
      this.api.post(`notifications/read?id=${n.id}`, {}).subscribe({
        next: () => {
          this.data.update((cur: any) => cur ? {
            ...cur,
            unread: Math.max(0, Number(cur.unread || 0) - 1),
            results: (cur.results || []).map((item: any) => item.id === n.id ? { ...item, read_at: now } : item),
          } : cur);
        },
        error: e => this.toast.error(e),
      });
    }
  }
  readAll() { this.api.post('notifications/read', {}).subscribe({ next: () => this.load(this.data()?.page || 1), error: e => this.toast.error(e) }); }
  dismiss(id: number) {
    this.api.delete(`my-messages/notification/${id}`).subscribe({
      next: () => { this.toast.ok('اعلان فقط از نمای شما حذف شد.'); this.load(this.data()?.page || 1); },
      error: e => this.toast.error(e),
    });
  }
}

@Component({
  selector: 'app-profile', imports: [FormsModule, FieldError],
  template: `<div class="page-head"><div><h1>پروفایل</h1></div></div>
<div class="row g-4"><div class="col-lg-5"><div class="card"><div class="card-header">مشخصات حساب</div><div class="card-body p-0">
  <ul class="list-group list-group-flush small">
    <li class="list-group-item d-flex justify-content-between align-items-center gap-3 py-2 px-3"><span class="text-muted">نام</span><span class="fw-semibold text-end">{{ u?.name || '—' }}</span></li>
    <li class="list-group-item d-flex justify-content-between align-items-center gap-3 py-2 px-3"><span class="text-muted">نام کاربری</span><span class="mono" dir="ltr">{{ u?.username || '—' }}</span></li>
    <li class="list-group-item d-flex justify-content-between align-items-center gap-3 py-2 px-3"><span class="text-muted">نقش</span><span class="text-end">{{ u?.role_label || '—' }}</span></li>
    <li class="list-group-item d-flex justify-content-between align-items-center gap-3 py-2 px-3"><span class="text-muted">سازمان</span><span class="text-end">{{ u?.org || '—' }}</span></li>
    <li class="list-group-item d-flex justify-content-between align-items-center gap-3 py-2 px-3"><span class="text-muted">واحد</span><span class="text-end">{{ u?.unit || '—' }}</span></li>
    <li class="list-group-item d-flex justify-content-between align-items-center gap-3 py-2 px-3"><span class="text-muted">ایمیل</span><span class="mono" dir="ltr">{{ u?.email || '—' }}</span></li>
  </ul></div></div></div>
  <div class="col-lg-5"><div class="card"><div class="card-header">تغییر رمز عبور</div><div class="card-body">
    <label class="form-label">رمز فعلی</label><input type="password" class="form-control mb-1" autocomplete="current-password" [(ngModel)]="p.old_password"><app-ferr [errors]="errors" name="old_password" />
    <label class="form-label mt-2">رمز جدید</label><input type="password" class="form-control mb-1" autocomplete="new-password" [(ngModel)]="p.new_password1"><app-ferr [errors]="errors" name="new_password1" />
    <div class="small mt-1" [class.text-success]="(p.new_password1 || '').length >= 8" [class.text-muted]="(p.new_password1 || '').length < 8">
      <i class="bi" [class.bi-check-circle-fill]="(p.new_password1 || '').length >= 8" [class.bi-circle]="(p.new_password1 || '').length < 8"></i> حداقل ۸ کاراکتر
    </div>
    <label class="form-label mt-2">تکرار رمز جدید</label><input type="password" class="form-control mb-1" autocomplete="new-password" [(ngModel)]="p.new_password2"><app-ferr [errors]="errors" name="new_password2" />
    @if (p.new_password2 && p.new_password1 !== p.new_password2) {<div class="small text-danger mt-1">رمز جدید و تکرار آن یکسان نیستند.</div>}
    <button class="btn btn-primary mt-3" [disabled]="!canSave()" (click)="save()">تغییر رمز</button></div></div></div>
  <div class="col-lg-10"><div class="card"><div class="card-header d-flex justify-content-between align-items-center">
    <span><i class="bi bi-shield-lock ms-1"></i>تایید دومرحله‌ای (2FA — سازگار با Passwords آیفون و Google Authenticator)</span>
    <span class="badge" [class.bg-success]="totpEnabled()" [class.bg-secondary]="!totpEnabled()">{{ totpEnabled() ? 'فعال' : 'غیرفعال' }}</span>
  </div><div class="card-body">
    @if (!totpEnabled() && !setupData()) {
      <p class="small text-muted mb-3">برای افزایش امنیت حساب، ورود دومرحله‌ای را با اپ Passwords آیفون یا Google Authenticator فعال کنید (کاملاً رایگان و آفلاین).</p>
      <button type="button" class="btn btn-outline-primary btn-sm" [disabled]="totpBusy()" (click)="startTotp()">شروع راه‌اندازی 2FA</button>
    }
    @if (setupData(); as sd) {
      <div class="p-3 rounded small" style="background:var(--surface-2, rgba(13,110,253,.08));border:1px solid var(--border, rgba(13,110,253,.25));color:var(--text, inherit)">
        <div class="mb-2"><b>مرحله ۱:</b> کلید زیر را در اپ <b>Passwords آیفون</b> یا <b>Google Authenticator</b> اضافه کنید:</div>
        <div class="d-flex flex-wrap align-items-center gap-2 mb-2">
          <code class="px-2 py-1 rounded user-select-all" dir="ltr" style="background:var(--surface, #fff);color:var(--text, inherit);border:1px solid var(--border, #dee2e6)">{{ sd.secret }}</code>
          <a class="btn btn-sm btn-outline-primary" [href]="sd.otpauth_url">باز کردن مستقیم در اپ احراز هویت</a>
        </div>
        <div class="mt-2"><b>مرحله ۲:</b> کد ۶ رقمی نمایش‌داده‌شده را وارد کنید و فعال‌سازی را بزنید:</div>
        <div class="d-flex flex-wrap gap-2 mt-2 align-items-center">
          <input class="form-control form-control-sm" dir="ltr" style="max-width:160px" [(ngModel)]="totpCode" placeholder="123456" autocomplete="one-time-code">
          <button type="button" class="btn btn-sm btn-primary" [disabled]="totpBusy() || !totpCode.trim()" (click)="enableTotp()">تأیید و فعال‌سازی</button>
          <button type="button" class="btn btn-sm btn-outline-secondary" (click)="setupData.set(null); totpCode = ''">انصراف</button>
        </div>
      </div>
    }
    @if (recoveryCodes().length) {
      <div class="p-3 rounded small mt-3" style="background:var(--surface-2, rgba(255,193,7,.12));border:1px solid rgba(255,193,7,.45);color:var(--text, inherit)">
        <div class="fw-bold mb-2">کدهای بازیابی یک‌بارمصرف (همین یک بار نمایش داده می‌شوند — در جای امن ذخیره کنید):</div>
        <div class="d-flex flex-wrap gap-2" dir="ltr">
          @for (c of recoveryCodes(); track c) {<code class="px-2 py-1 rounded user-select-all" style="background:var(--surface, #fff);color:var(--text, inherit);border:1px solid var(--border, #dee2e6)">{{ c }}</code>}
        </div>
      </div>
    }
    @if (totpEnabled()) {
      <p class="small text-muted mb-2">تایید دومرحله‌ای روی حساب شما فعال است. برای غیرفعال کردن، کد ۶ رقمی یا یکی از کدهای بازیابی را وارد کنید.</p>
      <div class="d-flex flex-wrap gap-2 align-items-center">
        <input class="form-control form-control-sm" dir="ltr" style="max-width:180px" [(ngModel)]="totpCode" placeholder="کد ۶ رقمی / بازیابی">
        <button type="button" class="btn btn-sm btn-outline-danger" [disabled]="totpBusy() || !totpCode.trim()" (click)="disableTotp()">غیرفعال کردن 2FA</button>
      </div>
    }
  </div></div></div></div>`,
})
export class Profile implements OnInit {
  private api = inject(ApiService); private dialog = inject(DialogService); private toast = inject(ToastService);
  u = inject(AuthService).user(); p: any = { old_password: '', new_password1: '', new_password2: '' }; errors: any = null;
  totpEnabled = signal(false); totpBusy = signal(false); setupData = signal<any>(null); recoveryCodes = signal<string[]>([]); totpCode = '';
  ngOnInit() {
    this.api.get('auth/2fa/status').subscribe({ next: (r: any) => this.totpEnabled.set(!!r.enabled), error: () => {} });
  }
  startTotp() {
    this.totpBusy.set(true);
    this.api.post('auth/2fa/setup', {}).subscribe({
      next: (r: any) => { this.totpBusy.set(false); this.setupData.set(r); this.totpCode = ''; this.recoveryCodes.set([]); },
      error: e => { this.totpBusy.set(false); this.toast.error(e); },
    });
  }
  enableTotp() {
    this.totpBusy.set(true);
    this.api.post('auth/2fa/enable', { code: this.totpCode.trim() }).subscribe({
      next: (r: any) => { this.totpBusy.set(false); this.totpEnabled.set(true); this.setupData.set(null); this.totpCode = ''; this.recoveryCodes.set(r.recovery_codes || []); this.toast.ok(r.detail); },
      error: e => { this.totpBusy.set(false); this.toast.error(e); },
    });
  }
  disableTotp() {
    this.totpBusy.set(true);
    this.api.post('auth/2fa/disable', { code: this.totpCode.trim() }).subscribe({
      next: (r: any) => { this.totpBusy.set(false); this.totpEnabled.set(false); this.totpCode = ''; this.recoveryCodes.set([]); this.toast.ok(r.detail); },
      error: e => { this.totpBusy.set(false); this.toast.error(e); },
    });
  }
  canSave() { return !!(this.p.old_password && (this.p.new_password1 || '').length >= 8 && this.p.new_password1 === this.p.new_password2); }
  save() { this.api.post('auth/password', this.p).subscribe({ next: (r: any) => { this.toast.ok(r.detail); this.p = {}; this.errors = null; }, error: e => { this.errors = e.error?.errors; this.toast.error(e); } }); }
}