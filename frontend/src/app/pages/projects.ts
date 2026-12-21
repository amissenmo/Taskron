import { CdkDrag, CdkDragDrop, CdkDropList, CdkDropListGroup, moveItemInArray, transferArrayItem } from '@angular/cdk/drag-drop';
import { Component, Input, OnInit, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { FormsModule } from '@angular/forms';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { ApiService } from '../core/api.service';
import { AuthService } from '../core/auth.service';
import { AutoRefreshService } from '../core/auto-refresh.service';
import { MetaService } from '../core/meta.service';
import { DialogService } from '../core/dialog.service';
import { ToastService } from '../core/toast.service';
import { JDateInput } from '../shared/jdate-input';
import { FaPipe, MoneyPipe } from '../shared/pipes';
import { Due, ExcelButton, FieldError, Loading, Modal } from '../shared/ui';

@Component({
  selector: 'app-projects', imports: [FormsModule, RouterLink, FaPipe, MoneyPipe, ExcelButton, FieldError, JDateInput, Modal],
  template: `
<div class="page-head"><div><h1>پروژه‌ها</h1><div class="sub">{{ items().length | fa }} پروژه</div></div>
  <div class="d-flex gap-2"><app-excel path="projects" [params]="f" />
  @if (auth.can('projects_manage')) {<button class="btn btn-primary btn-sm" (click)="open()"><i class="bi bi-folder-plus ms-1"></i>پروژه جدید</button>}</div></div>
<div class="filter-box row g-2 align-items-end">
  <div class="col-md-5"><label>جستجو</label><div class="input-group input-group-sm"><input class="form-control" [(ngModel)]="f.q" (keyup.enter)="load()" placeholder="نام، کلید یا شرح"><button type="button" class="btn btn-primary" (click)="load()">اعمال</button></div></div>
  <div class="col-md-3"><label>وضعیت</label><select class="form-select form-select-sm" [(ngModel)]="f.status" (change)="load()"><option value="">همه</option>@for (s of meta.list('project_statuses'); track s.value) {<option [value]="s.value">{{ s.label }}</option>}</select></div>
  <div class="col-md-2"><button class="btn btn-sm btn-outline-primary w-100" (click)="load()">اعمال</button></div>
</div>
<div class="row g-3">
@for (p of items(); track p.id) {
  <div class="col-md-6 col-xl-4"><div class="card h-100"><div class="card-body">
    <div class="d-flex justify-content-between mb-1"><span class="mono text-muted">{{ p.key }}</span><span class="badge bg-light text-secondary">{{ p.methodology === 'scrum' ? 'اسکرام' : 'کانبان' }} · {{ p.status_label }}</span></div>
    <h6 class="fw-bold"><a [routerLink]="auth.can('board') ? ['/projects', p.id, 'board'] : ['/tasks']" [queryParams]="auth.can('board') ? {} : {project: p.id}" class="text-dark">{{ p.name }}</a></h6>
    <div class="small text-muted mb-2">مدیر پروژه: {{ p.manager || '—' }} · مشتری: {{ p.customer || 'داخلی' }}</div>
    @if (p.start_date || p.end_date) {<div class="small text-muted mb-2"><i class="bi bi-calendar3 ms-1"></i>{{ (p.start_date || '—') | fa }} تا {{ (p.end_date || '—') | fa }}</div>}
    <div class="seat-bar mb-1"><div [style.width.%]="p.progress"></div></div>
    <div class="small d-flex justify-content-between text-muted"><span>{{ p.done | fa }} از {{ p.total | fa }} انجام‌شده</span>@if (p.overdue) {<span class="due-over">{{ p.overdue | fa }} معوق</span>}</div>
    @if (auth.can('payments')) {<div class="small text-muted mt-1">دریافتی: {{ p.paid | money }}@if (p.budget) { از {{ p.budget | money }}}</div>}
  </div><div class="card-footer bg-white d-flex gap-2">
    @if (auth.can('board')) {<a class="btn btn-sm btn-primary" [routerLink]="['/projects', p.id, 'board']"><i class="bi bi-kanban ms-1"></i>برد</a>}
    <a class="btn btn-sm btn-light" routerLink="/tasks" [queryParams]="{project: p.id}">تسک‌ها</a>
    @if (auth.can('projects_manage')) {
      <button type="button" class="btn btn-sm btn-light me-auto" (click)="open(p)" title="ویرایش پروژه"><i class="bi bi-gear"></i></button>
      <button type="button" class="btn btn-sm btn-outline-danger" (click)="remove(p)" title="حذف پروژه"><i class="bi bi-trash"></i></button>
    }
  </div></div></div>
} @empty {<div class="col-12"><div class="card card-body text-muted">پروژه‌ای یافت نشد.</div></div>}
</div>
@if (form) {<app-modal [title]="form.id ? 'ویرایش پروژه' : 'پروژه جدید'" (close)="form = null">
<form (ngSubmit)="save()" class="row g-3">
  @if (err) {<div class="col-12"><div class="alert alert-danger py-2 small mb-0">{{ err }}</div></div>}
  <div class="col-md-8"><label class="form-label">نام پروژه</label><input class="form-control" name="name" [(ngModel)]="form.name"><app-ferr [errors]="errors" name="name" /></div>
  <div class="col-md-4"><label class="form-label">کلید</label><input class="form-control" dir="ltr" name="key" [(ngModel)]="form.key" [disabled]="!!form.id" placeholder="CRM"><app-ferr [errors]="errors" name="key" /></div>
  @if (auth.is('super_admin') && !form.id) {<div class="col-md-6"><label class="form-label">سازمان</label><select class="form-select" name="org" [(ngModel)]="form.org_id">@for (o of orgs; track o.id) {<option [ngValue]="o.id">{{ o.name }}</option>}</select><app-ferr [errors]="errors" name="org_id" /></div>}
  <div class="col-md-6"><label class="form-label">مدیر پروژه (اسکرام مستر)</label><select class="form-select" name="mgr" [(ngModel)]="form.manager_id"><option [ngValue]="0">—</option>@for (p of managers; track p.id) {<option [ngValue]="p.id">{{ p.name }}</option>}</select><app-ferr [errors]="errors" name="manager_id" /></div>
  <div class="col-md-6"><label class="form-label">مشتری</label><select class="form-select" name="cus" [(ngModel)]="form.customer_id"><option [ngValue]="0">پروژه داخلی</option>@for (p of customers; track p.id) {<option [ngValue]="p.id">{{ p.name }}</option>}</select><app-ferr [errors]="errors" name="customer_id" /></div>
  <div class="col-md-3 col-6"><label class="form-label">متدولوژی</label><select class="form-select" name="m" [(ngModel)]="form.methodology"><option value="scrum">اسکرام</option><option value="kanban">کانبان</option></select></div>
  <div class="col-md-3 col-6"><label class="form-label">وضعیت</label><select class="form-select" name="st" [(ngModel)]="form.status">@for (s of meta.list('project_statuses'); track s.value) {<option [value]="s.value">{{ s.label }}</option>}</select></div>
  <div class="col-md-6"><label class="form-label">بودجه قرارداد (ریال)</label><input type="number" class="form-control" name="b" [(ngModel)]="form.budget"></div>
  <div class="col-md-6"><label class="form-label">آدرس مخزن کد</label><input class="form-control" dir="ltr" name="repo" [(ngModel)]="form.repo_url"></div>
  <div class="col-md-3 col-6"><label class="form-label">شروع</label><app-jdate name="sd" [(ngModel)]="form.start_date" /></div>
  <div class="col-md-3 col-6"><label class="form-label">پایان</label><app-jdate name="ed" [(ngModel)]="form.end_date" /></div>
  <div class="col-12"><label class="form-label">شرح</label><textarea class="form-control" rows="3" name="d" [(ngModel)]="form.description"></textarea></div>
  <div class="col-12"><button class="btn btn-primary">ذخیره</button></div>
</form></app-modal>}`,
})
export class Projects implements OnInit {
  private api = inject(ApiService); private toast = inject(ToastService); private dialog = inject(DialogService);
  auth = inject(AuthService); meta = inject(MetaService);
  items = signal<any[]>([]); f: any = { q: '', status: '' };
  form: any = null; errors: any = null; err = ''; managers: any[] = []; customers: any[] = []; orgs: any[] = [];
  private autoSub = inject(AutoRefreshService).ticks$.pipe(takeUntilDestroyed()).subscribe(() => {
    if (this.form) return;
    this.api.get('projects', this.f).subscribe({ next: r => this.items.set(r), error: () => {} });
  });
  ngOnInit() { this.meta.load(); this.load(); }
  load() { this.api.get('projects', this.f).subscribe({ next: r => this.items.set(r), error: e => this.toast.error(e) }); }
  open(p?: any) {
    this.errors = null; this.err = '';
    this.api.get('people', { role: ['project_manager', 'supervisor', 'org_manager'] }).subscribe(x => this.managers = x);
    this.api.get('people', { role: 'customer' }).subscribe(x => this.customers = x);
    if (this.auth.is('super_admin')) this.api.get('orgs').subscribe(x => this.orgs = x);
    this.form = p ? { ...p, manager_id: p.manager_id || 0, customer_id: p.customer_id || 0, start_date: p.start_date || '', end_date: p.end_date || '' }
      : { name: '', key: '', methodology: 'scrum', status: 'active', manager_id: this.auth.is('project_manager') ? this.auth.user()!.id : 0, customer_id: 0, budget: 0, repo_url: '', start_date: '', end_date: '', description: '', org_id: this.auth.user()?.org_id };
  }
  save() {
    const req = this.form.id ? this.api.patch(`projects/${this.form.id}`, this.form) : this.api.post('projects', this.form);
    req.subscribe({ next: () => { this.toast.ok('پروژه ذخیره شد.'); this.form = null; this.load(); },
      error: e => { this.errors = e.error?.errors; this.err = e.error?.detail || 'ذخیره انجام نشد.'; } });
  }
  async remove(p: any) {
    const typed = await this.dialog.prompt(`برای تأیید حذف پروژه، نام «${p.name}» را دقیقاً وارد کنید:`, {
      title: 'تأیید حذف پروژه',
      expected: String(p.name),
      placeholder: p.name,
    });
    if (typed === null || typed.trim() !== String(p.name).trim()) {
      return;
    }
    this.api.delete(`projects/${p.id}`).subscribe({
      next: () => { this.toast.ok('پروژه حذف شد.'); this.load(); },
      error: e => this.toast.error(e),
    });
  }
}

@Component({
  selector: 'app-board', imports: [CdkDropListGroup, CdkDropList, CdkDrag, RouterLink, FormsModule, FaPipe, Due, Loading],
  template: `
@if (data(); as d) {
<div class="page-head"><div><div class="small text-muted"><a routerLink="/projects">پروژه‌ها</a></div><h1><span class="mono text-muted ms-2">{{ d.project.key }}</span>{{ d.project.name }}</h1>
  <div class="sub">مدیر پروژه: {{ d.project.manager || '—' }} · پیشرفت {{ d.project.progress | fa }}٪</div></div>
  <div class="d-flex gap-2">@if (auth.can('tasks_create')) {<a class="btn btn-primary btn-sm" routerLink="/tasks/new" [queryParams]="{project: d.project.id}"><i class="bi bi-plus-lg ms-1"></i>تسک جدید</a>}
  <a class="btn btn-light btn-sm" routerLink="/tasks" [queryParams]="{project: d.project.id}">نمای فهرستی</a></div></div>
<div class="filter-box row g-2 align-items-end">
  <div class="col-md-4"><label>جستجو در برد</label><div class="input-group input-group-sm"><input class="form-control" [(ngModel)]="f.q" (keyup.enter)="load()"><button type="button" class="btn btn-primary" (click)="load()">اعمال</button></div></div>
  <div class="col-md-3"><label>مسئول</label><select class="form-select form-select-sm" [(ngModel)]="f.assignee" (change)="load()"><option value="">همه</option>@for (m of d.members; track m.id) {<option [value]="m.id">{{ m.name }}</option>}</select></div>
  <div class="col-md-3"><label>اولویت</label><select class="form-select form-select-sm" [(ngModel)]="f.priority" (change)="load()"><option value="">همه</option>@for (p of meta.list('priorities'); track p.value) {<option [value]="p.value">{{ p.label }}</option>}</select></div>
</div>
@if (!d.can_manage) {<div class="alert alert-light border small py-2"><i class="bi bi-info-circle ms-1"></i> فقط کارت‌های خودتان را در مسیرهای مجاز جابه‌جا می‌کنید؛ بستن تسک با مدیر است.</div>}
<div class="board" cdkDropListGroup>
  @for (c of d.columns; track c.value) {
  <div class="col">
    <div class="col-h"><span>{{ c.label }}</span><span class="cnt">{{ c.tasks.length | fa }}</span></div>
    <div class="col-b" cdkDropList [id]="c.value" [cdkDropListData]="c" (cdkDropListDropped)="drop($event)" [cdkDropListEnterPredicate]="canEnter">
      @for (t of c.tasks; track t.id) {
      <div class="kcard" [class.clickable-block]="t.can_open" cdkDrag [cdkDragData]="t" [cdkDragDisabled]="!canDrag(t)" [class.locked]="!canDrag(t)"
           (cdkDragStarted)="dragging = true" (cdkDragEnded)="dragEnded()"
           [routerLink]="t.can_open ? ['/tasks', t.key] : null" [attr.title]="t.can_open ? 'باز کردن ' + t.key : t.key + ' (فقط مشاهده در برد)'">
        <div class="d-flex justify-content-between"><span class="mono small">{{ t.key }}</span><span class="small pr-{{ t.priority }}">{{ t.priority_label }}</span></div>
        <div class="t text-dark">{{ t.title }}</div>
        @if (t.subtask_count) {<div class="small text-muted mb-1"><i class="bi bi-diagram-2"></i> {{ t.subtask_done | fa }}/{{ t.subtask_count | fa }}</div>}
        <div class="m"><span>@if (t.assignee) {<span class="avatar ms-1">{{ t.assignee.slice(0,1) }}</span>{{ t.assignee }}} @else {<span class="text-warning">بدون مسئول</span>}</span><span class="ms-auto"><app-due [t]="t" /></span></div>
      </div>}
    </div>
  </div>}
</div>
} @else {<app-loading />}`,
})
export class Board implements OnInit {
  @Input() id!: string;
  private api = inject(ApiService); private toast = inject(ToastService); private dialog = inject(DialogService); private route = inject(ActivatedRoute);
  auth = inject(AuthService); meta = inject(MetaService);
  data = signal<any>(null); f: any = { q: '', assignee: '', priority: '' };
  dragging = false; private droppedAt = 0;
  private autoSub = inject(AutoRefreshService).ticks$.pipe(takeUntilDestroyed()).subscribe(() => {
    if (this.dragging || Date.now() - this.droppedAt < 4000) return;
    this.load(true);
  });
  ngOnInit() { this.meta.load(); this.load(); }
  load(silent = false) {
    const projectId = this.id || this.route.snapshot.paramMap.get('id') || '';
    if (!projectId) return;
    this.api.get(`projects/${projectId}/board`, this.f).subscribe({ next: r => this.data.set(r), error: e => { if (!silent) this.toast.error(e); } });
  }
  dragEnded() { this.dragging = false; this.droppedAt = Date.now(); }
  canDrag = (t: any) => this.data()?.can_manage || t.assignee_id === this.data()?.me;
  canEnter = (drag: CdkDrag<any>, drop: CdkDropList<any>) => {
    if (this.data()?.can_manage) return true;
    const t = drag.data, to = drop.data.value;
    return to === t.status || (this.meta.meta()?.worker_moves[t.status] || []).includes(to);
  };
  drop(e: CdkDragDrop<any>) {
    const from = e.previousContainer.data, to = e.container.data, t = e.item.data;
    if (from === to) { if (!this.data().can_manage) return; moveItemInArray(to.tasks, e.previousIndex, e.currentIndex); }
    else transferArrayItem(from.tasks, to.tasks, e.previousIndex, e.currentIndex);
    const old = t.status; t.status = to.value;
    this.droppedAt = Date.now();
    this.api.post(`tasks/${t.key}/status`, { status: to.value, order: to.tasks.map((x: any) => x.key) }).subscribe({
      next: () => { if (old !== to.value) this.toast.ok(`${t.key} به «${to.label}» منتقل شد.`); this.droppedAt = Date.now(); this.load(); },
      error: err => { t.status = old; this.toast.error(err); this.droppedAt = Date.now(); this.load(); },
    });
  }
}