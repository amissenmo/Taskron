import { Component, OnInit, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { ApiService } from '../core/api.service';
import { AuthService } from '../core/auth.service';
import { MetaService } from '../core/meta.service';
import { ToastService } from '../core/toast.service';
import { JDateInput } from '../shared/jdate-input';
import { FaPipe } from '../shared/pipes';
import { Badge, ExcelButton, FieldError, Modal, Pager, Stars } from '../shared/ui';

// ---------------------------------------------------------------- letters
@Component({
  selector: 'app-letters', imports: [FormsModule, Badge, ExcelButton, Pager, Modal, FaPipe, FieldError],
  template: `
<div class="page-head"><div><h1>دفتر نامه‌ها</h1><div class="sub">{{ auth.can('letters_review') ? 'بررسی و پاسخ نامه‌های واحدها' : 'نامه‌های ارسالی شما' }}</div></div>
  <div class="d-flex gap-2"><app-excel path="letters" [params]="f" /><button class="btn btn-primary btn-sm" (click)="form = {title:'', body:'', kind:'request'}"><i class="bi bi-envelope-plus ms-1"></i>نامه جدید</button></div></div>
<div class="filter-box row g-2 align-items-end">
  <div class="col-md-5"><label>جستجو</label><input class="form-control form-control-sm" [(ngModel)]="f.q" (keyup.enter)="load(1)" placeholder="شماره، عنوان یا متن"></div>
  <div class="col-md-3"><label>وضعیت</label><select class="form-select form-select-sm" [(ngModel)]="f.status" (change)="load(1)"><option value="">همه</option>@for (s of meta.list('letter_statuses'); track s.value) {<option [value]="s.value">{{ s.label }}</option>}</select></div>
</div>
<div class="card"><table class="table table-hover mb-0"><thead><tr><th>شماره</th><th>عنوان</th><th>نوع</th><th>فرستنده</th><th>وضعیت</th><th>بررسی‌کننده</th><th>تاریخ</th></tr></thead><tbody>
  @for (l of data()?.results; track l.id) {<tr (click)="view(l.id)" style="cursor:pointer">
    <td class="mono small">{{ l.number }}</td><td>{{ l.title }}</td><td class="small">{{ l.kind_label }}</td><td class="small">{{ l.from_name }}<br><span class="text-muted">{{ l.from_role }}</span></td>
    <td><app-badge [value]="'l-' + l.status" [label]="l.status_label" /></td><td class="small">{{ l.reviewer || '—' }}</td><td class="small">{{ l.created_at | fa }}</td></tr>}
  @empty {<tr><td colspan="7" class="text-center text-muted py-4">نامه‌ای نیست.</td></tr>}
</tbody></table><app-pager [page]="data()?.page" [pages]="data()?.pages" [count]="data()?.count" (go)="load($event)" /></div>
@if (form) {<app-modal title="نامه جدید" (close)="form = null">
  <label class="form-label">عنوان</label><input class="form-control mb-2" [(ngModel)]="form.title"><app-ferr [errors]="errors" name="title" />
  <label class="form-label mt-2">نوع</label><select class="form-select mb-2" [(ngModel)]="form.kind">@for (s of meta.list('letter_kinds'); track s.value) {<option [value]="s.value">{{ s.label }}</option>}</select>
  <label class="form-label">متن نامه</label><textarea class="form-control mb-3" rows="8" [(ngModel)]="form.body"></textarea>
  <button class="btn btn-primary" (click)="create()">ارسال برای بررسی</button></app-modal>}
@if (open(); as l) {<app-modal [title]="l.number + ' — ' + l.title" (close)="open.set(null)">
  <div class="small text-muted mb-2">{{ l.kind_label }} · از {{ l.from_name }} · {{ l.created_at | fa }} · <app-badge [value]="'l-' + l.status" [label]="l.status_label" /></div>
  <div class="desc border rounded p-3 mb-3">{{ l.body }}</div>
  @if (l.review_note) {<div class="alert alert-light border small"><b>نظر بررسی‌کننده:</b> {{ l.review_note }}</div>}
  @if (l.can_review) {<label class="form-label">نظر / دستور</label><textarea class="form-control mb-2" rows="3" [(ngModel)]="note"></textarea>
    <div class="d-flex gap-2 flex-wrap"><button class="btn btn-success btn-sm" (click)="review('approved')">تأیید</button><button class="btn btn-outline-warning btn-sm" (click)="review('returned')">برگشت برای اصلاح</button>
    <button class="btn btn-outline-danger btn-sm" (click)="review('rejected')">رد</button><button class="btn btn-light btn-sm" (click)="review('under_review')">در حال بررسی</button></div>}
</app-modal>}`,
})
export class Letters implements OnInit {
  private api = inject(ApiService); private toast = inject(ToastService); private route = inject(ActivatedRoute);
  auth = inject(AuthService); meta = inject(MetaService);
  data = signal<any>(null); open = signal<any>(null); f: any = { q: '', status: '' }; form: any = null; errors: any = null; note = '';
  ngOnInit() { this.meta.load(); this.f.status = this.route.snapshot.queryParamMap.get('status') || ''; this.load(1); }
  load(p: number) { this.api.get('letters', { ...this.f, page: p }).subscribe({ next: r => this.data.set(r), error: e => this.toast.error(e) }); }
  view(id: number) { this.note = ''; this.api.get(`letters/${id}`).subscribe({ next: r => this.open.set(r), error: e => this.toast.error(e) }); }
  create() { this.api.post('letters', this.form).subscribe({ next: (r: any) => { this.toast.ok(`نامه ${r.number} ارسال شد.`); this.form = null; this.load(1); }, error: e => { this.errors = e.error?.errors; this.toast.error(e); } }); }
  review(status: string) { this.api.post(`letters/${this.open().id}/review`, { status, note: this.note }).subscribe({ next: () => { this.toast.ok('نتیجه بررسی ثبت شد.'); this.open.set(null); this.load(1); }, error: e => this.toast.error(e) }); }
}

// ---------------------------------------------------------------- code reviews
@Component({
  selector: 'app-reviews', imports: [FormsModule, RouterLink, Badge, ExcelButton, Pager, Modal, FaPipe, Stars, FieldError],
  template: `
<div class="page-head"><div><h1>بررسی پروژه‌های سورس</h1><div class="sub">ارسال کد برای بازبینی ناظر و ثبت نتیجه</div></div>
  <div class="d-flex gap-2"><app-excel path="reviews" [params]="f" /><button class="btn btn-primary btn-sm" (click)="openForm()"><i class="bi bi-upload ms-1"></i>ارسال سورس</button></div></div>
<div class="filter-box row g-2 align-items-end"><div class="col-md-3"><label>وضعیت</label><select class="form-select form-select-sm" [(ngModel)]="f.status" (change)="load(1)"><option value="">همه</option>@for (s of meta.list('review_statuses'); track s.value) {<option [value]="s.value">{{ s.label }}</option>}</select></div></div>
<div class="card"><div class="table-responsive"><table class="table table-hover mb-0"><thead><tr><th>عنوان</th><th>پروژه / تسک</th><th>ارسال‌کننده</th><th>مخزن</th><th>وضعیت</th><th>امتیاز</th><th>تاریخ</th><th></th></tr></thead><tbody>
  @for (r of data()?.results; track r.id) {<tr><td>{{ r.title }}@if (r.review_note) {<div class="small text-muted">{{ r.review_note }}</div>}</td>
    <td class="small">{{ r.project || '—' }}@if (r.task_key) { · <a class="mono" [routerLink]="['/tasks', r.task_key]">{{ r.task_key }}</a>}</td><td class="small">{{ r.submitter }}</td>
    <td class="small" dir="ltr">@if (r.repo_url) {<a [href]="r.repo_url" target="_blank" rel="noopener" class="d-inline-block text-truncate" style="max-width:240px">{{ r.repo_url }}</a>} @else {—}</td>
    <td><app-badge [value]="'r-' + r.status" [label]="r.status_label" /></td><td>@if (r.score) {<app-stars [value]="r.score" />}</td><td class="small">{{ r.created_at | fa }}</td>
    <td>@if (data()?.can_review && r.status === 'pending') {<button class="btn btn-sm btn-outline-primary" (click)="decide = {id: r.id, title: r.title, status: 'approved', score: 4, note: ''}">بررسی</button>}</td></tr>}
  @empty {<tr><td colspan="8" class="text-center text-muted py-4">موردی نیست.</td></tr>}
</tbody></table></div><app-pager [page]="data()?.page" [pages]="data()?.pages" [count]="data()?.count" (go)="load($event)" /></div>
@if (form) {<app-modal title="ارسال سورس برای بررسی" (close)="form = null">
  <label class="form-label">عنوان</label><input class="form-control mb-2" [(ngModel)]="form.title"><app-ferr [errors]="errors" name="title" />
  <label class="form-label mt-2">آدرس مخزن (Git)</label><input class="form-control mb-2" dir="ltr" [(ngModel)]="form.repo_url" placeholder="https://git.example.com/team/repo"><app-ferr [errors]="errors" name="repo_url" />
  <label class="form-label mt-2">کلید تسک (اختیاری)</label><input class="form-control mb-2" dir="ltr" [(ngModel)]="form.task_key" placeholder="CRM-12"><app-ferr [errors]="errors" name="task_key" />
  <label class="form-label mt-2">توضیحات تغییرات</label><textarea class="form-control mb-3" rows="4" [(ngModel)]="form.description"></textarea>
  <button class="btn btn-primary" (click)="create()">ارسال</button></app-modal>}
@if (decide) {<app-modal [title]="'بررسی: ' + decide.title" (close)="decide = null" width="560px">
  <label class="form-label">نتیجه</label><select class="form-select mb-2" [(ngModel)]="decide.status"><option value="approved">تأیید</option><option value="changes_requested">نیاز به اصلاح</option><option value="rejected">رد</option></select>
  <label class="form-label">امتیاز کیفیت کد</label><div class="mb-2"><app-stars [value]="decide.score" [editable]="true" (pick)="decide.score = $event" /></div>
  <label class="form-label">نظر</label><textarea class="form-control mb-3" rows="4" [(ngModel)]="decide.note"></textarea>
  <button class="btn btn-primary" (click)="submitDecision()">ثبت نتیجه</button></app-modal>}`,
})
export class Reviews implements OnInit {
  private api = inject(ApiService); private toast = inject(ToastService); private route = inject(ActivatedRoute);
  meta = inject(MetaService);
  data = signal<any>(null); f: any = { status: '' }; form: any = null; decide: any = null; errors: any = null;
  ngOnInit() { this.meta.load(); this.f.status = this.route.snapshot.queryParamMap.get('status') || ''; this.load(1); const t = this.route.snapshot.queryParamMap.get('task'); if (t) this.openForm(t); }
  load(p: number) { this.api.get('reviews', { ...this.f, page: p }).subscribe({ next: r => this.data.set(r), error: e => this.toast.error(e) }); }
  openForm(task = '') { this.errors = null; this.form = { title: '', repo_url: '', task_key: task, description: '' }; }
  create() { this.api.post('reviews', this.form).subscribe({ next: () => { this.toast.ok('برای بررسی ارسال شد.'); this.form = null; this.load(1); }, error: e => { this.errors = e.error?.errors; this.toast.error(e); } }); }
  submitDecision() { this.api.post(`reviews/${this.decide.id}/decide`, this.decide).subscribe({ next: () => { this.toast.ok('نتیجه ثبت شد.'); this.decide = null; this.load(1); }, error: e => this.toast.error(e) }); }
}

// ---------------------------------------------------------------- follow-ups
@Component({
  selector: 'app-followups', imports: [FormsModule, RouterLink, Badge, ExcelButton, Pager, Modal, FaPipe, JDateInput],
  template: `
<div class="page-head"><div><h1>اطلاع‌رسانی به مدیریت و پیگیری‌ها</h1><div class="sub">گزارش موارد مهم به مدیر سازمان و پیگیری تا رسیدگی</div></div>
  <div class="d-flex gap-2"><app-excel path="followups" [params]="f" /><button class="btn btn-primary btn-sm" (click)="openForm()"><i class="bi bi-flag ms-1"></i>اطلاع‌رسانی جدید</button></div></div>
<div class="filter-box row g-2 align-items-end">
  <div class="col-md-3"><label>وضعیت</label><select class="form-select form-select-sm" [(ngModel)]="f.status" (change)="load(1)"><option value="">همه</option>@for (s of meta.list('followup_statuses'); track s.value) {<option [value]="s.value">{{ s.label }}</option>}</select></div>
  <div class="col-md-3"><label>اهمیت</label><select class="form-select form-select-sm" [(ngModel)]="f.severity" (change)="load(1)"><option value="">همه</option>@for (s of meta.list('severities'); track s.value) {<option [value]="s.value">{{ s.label }}</option>}</select></div>
</div>
<div class="row g-3">
  @for (x of data()?.results; track x.id) {<div class="col-lg-6"><div class="card h-100 clickable-card sev-border-{{ x.severity }}" role="button" tabindex="0" (click)="openNotes(x)" (keydown.enter)="openNotes(x)" (keydown.space)="$event.preventDefault(); openNotes(x)" [attr.aria-label]="'باز کردن پیگیری: ' + x.title"><div class="card-body">
    <div class="d-flex justify-content-between"><b>{{ x.title }}</b><span><span class="badge sev-{{ x.severity }}">{{ x.severity_label }}</span> <app-badge [value]="'f-' + x.status" [label]="x.status_label" /></span></div>
    <div class="small text-muted mb-2">{{ x.created_by_name }} ({{ x.created_by_role }}) → {{ x.assigned_name || '—' }} · {{ x.created_at | fa }}@if (x.due_date) { · مهلت {{ x.due_date | fa }}}</div>
    @if (x.body) {<div class="small desc mb-2">{{ x.body }}</div>}
    <div class="small">@if (x.task_key) {<a class="mono ms-2" [routerLink]="['/tasks', x.task_key]" (click)="$event.stopPropagation()">{{ x.task_key }}</a>}@if (x.ticket_id) {<a class="mono" [routerLink]="['/tickets', x.ticket_id]" (click)="$event.stopPropagation()">{{ x.ticket_number }}</a>}</div>
    <button class="btn btn-sm btn-light mt-2" (click)="openNotes(x)"><i class="bi bi-chat-left-text"></i> پیگیری‌ها ({{ x.notes | fa }})</button>
  </div></div></div>}
  @empty {<div class="col-12"><div class="card card-body text-muted text-center">موردی نیست.</div></div>}
</div>
<app-pager [page]="data()?.page" [pages]="data()?.pages" [count]="data()?.count" (go)="load($event)" />
@if (form) {<app-modal title="اطلاع‌رسانی به مدیریت" (close)="form = null">
  <label class="form-label">عنوان</label><input class="form-control mb-2" [(ngModel)]="form.title">
  <div class="row g-2"><div class="col-md-4"><label class="form-label">اهمیت</label><select class="form-select" [(ngModel)]="form.severity">@for (s of meta.list('severities'); track s.value) {<option [value]="s.value">{{ s.label }}</option>}</select></div>
    <div class="col-md-4"><label class="form-label">گیرنده</label><select class="form-select" [(ngModel)]="form.assigned_to"><option [ngValue]="0">مدیر سازمان</option>@for (p of managers; track p.id) {<option [ngValue]="p.id">{{ p.name }}</option>}</select></div>
    <div class="col-md-4"><label class="form-label">مهلت پیگیری</label><app-jdate [(ngModel)]="form.due_date" /></div></div>
  <label class="form-label mt-2">شرح</label><textarea class="form-control mb-3" rows="5" [(ngModel)]="form.body"></textarea>
  <button class="btn btn-primary" (click)="create()">ارسال</button></app-modal>}
@if (notesFor) {<app-modal [title]="'پیگیری: ' + notesFor.title" (close)="notesFor = null">
  <div class="timeline mb-3">@for (n of notes; track n.id) {<div class="it"><div class="d-flex justify-content-between align-items-start"><div><b>{{ n.author }}</b> · <span class="text-muted">{{ n.created_at | fa }}</span></div><button class="btn btn-sm btn-outline-danger" type="button" title="حذف از نمای من" aria-label="حذف پیگیری از نمای من" (click)="dismissMessage('followup_note', n.id)"><i class="bi bi-trash"></i></button></div><div>{{ n.body }}</div></div>} @empty {<div class="small text-muted">هنوز پیگیری ثبت نشده است.</div>}</div>
  <textarea class="form-control mb-2" rows="3" [(ngModel)]="note" placeholder="شرح پیگیری / اقدام انجام‌شده"></textarea>
  <div class="d-flex gap-2"><select class="form-select form-select-sm" style="max-width:200px" [(ngModel)]="noteStatus"><option value="">بدون تغییر وضعیت</option>@for (s of meta.list('followup_statuses'); track s.value) {<option [value]="s.value">{{ s.label }}</option>}</select>
  <button class="btn btn-primary btn-sm" [disabled]="savingNote" (click)="addNote()">ثبت پیگیری</button></div></app-modal>}`,
})
export class Followups implements OnInit {
  private api = inject(ApiService); private toast = inject(ToastService); private route = inject(ActivatedRoute);
  meta = inject(MetaService);
  data = signal<any>(null); f: any = { status: '', severity: '' }; form: any = null; managers: any[] = [];
  notesFor: any = null; notes: any[] = []; note = ''; noteStatus = ''; savingNote = false;
  ngOnInit() {
    this.meta.load();
    const qp0 = this.route.snapshot.queryParamMap;
    this.f.status = qp0.get('status') || ''; this.f.severity = qp0.get('severity') || '';
    this.load(1);
    this.api.get('people', { role: ['org_manager', 'project_manager', 'supervisor'] }).subscribe({ next: p => this.managers = p || [], error: () => {} });
    const qp = this.route.snapshot.queryParamMap;
    if (qp.get('task') || qp.get('ticket')) this.openForm(qp.get('title') || '', qp.get('task') || '', +(qp.get('ticket') || 0));
  }
  load(p: number) { this.api.get('followups', { ...this.f, page: p }).subscribe({ next: r => this.data.set(r), error: e => this.toast.error(e) }); }
  openForm(title = '', task = '', ticket = 0) { this.form = { title, body: '', severity: 'high', assigned_to: 0, task_key: task, ticket_id: ticket, due_date: '' }; }
  create() {
    if (!(this.form?.title || '').trim()) { this.toast.error('عنوان اطلاع‌رسانی را وارد کنید.'); return; }
    this.api.post('followups', this.form).subscribe({ next: () => { this.toast.ok('به مدیریت اطلاع داده شد.'); this.form = null; this.load(1); }, error: e => this.toast.error(e) });
  }
  openNotes(x: any) {
    if (!x?.id) return;
    this.notesFor = x; this.note = ''; this.noteStatus = x.status || ''; this.notes = [];
    this.api.get(`followups/${x.id}`).subscribe({
      next: (r: any) => this.notes = r?.notes || [],
      error: e => { this.notesFor = null; this.toast.error(e); },
    });
  }
  addNote() {
    if (!this.notesFor?.id || this.savingNote) return;
    const body = (this.note || '').trim();
    if (!body && !this.noteStatus) { this.toast.error('متن پیگیری یا وضعیت جدید را وارد کنید.'); return; }
    this.savingNote = true;
    const target = this.notesFor;
    this.api.post(`followups/${target.id}/notes`, { body, status: this.noteStatus }).subscribe({
      next: () => {
        this.savingNote = false;
        this.toast.ok('ثبت شد.');
        this.note = '';
        this.api.get(`followups/${target.id}`).subscribe({ next: (r: any) => this.notes = r?.notes || [], error: () => {} });
        this.load(this.data()?.page || 1);
      },
      error: e => { this.savingNote = false; this.toast.error(e); },
    });
  }
  dismissMessage(kind: string, id: number) {
    this.api.delete(`my-messages/${kind}/${id}`).subscribe({
      next: () => {
        this.toast.ok('پیام فقط از نمای شما حذف شد.');
        this.api.get(`followups/${this.notesFor.id}`).subscribe({ next: (r: any) => this.notes = r?.notes || [], error: e => this.toast.error(e) });
        this.load(this.data()?.page || 1);
      },
      error: e => this.toast.error(e),
    });
  }
}