import { HttpClient } from '@angular/common/http';
import { Component, OnInit, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { FormsModule } from '@angular/forms';
import { ActivatedRoute, Router, RouterLink } from '@angular/router';
import { ApiService } from '../core/api.service';
import { AuthService } from '../core/auth.service';
import { AutoRefreshService } from '../core/auto-refresh.service';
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
  <div class="col-md-5"><label>جستجو</label><input class="form-control form-control-sm" [(ngModel)]="f.q" (ngModelChange)="load(1)" (keyup.enter)="load(1)" placeholder="شماره، عنوان یا متن"></div>
  <div class="col-md-3"><label>وضعیت</label><select class="form-select form-select-sm" [(ngModel)]="f.status" (change)="load(1)"><option value="">همه</option>@for (s of meta.list('letter_statuses'); track s.value) {<option [value]="s.value">{{ s.label }}</option>}</select></div>
</div>
<div class="card"><table class="table table-hover mb-0"><thead><tr><th>شماره</th><th>عنوان</th><th>نوع</th><th>فرستنده</th><th>وضعیت</th><th>بررسی‌کننده</th><th>تاریخ</th><th></th></tr></thead><tbody>
  @for (l of data()?.results; track l.id) {<tr (click)="view(l.id)" style="cursor:pointer">
    <td class="mono small">{{ l.number }}</td><td>{{ l.title }}@if (l.attach_count > 0) { <i class="bi bi-paperclip text-muted ms-1" title="دارای تصویر پیوست"></i>}</td><td class="small">{{ l.kind_label }}</td><td class="small">{{ l.from_name }}<br><span class="text-muted">{{ l.from_role }}</span></td>
    <td><app-badge [value]="'l-' + l.status" [label]="l.status_label" /></td><td class="small">{{ l.reviewer || '—' }}</td><td class="small">{{ l.created_at | fa }}</td>
    <td class="text-center"><button class="btn btn-sm btn-outline-danger" type="button" title="حذف نامه از نمای من" aria-label="حذف نامه از نمای من" (click)="$event.stopPropagation(); dismiss(l.id)"><i class="bi bi-trash"></i></button></td></tr>}
  @empty {<tr><td colspan="8" class="text-center text-muted py-4">نامه‌ای نیست.</td></tr>}
</tbody></table><app-pager [page]="data()?.page" [pages]="data()?.pages" [count]="data()?.count" (go)="load($event)" /></div>
@if (form) {<app-modal title="نامه جدید" (close)="closeForm()">
  <label class="form-label">عنوان</label><input class="form-control mb-2" [(ngModel)]="form.title"><app-ferr [errors]="errors" name="title" />
  <label class="form-label mt-2">نوع</label><select class="form-select mb-2" [(ngModel)]="form.kind">@for (s of meta.list('letter_kinds'); track s.value) {<option [value]="s.value">{{ s.label }}</option>}</select>
  <label class="form-label">متن نامه <span class="text-muted small">(در صورت پیوست تصویر، اختیاری است)</span></label><textarea class="form-control mb-2" rows="6" [(ngModel)]="form.body"></textarea>
  <label class="form-label">پیوست تصویر <span class="text-muted small">(اختیاری — فقط JPG، حداکثر ۵۰۰ کیلوبایت)</span></label>
  <input class="form-control form-control-sm mb-2" type="file" accept=".jpg,.jpeg,image/jpeg" (change)="pickFile($event)">
  @if (selectedFile) {<div class="d-flex align-items-center justify-content-between small border rounded px-2 py-1 mb-2">
    <span class="text-truncate"><i class="bi bi-image ms-1"></i>{{ selectedFile.name }} ({{ (selectedFile.size / 1024).toFixed(0) }} KB)</span>
    <button class="btn btn-sm btn-link text-danger p-0" type="button" (click)="selectedFile = null"><i class="bi bi-x-lg"></i></button>
  </div>}
  <button class="btn btn-primary mt-2" [disabled]="sending" (click)="create()">{{ sending ? 'در حال ارسال…' : 'ارسال برای بررسی' }}</button></app-modal>}
@if (open(); as l) {<app-modal [title]="l.number + ' — ' + l.title" (close)="closeOpen()">
  <div class="d-flex justify-content-between align-items-start gap-2 mb-2"><div class="small text-muted">{{ l.kind_label }} · از {{ l.from_name }} · {{ l.created_at | fa }} · <app-badge [value]="'l-' + l.status" [label]="l.status_label" /></div>
    <button class="btn btn-sm btn-outline-danger flex-shrink-0" type="button" title="حذف نامه از نمای من" aria-label="حذف نامه از نمای من" (click)="dismiss(l.id)"><i class="bi bi-trash"></i></button></div>
  @if (l.body?.trim()) {<div class="desc border rounded p-3 mb-3">{{ l.body }}</div>}
  @if (l.attachments?.length) {<div class="mb-3">
    <div class="small text-muted mb-2"><i class="bi bi-paperclip ms-1"></i>تصویر پیوست</div>
    <div class="d-flex flex-column gap-2">
      @for (a of l.attachments; track a.id) {<div class="border rounded p-2">
        @if (attachUrls()[a.id]; as url) {<img [src]="url" [alt]="a.filename" class="img-fluid rounded mb-2" style="max-height:420px;object-fit:contain;display:block">}
        @else {<div class="small text-muted py-2">در حال بارگذاری تصویر…</div>}
        <div class="d-flex align-items-center justify-content-between small">
          <span class="text-truncate">{{ a.filename }} <span class="text-muted">({{ (a.size_bytes / 1024).toFixed(0) }} KB)</span></span>
          @if (attachUrls()[a.id]; as url) {<a class="btn btn-sm btn-outline-primary" [href]="url" target="_blank" rel="noopener">مشاهده کامل</a>}
        </div>
      </div>}
    </div>
  </div>}
  @if (l.review_note) {<div class="alert alert-light border small"><b>نظر بررسی‌کننده:</b> {{ l.review_note }}</div>}
  @if (l.can_review) {<label class="form-label">نظر / دستور</label><textarea class="form-control mb-2" rows="3" [(ngModel)]="note"></textarea>
    <div class="d-flex gap-2 flex-wrap"><button class="btn btn-success btn-sm" (click)="review('approved')">تأیید</button><button class="btn btn-outline-warning btn-sm" (click)="review('returned')">برگشت برای اصلاح</button>
    <button class="btn btn-outline-danger btn-sm" (click)="review('rejected')">رد</button><button class="btn btn-light btn-sm" (click)="review('under_review')">در حال بررسی</button></div>}
</app-modal>}`,
})
export class Letters implements OnInit {
  private api = inject(ApiService); private http = inject(HttpClient); private toast = inject(ToastService); private route = inject(ActivatedRoute);
  auth = inject(AuthService); meta = inject(MetaService);
  data = signal<any>(null); open = signal<any>(null); attachUrls = signal<Record<number, string>>({});
  f: any = { q: '', status: '' }; form: any = null; errors: any = null; note = '';
  selectedFile: File | null = null; sending = false;
  private autoSub = inject(AutoRefreshService).ticks$.pipe(takeUntilDestroyed()).subscribe(() => {
    if (this.form || this.open()) return;
    this.api.get('letters', { ...this.f, page: this.data()?.page || 1 }).subscribe({ next: r => this.data.set(r), error: () => {} });
  });
  ngOnInit() { this.meta.load(); this.f.status = this.route.snapshot.queryParamMap.get('status') || ''; this.load(1); const id = Number(this.route.snapshot.paramMap.get('id')); if (id) this.view(id); }
  load(p: number) { this.api.get('letters', { ...this.f, page: p }).subscribe({ next: r => this.data.set(r), error: e => this.toast.error(e) }); }
  private clearAttachUrls() {
    Object.values(this.attachUrls()).forEach(u => URL.revokeObjectURL(u));
    this.attachUrls.set({});
  }
  closeOpen() { this.clearAttachUrls(); this.open.set(null); }
  closeForm() { this.form = null; this.selectedFile = null; this.errors = null; }
  view(id: number) {
    this.note = '';
    this.clearAttachUrls();
    this.api.get(`letters/${id}`).subscribe({
      next: (r: any) => {
        this.open.set(r);
        for (const a of (r.attachments || [])) {
          this.http.get(`/api/letters/${id}/attachments/${a.id}`, { responseType: 'blob' }).subscribe({
            next: (blob: Blob) => {
              const url = URL.createObjectURL(blob);
              this.attachUrls.update(m => ({ ...m, [a.id]: url }));
            },
            error: () => {},
          });
        }
      },
      error: e => { this.open.set(null); this.toast.error(e); },
    });
  }
  pickFile(event: Event) {
    const input = event.target as HTMLInputElement;
    const f = input.files?.[0];
    if (!f) { this.selectedFile = null; return; }
    const lower = f.name.toLowerCase();
    if (!lower.endsWith('.jpg') && !lower.endsWith('.jpeg')) {
      this.toast.error(null, 'فرمت فایل مجاز نیست؛ فقط تصویر JPG قابل آپلود است.');
      input.value = ''; this.selectedFile = null; return;
    }
    if (f.size > 500 * 1024) {
      this.toast.error(null, 'حجم فایل بیش از ۵۰۰ کیلوبایت است.');
      input.value = ''; this.selectedFile = null; return;
    }
    this.selectedFile = f;
  }
  dismiss(id: number) {
    this.api.delete(`my-messages/letter/${id}`).subscribe({
      next: () => { this.toast.ok('نامه فقط از نمای شما حذف شد.'); if (this.open()?.id === id) this.closeOpen(); this.load(this.data()?.page || 1); },
      error: e => this.toast.error(e),
    });
  }
  create() {
    if (this.sending) return;
    this.errors = null;
    const file = this.selectedFile;
    this.sending = true;
    this.api.post('letters', { ...this.form, has_attachment: !!file }).subscribe({
      next: (r: any) => {
        if (!file) {
          this.sending = false;
          this.toast.ok(`نامه ${r.number} ارسال شد.`);
          this.closeForm();
          this.load(1);
          return;
        }
        const fd = new FormData();
        fd.append('file', file);
        this.http.post(`/api/letters/${r.id}/attachments`, fd).subscribe({
          next: () => {
            this.sending = false;
            this.toast.ok(`نامه ${r.number} با تصویر پیوست ارسال شد.`);
            this.closeForm();
            this.load(1);
          },
          error: (err: any) => {
            this.sending = false;
            this.toast.error(err, 'نامه ثبت شد اما آپلود تصویر انجام نشد.');
            this.closeForm();
            this.load(1);
          },
        });
      },
      error: e => { this.sending = false; this.errors = e.error?.errors; this.toast.error(e); },
    });
  }
  review(status: string) { this.api.post(`letters/${this.open().id}/review`, { status, note: this.note }).subscribe({ next: () => { this.toast.ok('نتیجه بررسی ثبت شد.'); this.closeOpen(); this.load(1); }, error: e => this.toast.error(e) }); }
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
  private autoSub = inject(AutoRefreshService).ticks$.pipe(takeUntilDestroyed()).subscribe(() => {
    if (this.form || this.decide) return;
    this.api.get('reviews', { ...this.f, page: this.data()?.page || 1 }).subscribe({ next: r => this.data.set(r), error: () => {} });
  });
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
  <div class="col-md-4"><label>جستجو</label><input class="form-control form-control-sm" [(ngModel)]="q" placeholder="عنوان، شرح، گزارش‌دهنده، تسک…"></div>
  <div class="col-md-3"><label>وضعیت</label><select class="form-select form-select-sm" [(ngModel)]="f.status" (change)="load(1)"><option value="">همه</option>@for (s of meta.list('followup_statuses'); track s.value) {<option [value]="s.value">{{ s.label }}</option>}</select></div>
  <div class="col-md-3"><label>اهمیت</label><select class="form-select form-select-sm" [(ngModel)]="f.severity" (change)="load(1)"><option value="">همه</option>@for (s of meta.list('severities'); track s.value) {<option [value]="s.value">{{ s.label }}</option>}</select></div>
</div>
<div class="row g-3">
  @for (x of filteredResults(); track x.id) {<div class="col-lg-6"><div class="card h-100 clickable-card sev-border-{{ x.severity }}" role="button" tabindex="0" (click)="openNotes(x)" (keydown.enter)="openNotes(x)" (keydown.space)="$event.preventDefault(); openNotes(x)" [attr.aria-label]="'باز کردن پیگیری: ' + x.title"><div class="card-body">
    <div class="d-flex justify-content-between"><b>{{ x.title }}</b><span><span class="badge sev-{{ x.severity }}">{{ x.severity_label }}</span> <app-badge [value]="'f-' + x.status" [label]="x.status_label" /></span></div>
    <div class="small text-muted mb-2">{{ x.created_by_name }} ({{ x.created_by_role }}) → {{ x.assigned_name || '—' }} · {{ x.created_at | fa }}@if (x.due_date) { · مهلت {{ x.due_date | fa }}}</div>
    @if (x.body) {<div class="small desc mb-2">{{ x.body }}</div>}
    <div class="small">@if (x.task_key) {<a class="mono ms-2" [routerLink]="['/tasks', x.task_key]" (click)="$event.stopPropagation()">{{ x.task_key }}</a>}@if (x.ticket_id) {<a class="mono" [routerLink]="['/tickets', x.ticket_id]" (click)="$event.stopPropagation()">{{ x.ticket_number }}</a>}</div>
    <div class="d-flex align-items-center justify-content-between mt-2 gap-2">
      <button class="btn btn-sm btn-light" (click)="$event.stopPropagation(); openNotes(x)"><i class="bi bi-chat-left-text"></i> پیگیری‌ها ({{ x.notes | fa }})</button>
      <button class="btn btn-sm btn-outline-danger" type="button" title="حذف پیگیری از نمای من" aria-label="حذف پیگیری از نمای من" (click)="$event.stopPropagation(); dismissMessage('followup', x.id)"><i class="bi bi-trash"></i></button>
    </div>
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
@if (notesFor) {<app-modal [title]="'پیگیری: ' + (notesFor.title || 'در حال بارگذاری')" (close)="closeNotes()">
  <div class="border rounded-3 p-3 mb-3">
    <div class="d-flex justify-content-between align-items-start gap-2 flex-wrap">
      <div><b>{{ notesFor.created_by_name || 'گزارش‌دهنده' }}</b>@if (notesFor.created_by_role) { <span class="text-muted">({{ notesFor.created_by_role }})</span>}
        @if (notesFor.created_at) {<div class="small text-muted">{{ notesFor.created_at | fa }}</div>}</div>
      <div class="d-flex align-items-center gap-2 flex-wrap">
        @if (notesFor.severity_label) {<span class="badge sev-{{ notesFor.severity }}">{{ notesFor.severity_label }}</span>}
        @if (notesFor.status_label) {<app-badge [value]="'f-' + notesFor.status" [label]="notesFor.status_label" />}
      </div>
    </div>
    @if (notesFor.body) {<div class="mt-3"><b class="small">شرح اولیه درخواست</b><div class="desc mt-1">{{ notesFor.body }}</div></div>}
    <div class="small text-muted mt-3">
      @if (notesFor.task_key) {<div>بخش مرتبط: تسک <a class="mono" [routerLink]="['/tasks', notesFor.task_key]">{{ notesFor.task_key }}@if (notesFor.task_title) { · {{ notesFor.task_title }}}</a></div>}
      @if (notesFor.ticket_id) {<div>بخش مرتبط: تیکت <a [routerLink]="['/tickets', notesFor.ticket_id]">{{ notesFor.ticket_number }}@if (notesFor.ticket_subject) { · {{ notesFor.ticket_subject }}}</a></div>}
      @if (!notesFor.task_key && !notesFor.ticket_id) {<div>بخش مرتبط: اطلاع‌رسانی مدیریتی</div>}
      <div>مسئول پیگیری: {{ notesFor.assigned_name || '—' }}@if (notesFor.assigned_role) { ({{ notesFor.assigned_role }})}</div>
      @if (notesFor.due_date) {<div>مهلت پیگیری: {{ notesFor.due_date | fa }}</div>}
    </div>
  </div>
  @if (notesLoading) {<div class="small text-muted py-2">در حال بارگذاری گفتگو…</div>}
  @else {<div class="timeline mb-3">@for (n of notes; track n.id) {<div class="it"><div class="d-flex justify-content-between align-items-start"><div><b>{{ n.author || 'کاربر حذف‌شده' }}</b>@if (n.author_role) { <span class="text-muted">({{ n.author_role }})</span>} · <span class="text-muted">{{ n.created_at | fa }}</span></div><button class="btn btn-sm btn-outline-danger" type="button" title="حذف از نمای من" aria-label="حذف پیگیری از نمای من" (click)="dismissMessage('followup_note', n.id)"><i class="bi bi-trash"></i></button></div><div class="desc">{{ n.body }}</div></div>} @empty {<div class="small text-muted">هنوز پاسخی در این گفتگو ثبت نشده است.</div>}</div>}
  <label class="form-label small">پاسخ به گزارش‌دهنده یا شرح اقدام</label>
  <textarea class="form-control mb-2" rows="3" [(ngModel)]="note" placeholder="پاسخ یا اقدام انجام‌شده را بنویسید"></textarea>
  <div class="d-flex gap-2 flex-wrap"><select class="form-select form-select-sm" style="max-width:200px" [(ngModel)]="noteStatus"><option value="">بدون تغییر وضعیت</option>@for (s of meta.list('followup_statuses'); track s.value) {<option [value]="s.value">{{ s.label }}</option>}</select>
  <button class="btn btn-primary btn-sm" [disabled]="savingNote || notesLoading" (click)="addNote()">ثبت پاسخ / وضعیت</button></div></app-modal>}`,
})
export class Followups implements OnInit {
  private api = inject(ApiService); private toast = inject(ToastService); private route = inject(ActivatedRoute); private router = inject(Router);
  meta = inject(MetaService);
  data = signal<any>(null); f: any = { status: '', severity: '' }; q = ''; form: any = null; managers: any[] = [];
  filteredResults() {
    const list = this.data()?.results || [];
    const query = this.q.trim().toLowerCase();
    if (!query) return list;
    return list.filter((x: any) => `${x.title || ''} ${x.body || ''} ${x.created_by_name || ''} ${x.assigned_name || ''} ${x.task_key || ''} ${x.ticket_number || ''}`.toLowerCase().includes(query));
  }
  notesFor: any = null; notes: any[] = []; note = ''; noteStatus = ''; savingNote = false; notesLoading = false;
  private autoSub = inject(AutoRefreshService).ticks$.pipe(takeUntilDestroyed()).subscribe(() => {
    if (this.form || this.notesFor || this.savingNote) return;
    this.api.get('followups', { ...this.f, page: this.data()?.page || 1 }).subscribe({ next: r => this.data.set(r), error: () => {} });
  });
  ngOnInit() {
    this.meta.load();
    const qp0 = this.route.snapshot.queryParamMap;
    this.f.status = qp0.get('status') || ''; this.f.severity = qp0.get('severity') || '';
    this.load(1);
    this.api.get('people', { role: ['org_manager', 'project_manager', 'supervisor'] }).subscribe({ next: p => this.managers = p || [], error: () => {} });
    const qp = this.route.snapshot.queryParamMap;
    if (qp.get('task') || qp.get('ticket')) this.openForm(qp.get('title') || '', qp.get('task') || '', +(qp.get('ticket') || 0));
    const openID = Number(qp.get('open') || 0);
    if (openID > 0) this.openNotes({ id: openID }, false);
  }
  load(p: number) { this.api.get('followups', { ...this.f, page: p }).subscribe({ next: r => this.data.set(r), error: e => this.toast.error(e) }); }
  openForm(title = '', task = '', ticket = 0) { this.form = { title, body: '', severity: 'high', assigned_to: 0, task_key: task, ticket_id: ticket, due_date: '' }; }
  create() {
    if (!(this.form?.title || '').trim()) { this.toast.error('عنوان اطلاع‌رسانی را وارد کنید.'); return; }
    this.api.post('followups', this.form).subscribe({ next: () => { this.toast.ok('به مدیریت اطلاع داده شد.'); this.form = null; this.load(1); }, error: e => this.toast.error(e) });
  }
  openNotes(x: any, updateUrl = true) {
    const id = Number(x?.id);
    if (!id) return;
    this.notesFor = { id, ...x }; this.note = ''; this.noteStatus = ''; this.notes = []; this.notesLoading = true;
    if (updateUrl && Number(this.route.snapshot.queryParamMap.get('open') || 0) !== id) {
      this.router.navigate([], { relativeTo: this.route, queryParams: { open: id }, queryParamsHandling: 'merge', replaceUrl: true });
    }
    this.loadNotes(id);
  }
  closeNotes() {
    this.notesFor = null; this.notes = []; this.note = ''; this.noteStatus = ''; this.notesLoading = false;
    if (this.route.snapshot.queryParamMap.has('open')) {
      this.router.navigate([], { relativeTo: this.route, queryParams: { open: null }, queryParamsHandling: 'merge', replaceUrl: true });
    }
  }
  private loadNotes(id: number) {
    this.notesLoading = true;
    this.api.get(`followups/${id}`).subscribe({
      next: (r: any) => {
        this.notesLoading = false;
        if (this.notesFor?.id !== id) return;
        this.notesFor = r?.followup || this.notesFor;
        this.notes = r?.notes || [];
      },
      error: e => {
        this.notesLoading = false;
        if (this.notesFor?.id === id) { this.notesFor = null; this.toast.error(e); }
      },
    });
  }
  addNote() {
    if (!this.notesFor?.id || this.savingNote) return;
    const body = (this.note || '').trim();
    if (!body && !this.noteStatus) { this.toast.error('متن پیگیری یا وضعیت جدید را وارد کنید.'); return; }
    this.savingNote = true;
    const target = this.notesFor;
    const statusChanged = !!this.noteStatus && this.noteStatus !== target.status;
    this.api.post(`followups/${target.id}/notes`, { body, status: this.noteStatus }).subscribe({
      next: () => {
        this.savingNote = false;
        this.toast.ok(statusChanged ? 'پاسخ و وضعیت پیگیری ثبت شد.' : 'پاسخ برای گزارش‌دهنده ثبت شد.');
        this.note = ''; this.noteStatus = '';
        this.loadNotes(target.id);
        this.load(this.data()?.page || 1);
      },
      error: e => { this.savingNote = false; this.toast.error(e); },
    });
  }
  dismissMessage(kind: string, id: number) {
    this.api.delete(`my-messages/${kind}/${id}`).subscribe({
      next: () => {
        this.toast.ok(kind === 'followup' ? 'پیگیری فقط از نمای شما حذف شد.' : 'پیام فقط از نمای شما حذف شد.');
        if (this.notesFor?.id) this.loadNotes(this.notesFor.id);
        this.load(this.data()?.page || 1);
      },
      error: e => this.toast.error(e),
    });
  }
}