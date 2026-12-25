import { Component, ElementRef, Input, OnInit, ViewChild, computed, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { HttpClient } from '@angular/common/http';
import { FormsModule } from '@angular/forms';
import { ActivatedRoute, Router, RouterLink } from '@angular/router';
import { ApiService } from '../core/api.service';
import { AuthService } from '../core/auth.service';
import { AutoRefreshService } from '../core/auto-refresh.service';
import { MetaService } from '../core/meta.service';
import { DialogService } from '../core/dialog.service';
import { ToastService } from '../core/toast.service';
import { AgentPanel } from '../shared/agent-panel';
import { JDateInput } from '../shared/jdate-input';
import { FaPipe } from '../shared/pipes';
import { Badge, Due, ExcelButton, FieldError, Loading, Modal, Pager, Stars, TaskTable } from '../shared/ui';

// ---------------------------------------------------------------- list / advanced search
@Component({
  selector: 'app-task-list', imports: [FormsModule, RouterLink, TaskTable, ExcelButton, Pager, JDateInput, FaPipe],
  template: `
<div class="page-head"><div><h1>{{ title() }}</h1><div class="sub">{{ (data()?.count ?? 0) | fa }} تسک مطابق فیلترها</div></div>
  <div class="d-flex gap-2"><app-excel path="tasks" [params]="params()" />
  @if (auth.can('tasks_create')) {<a class="btn btn-primary btn-sm" [routerLink]="['/tasks/new']" [queryParams]="f.inbox_for ? { assignee: f.inbox_for } : {}"><i class="bi bi-plus-lg ms-1"></i>تعریف تسک</a>}</div></div>
@if (f.inbox_for && auth.is('super_admin')) {<div class="alert alert-warning d-flex align-items-center justify-content-between gap-3 flex-wrap">
  <div><i class="bi bi-inbox ms-1"></i><b>کارتابل {{ inboxUser()?.name || ('کاربر #' + f.inbox_for) }}</b> · شما به‌عنوان مدیر ارشد وارد کارتابل این کارمند شده‌اید. هر تغییری که ثبت کنید در لاگ با نام شما ثبت می‌شود.</div>
  <div class="d-flex gap-2">
    <a class="btn btn-sm btn-light" routerLink="/admin/users"><i class="bi bi-people ms-1"></i>بازگشت به کاربران</a>
    <a class="btn btn-sm btn-outline-secondary" routerLink="/tasks" [queryParams]="{ mine: 'inbox' }"><i class="bi bi-box-arrow-right ms-1"></i>کارتابل خودم</a>
  </div>
</div>}
<div class="filter-box">
  <div class="row g-2 align-items-end">
    <div class="col-lg-4"><label>جستجو (کلید، عنوان، موضوع، شرح)</label><input class="form-control form-control-sm" [(ngModel)]="f.q" (ngModelChange)="apply()" (keyup.enter)="apply()" placeholder="مثلاً: پرداخت درگاه"></div>
    <div class="col-lg-2 col-6"><label>وضعیت</label><select class="form-select form-select-sm" [(ngModel)]="f.status"><option value="">همه</option>@for (s of meta.list('task_statuses'); track s.value) {<option [value]="s.value">{{ s.label }}</option>}</select></div>
    <div class="col-lg-2 col-6"><label>اولویت</label><select class="form-select form-select-sm" [(ngModel)]="f.priority"><option value="">همه</option>@for (s of meta.list('priorities'); track s.value) {<option [value]="s.value">{{ s.label }}</option>}</select></div>
    <div class="col-lg-2 col-6"><label>نوع</label><select class="form-select form-select-sm" [(ngModel)]="f.type"><option value="">همه</option>@for (s of meta.list('task_types'); track s.value) {<option [value]="s.value">{{ s.label }}</option>}</select></div>
    <div class="col-lg-2 col-6"><label>وضعیت زمانی</label><select class="form-select form-select-sm" [(ngModel)]="f.state"><option value="">همه</option><option value="open">باز</option><option value="overdue">معوق</option><option value="soon">ددلاین ۳ روز آینده</option><option value="unassigned">بدون مسئول</option></select></div>
  </div>
  @if (more) {<div class="row g-2 align-items-end mt-1">
    <div class="col-lg-3 col-6"><label>پروژه</label><select class="form-select form-select-sm" [(ngModel)]="f.project"><option value="">همه</option>@for (p of projects(); track p.id) {<option [value]="p.id">{{ p.name }}</option>}</select></div>
    @if (auth.can('tasks_manage')) {<div class="col-lg-3 col-6"><label>مسئول</label><select class="form-select form-select-sm" [(ngModel)]="f.assignee"><option value="">همه</option>@for (p of people(); track p.id) {<option [value]="p.id">{{ p.name }}</option>}</select></div>}
    <div class="col-lg-2 col-6"><label>موضوع</label><input class="form-control form-control-sm" [(ngModel)]="f.category" list="cats"><datalist id="cats">@for (c of cats(); track c.name) {<option [value]="c.name"></option>}</datalist></div>
    <div class="col-lg-2 col-6"><label>سطح</label><select class="form-select form-select-sm" [(ngModel)]="f.level"><option value="">همه</option><option value="top">فقط تسک اصلی</option><option value="sub">فقط زیرتسک</option></select></div>
    <div class="col-lg-2 col-6"><label>مرتب‌سازی</label><select class="form-select form-select-sm" [(ngModel)]="f.sort"><option value="">جدیدترین</option><option value="due">ددلاین</option><option value="priority">اولویت</option><option value="updated">آخرین تغییر</option></select></div>
    <div class="col-lg-3 col-6"><label>ایجاد از</label><app-jdate [small]="true" [(ngModel)]="f.from" /></div>
    <div class="col-lg-3 col-6"><label>ایجاد تا</label><app-jdate [small]="true" [(ngModel)]="f.to" /></div>
    <div class="col-lg-3 col-6"><label>ددلاین از</label><app-jdate [small]="true" [(ngModel)]="f.due_from" /></div>
    <div class="col-lg-3 col-6"><label>ددلاین تا</label><app-jdate [small]="true" [(ngModel)]="f.due_to" /></div>
  </div>}
  <div class="d-flex gap-2 mt-2">
    <button class="btn btn-sm btn-primary" (click)="apply()"><i class="bi bi-funnel ms-1"></i>اعمال</button>
    <button class="btn btn-sm btn-light" (click)="reset()">پاک کردن</button>
    <button class="btn btn-sm btn-link" (click)="more = !more">{{ more ? 'فیلترهای کمتر' : 'فیلترهای بیشتر' }}</button>
    <div class="btn-group btn-group-sm me-auto">
      <button class="btn" [class.btn-secondary]="f.mine === 'inbox' && !f.inbox_for" [class.btn-outline-secondary]="f.mine !== 'inbox' || !!f.inbox_for" (click)="f.mine = f.mine === 'inbox' ? '' : 'inbox'; f.inbox_for = ''; apply()">کارتابل من</button>
      <button class="btn" [class.btn-secondary]="f.mine === 'created'" [class.btn-outline-secondary]="f.mine !== 'created'" (click)="f.mine = f.mine === 'created' ? '' : 'created'; f.inbox_for = ''; apply()">ثبت‌شده توسط من</button>
    </div>
  </div>
</div>
<div class="card">
  <app-task-table [tasks]="data()?.results || []" [cols]="['project', 'assignee', 'holder']" empty="تسکی با این فیلترها پیدا نشد."
    [purgeable]="auth.is('super_admin')" (purge)="purge($event)" />
  <app-pager [page]="data()?.page" [pages]="data()?.pages" [count]="data()?.count" (go)="go($event)" />
</div>`,
})
export class TaskList implements OnInit {
  private api = inject(ApiService); private route = inject(ActivatedRoute); private router = inject(Router); private dialog = inject(DialogService); private toast = inject(ToastService);
  auth = inject(AuthService); meta = inject(MetaService);
  data = signal<any>(null); projects = signal<any[]>([]); people = signal<any[]>([]); cats = signal<any[]>([]);
  inboxUser = signal<any>(null);
  keys = ['q', 'status', 'priority', 'type', 'state', 'project', 'assignee', 'category', 'level', 'sort', 'from', 'to', 'due_from', 'due_to', 'mine', 'holder', 'unit', 'inbox_for'];
  f: any = {}; page = 1; more = false;
  params = signal<any>({});
  title = () => this.f.inbox_for && this.auth.is('super_admin') ? `کارتابل ${this.inboxUser()?.name || 'کارمند'}` : this.f.mine === 'inbox' ? 'کارتابل تسک‌های من' : 'جستجوی پیشرفته تسک‌ها';
  private autoSub = inject(AutoRefreshService).ticks$.pipe(takeUntilDestroyed()).subscribe(() => this.load());

  ngOnInit() {
    this.meta.load();
    this.api.get('projects').subscribe(p => this.projects.set(p));
    if (this.auth.can('tasks_manage')) this.api.get('people', { role: ['developer', 'support', 'supervisor', 'project_manager'] }).subscribe(p => this.people.set(p));
    this.api.get('tasks/categories').subscribe(c => this.cats.set(c));
    this.route.queryParamMap.subscribe(qp => {
      this.f = {}; this.keys.forEach(k => (this.f[k] = qp.get(k) || ''));
      this.page = +(qp.get('page') || 1);
      this.more = ['project', 'assignee', 'category', 'level', 'from', 'to', 'due_from', 'due_to', 'inbox_for'].some(k => this.f[k]);
      this.inboxUser.set(null);
      if (this.f.inbox_for && this.auth.is('super_admin')) {
        const id = this.f.inbox_for;
        const cur = this.auth.activeInbox();
        if (!cur || String(cur.id) !== String(id)) this.auth.setInbox(+id, '');
        this.api.get(`users/${id}`).subscribe({ next: u => { if (this.f.inbox_for === id) { this.inboxUser.set(u); this.auth.setInbox(u.id, u.name); } }, error: () => {} });
      } else if (!this.f.inbox_for) {
        this.auth.clearInbox();
      }
      this.load();
    });
  }
  load() {
    const p: any = {}; this.keys.forEach(k => this.f[k] && (p[k] = this.f[k]));
    this.params.set(p);
    this.api.get('tasks', { ...p, page: this.page }).subscribe({ next: r => this.data.set(r), error: e => this.toast.error(e) });
  }
  apply() { const p: any = {}; this.keys.forEach(k => this.f[k] && (p[k] = this.f[k])); this.router.navigate(['/tasks'], { queryParams: p }); }
  reset() { this.router.navigate(['/tasks']); }
  go(n: number) { this.router.navigate(['/tasks'], { queryParams: { ...this.params(), page: n } }); }
  /** super-admin only: erase a task, its subtasks and every uploaded file */
  async purge(t: any) {
    if (!await this.dialog.confirm(`تسک «${t.title}» با همه زیرتسک‌ها و فایل‌های پیوستش برای همیشه حذف شود؟ این کار برگشت‌پذیر نیست.`, { title: 'تخلیهٔ تسک', okText: 'حذف دائمی' })) return;
    this.api.delete(`tasks/${t.key}`).subscribe({
      next: (r: any) => { this.toast.ok(r?.detail || 'تسک تخلیه شد.'); this.load(); },
      error: e => this.toast.error(e, 'تخلیه تسک انجام نشد.'),
    });
  }
}

// ---------------------------------------------------------------- create / edit / subtask
@Component({
  selector: 'app-task-form', imports: [FormsModule, RouterLink, JDateInput, FieldError, Stars, FaPipe],
  template: `
<div class="page-head"><div><h1>{{ heading }}</h1>
  @if (parentKey) {<div class="sub">زیرتسکِ <a [routerLink]="['/tasks', parentKey]" class="mono">{{ parentKey }}</a></div>}
  @if (auth.is('customer') && !parentKey && !key) {<div class="sub">درخواست شما برای ناظر سازمان ارسال می‌شود تا به بخش مربوط ارجاع شود.</div>}</div></div>
<div class="card" style="max-width:900px"><div class="card-body">
<form (ngSubmit)="save()" class="row g-3">
  @if (err) {<div class="col-12"><div class="alert alert-danger py-2 small mb-0">{{ err }}</div></div>}
  @if (draftRestored) {<div class="col-12"><div class="alert alert-info py-2 small mb-0 d-flex justify-content-between align-items-center gap-2"><span>پیش‌نویس ذخیره‌شدهٔ قبلی بازیابی شد.</span><button type="button" class="btn btn-sm btn-outline-info py-0" (click)="clearDraft()">پاک کردن پیش‌نویس</button></div></div>}
  <div class="col-12"><label class="form-label">عنوان</label><input class="form-control" name="title" [(ngModel)]="m.title" (ngModelChange)="saveDraft()" [disabled]="key && !canEdit"><app-ferr [errors]="errors" name="title" /></div>
    @if (!parentKey && !key) {<div class="col-md-6"><label class="form-label">پروژه <span class="text-danger">*</span></label>
    <select class="form-select" name="project" [(ngModel)]="m.project_id" [class.is-invalid]="errors?.project_id"><option [ngValue]="0">انتخاب پروژه...</option>@for (p of activeProjects; track p.id) {<option [ngValue]="p.id">{{ p.name }}</option>}</select><app-ferr [errors]="errors" name="project_id" /></div>}
  @if (key && !parentKey && auth.can('tasks_manage')) {<div class="col-md-6"><label class="form-label">پروژه</label>
    <select class="form-select" name="project" [(ngModel)]="m.project_id"><option [ngValue]="0">بدون پروژه</option>@for (p of taskProjects; track p.id) {<option [ngValue]="p.id">{{ p.name }}</option>}</select><app-ferr [errors]="errors" name="project_id" /></div>}
  <div class="col-md-3 col-6"><label class="form-label">نوع</label><select class="form-select" name="type" [(ngModel)]="m.type" [disabled]="key && !canEdit">@for (s of meta.list('task_types'); track s.value) {<option [value]="s.value">{{ s.label }}</option>}</select></div>
  <div class="col-md-3 col-6"><label class="form-label">اولویت</label><select class="form-select" name="priority" [(ngModel)]="m.priority" [disabled]="key && !canEdit">@for (s of meta.list('priorities'); track s.value) {<option [value]="s.value">{{ s.label }}</option>}</select></div>
  @if (key && auth.can('tasks_manage')) {<div class="col-md-3 col-6"><label class="form-label">وضعیت</label><select class="form-select" name="status" [(ngModel)]="m.status"><option value="">بدون تغییر</option>@for (s of meta.list('task_statuses'); track s.value) {<option [value]="s.value">{{ s.label }}</option>}</select></div>}
  @if (!key || auth.can('tasks_manage')) {<div class="col-md-3 col-6"><label class="form-label">امتیاز تسک (ستاره طلایی)</label>
    <app-stars [value]="m.rating || 0" [editable]="true" (pick)="m.rating = $event" />
    @if (m.rating) {<button type="button" class="btn btn-sm btn-link p-0 small" (click)="m.rating = 0">پاک کردن امتیاز</button>}
  </div>}
  <div class="col-md-4"><label class="form-label">موضوع (برای جستجو و ایجنت)</label><input class="form-control" name="category" [(ngModel)]="m.category" list="cats2" placeholder="مثلاً: پرداخت، ورود، گزارش" [disabled]="key && !canEdit">
    <datalist id="cats2">@for (c of cats; track c.name) {<option [value]="c.name"></option>}</datalist></div>
  @if (!auth.is('customer')) {
    <div class="col-md-4"><label class="form-label">ددلاین</label><app-jdate name="due" [(ngModel)]="m.due_date" [disabled]="key && !canEdit" /><app-ferr [errors]="errors" name="due_date" /></div>
    <div class="col-md-4"><label class="form-label">تخمین (ساعت)</label><input type="number" min="0" step="0.5" class="form-control" name="est" [(ngModel)]="m.estimate_hours" [disabled]="key && !canEdit"></div>
    @if (key && auth.can('tasks_manage')) {<div class="col-md-4"><label class="form-label">زمان صرف‌شده (ساعت)</label><input type="number" min="0" step="0.5" class="form-control" name="spent" [(ngModel)]="m.spent_hours"></div>}
  }
  @if (auth.can('tasks_manage') && (people.length)) {<div class="col-md-6"><label class="form-label">مسئول انجام</label>
    <select class="form-select" name="assignee" [(ngModel)]="m.assignee_id"><option [ngValue]="0">— بعداً ارجاع می‌شود —</option>@for (p of taskPeople; track p.id) {<option [ngValue]="p.id">{{ p.name }} · {{ p.role_label }}</option>}</select><app-ferr [errors]="errors" name="assignee_id" /></div>}
  @if (!key && !auth.can('tasks_manage') && !parentKey && referTargets.length) {<div class="col-md-6"><label class="form-label">ارجاع به</label>
    <select class="form-select" name="refer" [(ngModel)]="m.refer_to_id"><option [ngValue]="0">ناظر پیش‌فرض سازمان</option>@for (p of referTargets; track p.id) {<option [ngValue]="p.id">{{ p.name }} · {{ p.role_label }}</option>}</select></div>}
  <div class="col-12"><label class="form-label">شرح</label><textarea class="form-control" rows="6" name="desc" [(ngModel)]="m.description" (ngModelChange)="saveDraft()" [disabled]="key && !canEdit" placeholder="شرح کامل، مراحل بازتولید خطا، انتظار…"></textarea></div>
    @if (key && auth.can('tasks_manage')) {
      <div class="col-12">
        <label class="form-label">زیرتسک‌های مرتبط</label>
        @for (s of existingSubtasks; track s.id) {
          <details open class="border rounded-3 mb-2">
            <summary class="p-2 fw-semibold"><span class="mono">{{ s.key }}</span> · {{ s.title }}</summary>
            <div class="row g-2 p-3">
              <div class="col-12"><label class="form-label small">عنوان</label><input class="form-control form-control-sm" [name]="'sub-title-' + s.id" [(ngModel)]="s.title"></div>
              <div class="col-12"><label class="form-label small">شرح</label><textarea class="form-control form-control-sm" rows="3" [name]="'sub-desc-' + s.id" [(ngModel)]="s.description"></textarea></div>
            </div>
          </details>
        } @empty {<div class="small text-muted">برای این تسک زیرتسکی ثبت نشده است.</div>}
      </div>
    }
  @if (!key && !parentKey) {
  <div class="col-12">
    <div class="d-flex justify-content-between align-items-center mb-2">
      <label class="form-label mb-0">زیرتسک‌ها <span class="text-muted small">(اختیاری — هر تعداد که لازم است)</span></label>
      <button class="btn btn-sm btn-outline-primary" type="button" (click)="addSub()"><i class="bi bi-plus-lg ms-1"></i>افزودن زیرتسک</button>
    </div>
    @for (s of m.subtasks; track $index) {
      <div class="border rounded p-2 mb-2">
        <div class="input-group input-group-sm">
          <span class="input-group-text">{{ $index + 1 | fa }}</span>
          <input class="form-control" [name]="'sub' + $index" [(ngModel)]="m.subtasks[$index]" placeholder="عنوان زیرتسک، مثلاً: طراحی فرم ورود">
          <button class="btn btn-outline-danger" type="button" (click)="removeSub($index)" title="حذف"><i class="bi bi-x-lg"></i></button>
        </div>
        <textarea class="form-control form-control-sm mt-2" rows="2" [name]="'subdesc' + $index" [(ngModel)]="subDescs[$index]"
          placeholder="توضیحات زیرتسک — این توضیح در صفحه خودِ زیرتسک هم دیده می‌شود"></textarea>
      </div>
    } @empty {
      <div class="small text-muted">می‌توانید کار را به چند زیرتسک بشکنید؛ همه نقش‌ها امکان تعریف زیرتسک دارند.</div>
    }
  </div>}
  <div class="col-12 d-flex gap-2"><button class="btn btn-primary" [disabled]="busy || (key && (loadingTask || taskLoadFailed))">{{ key ? 'ذخیره تغییرات' : (auth.is('customer') ? 'ثبت و ارسال به ناظر' : 'ثبت تسک') }}</button>
    <button type="button" class="btn btn-light" (click)="cancel()">انصراف</button></div>
</form></div></div>`,
})
export class TaskForm implements OnInit {
  @Input() key = '';
  private api = inject(ApiService); private route = inject(ActivatedRoute); private router = inject(Router); private dialog = inject(DialogService); private toast = inject(ToastService);
  auth = inject(AuthService); meta = inject(MetaService);
  m: any = { title: '', type: 'task', priority: 'medium', rating: 0, category: '', project_id: 0, assignee_id: 0, refer_to_id: 0, due_date: '', estimate_hours: null, spent_hours: 0, resolution: '', description: '', ticket_id: 0, subtasks: [''] };
  projects: any[] = []; people: any[] = []; cats: any[] = []; referTargets: any[] = [];
  existingSubtasks: any[] = [];
  parentKey = ''; errors: any = null; err = ''; busy = false; loadingTask = false; taskLoadFailed = false; canEdit = true; heading = 'تعریف تسک';
  draftRestored = false;
  private readonly draftKey = 'crm.task_form.draft';
  saveDraft() {
    if (this.key || this.parentKey) return;
    try {
      if (!this.m.title?.trim() && !this.m.description?.trim()) { localStorage.removeItem(this.draftKey); return; }
      localStorage.setItem(this.draftKey, JSON.stringify({ title: this.m.title || '', description: this.m.description || '', category: this.m.category || '', priority: this.m.priority || 'medium', type: this.m.type || 'task' }));
    } catch {}
  }
  clearDraft() {
    try { localStorage.removeItem(this.draftKey); } catch {}
    this.draftRestored = false;
    this.m.title = ''; this.m.description = '';
  }
  get taskPeople() {
    const orgID = Number(this.m?.org_id || 0);
    return this.people.filter(p => !orgID || Number(p.org_id) === orgID);
  }
  get activeProjects() { return this.projects.filter(p => p.status === 'active'); }
  get taskProjects() {
    const orgID = Number(this.m?.org_id || 0), selectedID = Number(this.m?.project_id || 0);
    return this.projects.filter(p => (!orgID || Number(p.org_id) === orgID) && (p.status === 'active' || Number(p.id) === selectedID));
  }

  subDescs: string[] = [];
  addSub() { if (this.m.subtasks.length < 30) { this.m.subtasks.push(''); this.subDescs.push(''); } }
  removeSub(i: number) { this.m.subtasks.splice(i, 1); this.subDescs.splice(i, 1); if (!this.m.subtasks.length) { this.m.subtasks.push(''); this.subDescs.push(''); } }

  ngOnInit() {
    this.meta.load();
    const qp = this.route.snapshot.queryParamMap;
    this.parentKey = qp.get('parent') || '';
    this.m.project_id = +(qp.get('project') || 0);
    this.m.ticket_id = +(qp.get('ticket') || 0);
    if (!this.key) this.m.assignee_id = +(qp.get('assignee') || 0);
    if (qp.get('title')) this.m.title = qp.get('title');
    if (qp.get('category')) this.m.category = qp.get('category');
    if (!this.key && !this.parentKey) {
      try {
        const raw = localStorage.getItem(this.draftKey);
        if (raw) {
          const d = JSON.parse(raw);
          if (!this.m.title && d.title) { this.m.title = d.title; this.draftRestored = true; }
          if (!this.m.description && d.description) { this.m.description = d.description; this.draftRestored = true; }
          if (!this.m.category && d.category) this.m.category = d.category;
        }
      } catch {}
    }
    this.heading = this.key ? 'ویرایش تسک ' + this.key : this.parentKey ? 'افزودن زیرتسک' : this.auth.is('customer') ? 'ثبت درخواست / تسک برای سازمان' : 'تعریف تسک';
    this.api.get('projects').subscribe(p => this.projects = p || []);
    this.api.get('tasks/categories').subscribe(c => this.cats = c);
    if (this.auth.can('tasks_manage')) this.api.get('people', { role: ['developer', 'support', 'supervisor', 'project_manager'] }).subscribe(p => this.people = p);
    if (this.auth.is('customer')) this.api.get('people', { role: 'supervisor' }).subscribe(p => this.referTargets = p);
    if (this.auth.is('support')) this.api.get('people', { role: ['supervisor', 'project_manager'] }).subscribe(p => this.referTargets = p);
    if (this.key) {
      const pre = this.route.snapshot.data?.['taskData'];
      if (pre?.task) {
        this.applyTask(pre);
      } else if (pre?.__error) {
        this.err = pre.__error.error?.detail || 'بارگذاری مشخصات تسک انجام نشد.';
        this.taskLoadFailed = true;
      } else {
        this.loadingTask = true;
        this.api.get(`tasks/${this.key}`).subscribe({
          next: (d: any) => this.applyTask(d),
          error: e => {
            this.err = e.error?.detail || 'بارگذاری مشخصات تسک انجام نشد.';
            this.loadingTask = false;
            this.taskLoadFailed = true;
          },
        });
      }
    }
    if (this.parentKey && !this.key) this.api.get(`tasks/${this.parentKey}`).subscribe((d: any) => {
      const t = d.task;
      this.m.type = t.type || 'task';
      this.m.priority = t.priority || 'medium';
      this.m.category = t.category || '';
    });
  }
  applyTask(d: any) {
    this.taskLoadFailed = false;
    const t = d.task; this.canEdit = d.actions.edit;
    this.parentKey = t.parent?.key || this.parentKey;
    this.m = { ...this.m, title: t.title, type: t.type, priority: t.priority, status: t.status, rating: t.rating || 0, category: t.category, project_id: t.project_id || 0, due_date: t.due_date || '', estimate_hours: t.estimate_hours,
      spent_hours: t.spent_hours ?? 0, resolution: t.resolution || '', description: t.description, assignee_id: t.assignee_id || 0, org_id: t.org_id };
    this.existingSubtasks = (d.subtasks || []).map((s: any) => ({
      id: s.id, key: s.key, title: s.title, description: s.description || s.sub_description || '',
    }));
    this.loadingTask = false;
  }
  cancel() {
    if (window.history.length > 1) { window.history.back(); return; }
    if (this.key) this.router.navigate(['/tasks', this.key]);
    else if (this.parentKey) this.router.navigate(['/tasks', this.parentKey]);
    else this.router.navigate(['/tasks']);
  }
  save() {
    if (this.key && (this.loadingTask || this.taskLoadFailed)) return;
    this.errors = null; this.err = '';
    if (!this.key && !this.parentKey && !Number(this.m.project_id)) {
      this.errors = { project_id: ['انتخاب پروژه الزامی است.'] };
      return;
    }
    this.busy = true;
    const body: any = { ...this.m, parent_key: this.parentKey };
    body.subtasks = (this.m.subtasks || []).map((s: string) => (s || '').trim()).filter((s: string) => !!s);
    // each subtask title travels with its own description
    body.subtask_details = (this.m.subtasks || [])
      .map((t: string, i: number) => ({ title: (t || '').trim(), description: (this.subDescs[i] || '').trim() }))
      .filter((x: any) => !!x.title);
    if (this.key) {
      delete body.subtasks;
      delete body.subtask_details;
      delete body.resolution;
      if (this.auth.can('tasks_manage')) {
        body.subtask_updates = this.existingSubtasks.map((s: any) => ({
          id: +s.id, title: s.title, description: s.description || '',
        }));
      } else {
        delete body.subtask_updates;
        delete body.status;
        delete body.rating;
      }
    }
    const req = this.key ? this.api.patch(`tasks/${this.key}`, body) : this.api.post('tasks', body);
    req.subscribe({
      next: (r: any) => {
        if (!this.key && !this.parentKey) { try { localStorage.removeItem(this.draftKey); } catch {} }
        this.toast.ok(this.key ? 'تغییرات ذخیره شد.' : this.parentKey ? 'زیرتسک اضافه شد.' : `تسک ${r.key} ثبت شد.`);
        if (this.key) this.router.navigate(['/tasks', this.key], { replaceUrl: true });
        else if (this.parentKey) this.router.navigate(['/tasks', this.parentKey], { replaceUrl: true });
        else this.router.navigate(['/tasks', r.key], { replaceUrl: true });
      },
      error: e => { this.busy = false; this.errors = e.error?.errors; this.err = e.error?.detail || 'ذخیره انجام نشد.'; },
    });
  }
}

// ---------------------------------------------------------------- detail
@Component({
  selector: 'app-task-detail', imports: [FormsModule, RouterLink, Badge, Due, TaskTable, Loading, Modal, AgentPanel, Stars, FaPipe],
  templateUrl: './task-detail.html',
})
export class TaskDetail implements OnInit {
  @Input() key = '';
  private api = inject(ApiService); private router = inject(Router); private dialog = inject(DialogService); private toast = inject(ToastService);
  private http = inject(HttpClient);
  auth = inject(AuthService); meta = inject(MetaService);
  d = signal<any>(null);
  comment = ''; internal = false; resolution = ''; spent: number | null = 0;
  editingResolutionIndex: number | null = null;
  resolutionItems = computed(() => {
    const raw = (this.d()?.task?.resolution || '').trim();
    if (!raw) return [] as { text: string; hours: number }[];
    const sep = '\n\n---RES---\n\n';
    const blocks = raw.includes('---RES---')
      ? raw.split(/\r?\n\r?\n---RES---\r?\n\r?\n/).map((b: string) => b.trim()).filter(Boolean)
      : [raw];
    const parsed = blocks.map((b: string) => {
      const m = b.match(/(?:\r?\n)?\[ساعت:\s*([\d.]+)\]\s*$/);
      if (m) return { text: b.slice(0, m.index).trim(), hours: Number(m[1]) || 0 };
      return { text: b, hours: 0 };
    });
    const hasAnyTagged = parsed.some((p: { hours: number }) => p.hours > 0);
    if (parsed.length === 1 && !hasAnyTagged && (Number(this.d()?.task?.spent_hours) || 0) > 0) {
      parsed[0].hours = Number(this.d()?.task?.spent_hours) || 0;
    }
    return parsed;
  });
  mentionPeople: any[] = []; mentionOpen = false; mentionQuery = '';
  attachBusy = false; resolveBusy = false; resolutionSaving = false;
  openingAttachId = signal<number | string | null>(null);
  @ViewChild('attachInput') attachInput?: ElementRef<HTMLInputElement>;
  @ViewChild('resolveInput') resolveInput?: ElementRef<HTMLInputElement>;
  @ViewChild('replaceInput') replaceInput?: ElementRef<HTMLInputElement>;
  replaceTarget: any = null;
  @ViewChild('commentInput') commentInput?: ElementRef<HTMLTextAreaElement>;
  referOpen = signal(false); targets = signal<any>({ people: [], units: [] }); ref: any = { to_user: 0, to_unit: 0, note: '' };
  subtaskOpen = signal(false); subtaskBusy = false; subtaskPeople: any[] = [];
  subtaskForm: any = { title: '', description: '', assignee_id: 0 };
  closeOpen = false; closeStatus = 'done'; busy = false;
  referToMe: any = null;
  pickQ = ''; showPick = false; selPerson: any = null;

  subDescriptions = computed(() => (this.d()?.subtasks || [])
    .filter((x: any) => x.sub_description)
    .map((x: any) => ({ key: x.key, title: x.title, description: x.sub_description })));
  private autoSub = inject(AutoRefreshService).ticks$.pipe(takeUntilDestroyed()).subscribe(() => {
    const typing = !!(this.comment.trim() || this.resolution.trim() || this.ref.note.trim() || this.subtaskForm.title.trim() || this.subtaskForm.description.trim());
    if (this.attachBusy || this.resolveBusy || this.resolutionSaving || this.busy || this.subtaskBusy) return;
    if (this.editingResolutionIndex !== null || this.closeOpen || this.referOpen() || this.subtaskOpen() || typing) return;
    this.load();
  });

  ngOnInit() {
    this.meta.load();
    this.load();
    this.api.get('people').subscribe({
      next: people => this.mentionPeople = people || [],
      error: () => {},
    });
  }
  ngOnChanges() { if (this.d()) this.load(); }
  load() {
    this.api.get(`tasks/${this.key}`).subscribe({
      next: (r: any) => {
        this.d.set(r);
        if (this.editingResolutionIndex === null && this.spent === null) this.spent = 0;
        const me = this.auth.user()?.id;
        this.referToMe = [...(r.referrals || [])].reverse().find((x: any) => x.to_user_id === me) || null;
      },
      error: e => { this.toast.error(e); if (e.status === 404) this.router.navigate(['/tasks']); },
    });
  }
  setStatus(s: string) {
    if (s === 'done' && !this.resolution.trim() && !this.auth.can('tasks_manage')) { this.closeStatus = s; this.closeOpen = true; return; }
    this.busy = true;
    this.api.post(`tasks/${this.key}/status`, { status: s, resolution: s === 'done' ? this.resolution : '' }).subscribe({
      next: () => { this.busy = false; this.closeOpen = false; this.editingResolutionIndex = null; this.resolution = ''; this.toast.ok('وضعیت به‌روز شد.'); this.load(); },
      error: e => { this.busy = false; this.toast.error(e); },
    });
  }
  pickAttach() { this.attachInput?.nativeElement.click(); }
  pickResolveFile() { this.resolveInput?.nativeElement.click(); }
  private imageError(f: File): string {
    if (!/\.(jpe?g)$/i.test(f.name) || (f.type && f.type.toLowerCase() !== 'image/jpeg')) {
      return 'فرمت فایل مجاز نیست؛ فقط تصویر JPG قابل آپلود است.';
    }
    if (f.size === 0) return 'فایل خالی است.';
    if (f.size > 500 * 1024) return 'حجم فایل نباید بیشتر از ۵۰۰ کیلوبایت باشد.';
    return '';
  }
  openAttach(f: any) {
    const taskKey = this.d()?.task?.key || this.key;
    if (!taskKey || !f?.id || this.openingAttachId() === f.id) return;
    this.openingAttachId.set(f.id);
    this.http.get(`/api/tasks/${taskKey}/attachments/${f.id}`, { responseType: 'blob' }).subscribe({
      next: (blob: Blob) => {
        this.openingAttachId.set(null);
        const objectUrl = URL.createObjectURL(blob);
        const win = window.open(objectUrl, '_blank');
        if (!win) {
          const link = document.createElement('a');
          link.href = objectUrl;
          link.download = f.filename || 'attachment';
          document.body.appendChild(link);
          link.click();
          link.remove();
        }
        setTimeout(() => URL.revokeObjectURL(objectUrl), 15000);
      },
      error: (err: any) => {
        this.openingAttachId.set(null);
        this.toast.error(err, 'باز کردن فایل انجام نشد.');
      },
    });
  }
  uploadAttach(e: Event) {
    const input = e.target as HTMLInputElement;
    const f = input.files?.[0];
    input.value = '';
    if (!f || this.attachBusy) return;
    const bad = this.imageError(f);
    if (bad) { this.toast.show(bad, 'danger'); return; }
    this.attachBusy = true;
    const fd = new FormData(); fd.append('file', f); fd.append('kind', 'task');
    this.http.post(`/api/tasks/${this.key}/attachments`, fd).subscribe({
      next: () => { this.attachBusy = false; this.toast.ok('تصویر بارگذاری شد.'); this.load(); },
      error: (err: any) => { this.attachBusy = false; this.toast.error(err, 'بارگذاری تصویر انجام نشد.'); },
    });
  }
  uploadResolveFile(e: Event) {
    const input = e.target as HTMLInputElement;
    const f = input.files?.[0];
    input.value = '';
    if (!f || this.resolveBusy) return;
    const bad = this.imageError(f);
    if (bad) { this.toast.show(bad, 'danger'); return; }
    this.resolveBusy = true;
    const fd = new FormData(); fd.append('file', f); fd.append('kind', 'resolution');
    this.http.post(`/api/tasks/${this.key}/attachments`, fd).subscribe({
      next: () => { this.resolveBusy = false; this.toast.ok('تصویر راه‌حل بارگذاری شد.'); this.load(); },
      error: (err: any) => { this.resolveBusy = false; this.toast.error(err, 'بارگذاری تصویر انجام نشد.'); },
    });
  }
  async removeAttach(f: any) {
    if (!await this.dialog.confirm(`فایل «${f.filename}» حذف شود؟`, { title: 'حذف فایل', okText: 'حذف' })) return;
    this.api.delete(`tasks/${this.key}/attachments/${f.id}`).subscribe({
      next: () => { this.toast.ok('فایل حذف شد.'); this.load(); },
      error: e => this.toast.error(e, 'حذف فایل انجام نشد.'),
    });
  }
  pickReplace(f: any) {
    this.replaceTarget = f;
    const el = this.replaceInput?.nativeElement;
    if (el) { el.value = ''; el.click(); }
  }
  replaceAttach(e: Event) {
    const input = e.target as HTMLInputElement;
    const f = input.files?.[0];
    input.value = '';
    const target = this.replaceTarget;
    if (!f || !target) return;
    const bad = this.imageError(f);
    if (bad) { this.replaceTarget = null; this.toast.show(bad, 'danger'); return; }
    const fd = new FormData(); fd.append('file', f);
    this.http.put(`/api/tasks/${this.key}/attachments/${target.id}`, fd).subscribe({
      next: () => { this.replaceTarget = null; this.toast.ok('تصویر جایگزین شد.'); this.load(); },
      error: (err: any) => { this.replaceTarget = null; this.toast.error(err, 'جایگزینی تصویر انجام نشد.'); },
    });
  }
  private serializeResolutions(items: { text: string; hours: number }[]) {
    const resolution = items
      .map(it => it.hours > 0 ? `${it.text.trim()}\n[ساعت: ${it.hours}]` : it.text.trim())
      .join('\n\n---RES---\n\n');
    const spent_hours = Math.round(items.reduce((acc, it) => acc + (Number(it.hours) || 0), 0) * 100) / 100;
    return { resolution, spent_hours };
  }
  startEditResolution(index: number) {
    const item = this.resolutionItems()[index];
    if (!item) return;
    this.resolution = item.text;
    this.spent = item.hours || 0;
    this.editingResolutionIndex = index;
    setTimeout(() => {
      const el = document.getElementById('resolutionText') as HTMLTextAreaElement | null;
      el?.focus();
    });
  }
  cancelEditResolution() {
    this.editingResolutionIndex = null;
    this.resolution = '';
    this.spent = 0;
  }
  saveResolution() {
    if (this.resolutionSaving) return;
    const typed = this.resolution.trim();
    if (!typed) { this.toast.show('راه‌حل را بنویسید.', 'warning'); return; }
    const hours = Math.max(0, Number(this.spent) || 0);
    const items = [...this.resolutionItems()];
    const wasEditing = this.editingResolutionIndex !== null;
    if (wasEditing && this.editingResolutionIndex !== null) {
      items[this.editingResolutionIndex] = { text: typed, hours };
    } else {
      items.push({ text: typed, hours });
    }
    const payload = this.serializeResolutions(items);
    this.resolutionSaving = true;
    this.api.patch(`tasks/${this.key}/resolution`, payload).subscribe({
      next: () => {
        this.resolutionSaving = false;
        this.editingResolutionIndex = null;
        this.resolution = '';
        this.spent = 0;
        this.toast.ok(wasEditing ? 'راه‌حل ویرایش شد.' : 'راه‌حل ذخیره شد؛ با بستن تسک وارد پایگاه دانش ایجنت می‌شود.');
        this.load();
      },
      error: e => {
        this.resolutionSaving = false;
        this.toast.error(e);
      },
    });
  }
  async deleteResolution(index: number) {
    if (!await this.dialog.confirm('این راه‌حل حذف شود؟', { title: 'حذف راه‌حل', okText: 'حذف' })) return;
    const items = this.resolutionItems().filter((_: { text: string; hours: number }, i: number) => i !== index);
    const payload = this.serializeResolutions(items);
    this.resolutionSaving = true;
    this.api.patch(`tasks/${this.key}/resolution`, payload).subscribe({
      next: () => {
        this.resolutionSaving = false;
        this.editingResolutionIndex = null;
        this.resolution = '';
        this.spent = 0;
        this.toast.ok('راه‌حل حذف شد.');
        this.load();
      },
      error: e => {
        this.resolutionSaving = false;
        this.toast.error(e, 'حذف راه‌حل انجام نشد.');
      },
    });
  }
  send() {
    if (!this.comment.trim()) return;
    this.api.post(`tasks/${this.key}/comments`, { body: this.comment, internal: this.internal }).subscribe({
      next: () => { this.comment = ''; this.internal = false; this.load(); }, error: e => this.toast.error(e) });
  }
  dismissMessage(kind: string, id: number) {
    this.api.delete(`my-messages/${kind}/${id}`).subscribe({
      next: () => { this.toast.ok('پیام فقط از نمای شما حذف شد.'); this.load(); },
      error: e => this.toast.error(e),
    });
  }
  onCommentInput(e: Event) {
    const el = e.target as HTMLTextAreaElement;
    const before = el.value.slice(0, el.selectionStart);
    const match = /(?:^|\s)@([^\s@]*)$/.exec(before);
    if (!match) {
      this.mentionOpen = false;
      this.mentionQuery = '';
      return;
    }
    this.mentionQuery = match[1].toLowerCase();
    this.mentionOpen = true;
  }
  mentionMatches() {
    const q = this.mentionQuery.trim().toLowerCase();
    if (!q) return this.mentionPeople.slice(0, 40);
    return this.mentionPeople.filter(p =>
      (p.name || '').toLowerCase().includes(q) ||
      (p.username || '').toLowerCase().includes(q)
    ).slice(0, 40);
  }
  insertMention(p: any) {
    const el = this.commentInput?.nativeElement;
    const username = p.username || '';
    if (!username) return;
    if (el) {
      const before = el.value.slice(0, el.selectionStart);
      const start = before.lastIndexOf('@');
      const after = el.value.slice(el.selectionStart);
      this.comment = el.value.slice(0, start) + '@' + username + ' ' + after;
      this.mentionOpen = false;
      this.mentionQuery = '';
      setTimeout(() => {
        el.focus();
        el.selectionStart = el.selectionEnd = start + username.length + 2;
      });
    } else {
      this.comment += '@' + username + ' ';
      this.mentionOpen = false;
    }
  }
  openSubtask() {
    this.subtaskForm = { title: '', description: '', assignee_id: 0 };
    this.subtaskOpen.set(true);
    if (this.auth.can('tasks_manage')) {
      this.api.get('people', { role: ['developer', 'support', 'supervisor', 'project_manager'] }).subscribe({
        next: people => this.subtaskPeople = people || [],
        error: e => this.toast.error(e, 'فهرست مسئولان بارگذاری نشد.'),
      });
    }
  }
  saveSubtask() {
    const parent = this.d()?.task;
    const title = this.subtaskForm.title.trim();
    if (!parent || !title || this.subtaskBusy) return;
    this.subtaskBusy = true;
    this.api.post('tasks', {
      title,
      description: this.subtaskForm.description.trim(),
      parent_key: parent.key,
      type: parent.type,
      category: parent.category || '',
      priority: parent.priority,
      assignee_id: +this.subtaskForm.assignee_id || 0,
    }).subscribe({
      next: (r: any) => {
        this.subtaskBusy = false;
        this.subtaskOpen.set(false);
        this.toast.ok(`زیرتسک ${r.key} ثبت شد.`);
        this.load();
      },
      error: e => {
        this.subtaskBusy = false;
        this.toast.error(e);
      },
    });
  }
  openRefer() {
    this.ref = { to_user: 0, to_unit: 0, note: '' };
    this.pickQ = ''; this.showPick = false; this.selPerson = null;
    this.api.get(`tasks/${this.key}/refer-targets`).subscribe(t => { this.targets.set(t); this.referOpen.set(true); });
  }
  unitStaff() {
    const u = +this.ref.to_unit || 0;
    if (!u) return [];
    return (this.targets().people || []).filter((p: any) => +p.unit_id === u);
  }
  unitLabel(id: any) {
    const u = (this.targets().units || []).find((x: any) => +x.id === +id);
    return u ? u.name : '';
  }
  filteredPeople() {
    const q = (this.pickQ || '').trim();
    const all = this.targets().people || [];
    const u = +this.ref.to_unit || 0;
    const match = (p: any) => (p.name || '').includes(q) || (p.username || '').includes(q) || (p.unit || '').includes(q);
    const scoped = u && !this.selPerson ? all.filter((p: any) => +p.unit_id === u) : all;
    if (!q) return scoped.slice(0, 40);
    const hits = scoped.filter(match);
    // typing wins over the unit filter so the search never dead-ends
    return (hits.length ? hits : all.filter(match)).slice(0, 40);
  }
  onPickType() {
    this.showPick = true;
    if (this.selPerson && this.pickQ !== this.selPerson.name) { this.selPerson = null; this.ref.to_user = 0; }
  }
  choosePerson(p: any) {
    this.selPerson = p; this.ref.to_user = p.id; this.ref.to_unit = +p.unit_id || 0;
    this.pickQ = p.name; this.showPick = false;
  }
  // choosing a unit clears the person and shows that unit's staff in the picker
  onUnitChange() {
    this.selPerson = null; this.ref.to_user = 0; this.pickQ = '';
    this.showPick = !!+this.ref.to_unit;
  }
  clearPerson() { this.selPerson = null; this.ref.to_user = 0; this.pickQ = ''; }
  doRefer() {
    if (!this.selPerson && !this.ref.to_user && this.pickQ.trim()) {
      const list = this.filteredPeople();
      if (list.length === 1) this.ref.to_user = list[0].id;
      else { this.toast.show('فرد گیرنده را از فهرست انتخاب کنید.', 'warning'); return; }
    }
    this.api.post(`tasks/${this.key}/refer`, this.ref).subscribe({
      next: () => { this.referOpen.set(false); this.toast.ok('تسک ارجاع شد.'); this.load(); }, error: e => this.toast.error(e) });
  }
  copyKey(k: string) {
    navigator.clipboard?.writeText(k).then(() => this.toast.ok('شناسه تسک کپی شد.'), () => {});
  }
  async remove() {
    // The super admin purges the task together with its subtasks and uploaded files;
    // for everyone else the server refuses when work is already recorded on it.
    const purge = this.auth.is('super_admin');
    const msg = purge
      ? `تسک «${this.d().task.title}» با همه زیرتسک‌ها و فایل‌های پیوستش برای همیشه حذف شود؟ این کار برگشت‌پذیر نیست.`
      : 'این تسک حذف شود؟';
    if (!await this.dialog.confirm(msg, { title: purge ? 'تخلیهٔ تسک' : 'حذف تسک', okText: purge ? 'حذف دائمی' : 'حذف' })) return;
    this.api.delete(`tasks/${this.key}`).subscribe({
      next: (r: any) => {
        this.toast.ok(r?.detail || 'تسک حذف شد.');
        this.router.navigate(['/tasks']);
      },
      error: e => this.toast.error(e, 'حذف تسک انجام نشد.'),
    });
  }
  rate(score: number) {
    this.api.post('satisfaction', { target_type: 'task', target_id: this.d().task.id, score }).subscribe({ next: (r: any) => this.toast.ok(r.detail), error: e => this.toast.error(e) });
  }
}