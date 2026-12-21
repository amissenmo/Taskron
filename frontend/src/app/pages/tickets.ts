import { Component, Input, OnInit, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { FormsModule } from '@angular/forms';
import { ActivatedRoute, Router, RouterLink } from '@angular/router';
import { ApiService } from '../core/api.service';
import { AuthService } from '../core/auth.service';
import { AutoRefreshService } from '../core/auto-refresh.service';
import { MetaService } from '../core/meta.service';
import { ToastService } from '../core/toast.service';
import { AgentPanel } from '../shared/agent-panel';
import { JDateInput } from '../shared/jdate-input';
import { FaPipe } from '../shared/pipes';
import { Badge, ExcelButton, FieldError, Loading, Modal, Pager, Stars } from '../shared/ui';

@Component({
  selector: 'app-tickets', imports: [FormsModule, RouterLink, Badge, ExcelButton, Pager, JDateInput, FaPipe, Stars],
  template: `
<div class="page-head"><div><h1>تیکت‌های پشتیبانی</h1><div class="sub">{{ (data()?.count ?? 0) | fa }} تیکت</div></div>
  <div class="d-flex gap-2"><app-excel path="tickets" [params]="f" />
  @if (canCreate) {<a class="btn btn-primary btn-sm" routerLink="/tickets/new"><i class="bi bi-plus-lg ms-1"></i>تیکت جدید</a>}</div></div>
<div class="filter-box">
  <div class="row g-2 align-items-end">
    <div class="col-lg-4"><label>جستجو</label><div class="input-group input-group-sm"><input class="form-control" [(ngModel)]="f.q" (keyup.enter)="load(1)" placeholder="شماره، موضوع، دسته…"><button type="button" class="btn btn-primary" (click)="load(1)">اعمال</button></div></div>
    <div class="col-lg-2 col-6"><label>وضعیت</label><select class="form-select form-select-sm" [(ngModel)]="f.status" (change)="load(1)"><option value="">همه</option>@for (s of meta.list('ticket_statuses'); track s.value) {<option [value]="s.value">{{ s.label }}</option>}</select></div>
    <div class="col-lg-2 col-6"><label>اولویت</label><select class="form-select form-select-sm" [(ngModel)]="f.priority" (change)="load(1)"><option value="">همه</option>@for (s of meta.list('priorities'); track s.value) {<option [value]="s.value">{{ s.label }}</option>}</select></div>
    <div class="col-lg-2 col-6"><label>از تاریخ</label><app-jdate [small]="true" [(ngModel)]="f.from" /></div>
    <div class="col-lg-2 col-6"><label>تا تاریخ</label><app-jdate [small]="true" [(ngModel)]="f.to" /></div>
  </div>
  <div class="d-flex gap-2 mt-2"><button class="btn btn-sm btn-primary" (click)="load(1)">اعمال</button>
    @if (auth.can('tickets_desk')) {<div class="btn-group btn-group-sm me-auto">
      @for (b of boxes; track b.v) {<button class="btn" [class.btn-secondary]="f.box === b.v" [class.btn-outline-secondary]="f.box !== b.v" (click)="f.box = b.v; load(1)">{{ b.l }}</button>}
    </div>}</div>
</div>
<div class="card"><div class="table-responsive"><table class="table table-hover mb-0"><thead><tr><th>شماره</th><th>موضوع</th>@if (!auth.is('customer')) {<th>مشتری</th>}<th>کارشناس</th><th>وضعیت</th><th>اولویت</th><th>تسک</th><th>رضایت</th><th>ایجاد</th></tr></thead><tbody>
  @for (k of data()?.results; track k.id) {<tr class="clickable-row" role="link" tabindex="0" [attr.aria-label]="'باز کردن تیکت ' + k.number" (click)="openTicket(k, $event)" (keydown.enter)="openTicket(k, $event)" (keydown.space)="$event.preventDefault(); openTicket(k, $event)">
    <td class="text-nowrap"><a class="mono" [routerLink]="['/tickets', k.id]">{{ k.number }}</a></td>
    <td><a class="text-dark" [routerLink]="['/tickets', k.id]">{{ k.subject }}</a>@if (k.category) {<span class="chip">{{ k.category }}</span>}</td>
    @if (!auth.is('customer')) {<td class="small">{{ k.customer }}<br><span class="text-muted">{{ k.company }}</span></td>}
    <td class="small">{{ k.assignee || '—' }}</td><td><app-badge [value]="'t-' + k.status" [label]="k.status_label" /></td>
    <td class="small pr-{{ k.priority }}">{{ k.priority_label }}</td><td>@if (k.task_key) {<a class="mono small" [routerLink]="['/tasks', k.task_key]">{{ k.task_key }}</a>}</td>
    <td>@if (k.rating) {<app-stars [value]="k.rating" />}</td><td class="small text-nowrap">{{ k.created_at | fa }}</td></tr>}
  @empty {<tr><td colspan="9" class="text-center text-muted py-4">تیکتی یافت نشد.</td></tr>}
</tbody></table></div>
<app-pager [page]="data()?.page" [pages]="data()?.pages" [count]="data()?.count" (go)="load($event)" /></div>`,
})
export class Tickets implements OnInit {
  private api = inject(ApiService); private toast = inject(ToastService); private route = inject(ActivatedRoute); private router = inject(Router);
  auth = inject(AuthService); meta = inject(MetaService);
  data = signal<any>(null); f: any = { q: '', status: '', priority: '', box: '', from: '', to: '' };
  boxes = [{ v: '', l: 'همه' }, { v: 'open', l: 'باز' }, { v: 'unassigned', l: 'بدون کارشناس' }, { v: 'mine', l: 'تیکت‌های من' }];
  get canCreate() { return !!this.auth.user(); }
  private autoSub = inject(AutoRefreshService).ticks$.pipe(takeUntilDestroyed()).subscribe(() => {
    this.api.get('tickets', { ...this.f, page: this.data()?.page || 1 }).subscribe({ next: r => this.data.set(r), error: () => {} });
  });
  ngOnInit() { this.meta.load(); this.f.box = this.route.snapshot.queryParamMap.get('box') || ''; this.load(1); }
  load(p: number) { this.api.get('tickets', { ...this.f, page: p }).subscribe({ next: r => this.data.set(r), error: e => this.toast.error(e) }); }
  openTicket(ticket: any, event: Event) {
    const target = event.target as HTMLElement;
    if (target.closest('a,button')) return;
    this.router.navigate(['/tickets', ticket.id]);
  }
}

@Component({
  selector: 'app-ticket-new', imports: [FormsModule, RouterLink, FieldError],
  template: `<div class="page-head"><div><h1>ثبت تیکت جدید</h1><div class="sub">کارشناسان پشتیبانی در اسرع وقت پاسخ می‌دهند.</div></div></div>
<div class="card" style="max-width:820px"><div class="card-body"><form (ngSubmit)="save()" class="row g-3">
  @if (err) {<div class="col-12"><div class="alert alert-danger py-2 small mb-0">{{ err }}</div></div>}
  @if (!auth.is('customer')) {<div class="col-md-6"><label class="form-label">مشتری (ثبت به نیابت — اختیاری)</label><select class="form-select" name="c" [(ngModel)]="m.customer_id"><option [ngValue]="0">ثبت برای خودم</option>@for (c of customers; track c.id) {<option [ngValue]="c.id">{{ c.name }}</option>}</select><app-ferr [errors]="errors" name="customer_id" /></div>}
  <div class="col-12"><label class="form-label">موضوع</label><input class="form-control" name="s" [(ngModel)]="m.subject"><app-ferr [errors]="errors" name="subject" /></div>
  <div class="col-md-4"><label class="form-label">دسته</label><input class="form-control" name="cat" [(ngModel)]="m.category" list="tcats" placeholder="پرداخت، ورود، گزارش…"><datalist id="tcats">@for (c of cats; track c.name) {<option [value]="c.name"></option>}</datalist></div>
  <div class="col-md-4"><label class="form-label">اولویت</label><select class="form-select" name="p" [(ngModel)]="m.priority">@for (s of meta.list('priorities'); track s.value) {<option [value]="s.value">{{ s.label }}</option>}</select></div>
  <div class="col-md-4"><label class="form-label">پروژه</label><select class="form-select" name="pr" [(ngModel)]="m.project_id"><option [ngValue]="0">—</option>@for (p of projects; track p.id) {<option [ngValue]="p.id">{{ p.name }}</option>}</select></div>
  <div class="col-12"><label class="form-label">شرح مشکل</label><textarea class="form-control" rows="6" name="b" [(ngModel)]="m.body"></textarea><app-ferr [errors]="errors" name="body" /></div>
  <div class="col-12 d-flex gap-2"><button class="btn btn-primary" [disabled]="busy">ثبت تیکت</button><a class="btn btn-light" routerLink="/tickets">انصراف</a></div>
</form></div></div>`,
})
export class TicketNew implements OnInit {
  private api = inject(ApiService); private router = inject(Router); private toast = inject(ToastService);
  auth = inject(AuthService); meta = inject(MetaService);
  m: any = { subject: '', body: '', category: '', priority: 'medium', project_id: 0, customer_id: 0 };
  customers: any[] = []; projects: any[] = []; cats: any[] = []; errors: any = null; err = ''; busy = false;
  ngOnInit() {
    this.meta.load();
    this.api.get('projects').subscribe({ next: p => this.projects = p || [], error: () => {} });
    this.api.get('tasks/categories').subscribe({ next: c => this.cats = c || [], error: () => {} });
    if (!this.auth.is('customer')) this.api.get('people', { role: 'customer' }).subscribe({ next: c => this.customers = c || [], error: () => {} });
  }
  save() {
    this.busy = true; this.errors = null; this.err = '';
    this.api.post('tickets', this.m).subscribe({
      next: (r: any) => { this.toast.ok(`تیکت ${r.number} ثبت شد.`); this.router.navigate(['/tickets', r.id]); },
      error: e => { this.busy = false; this.errors = e.error?.errors; this.err = e.error?.detail; },
    });
  }
}

@Component({
  selector: 'app-ticket-detail', imports: [FormsModule, RouterLink, Badge, Loading, AgentPanel, FaPipe, Stars, Modal],
  template: `
@if (d(); as d) {
@let k = d.ticket;
@let a = d.actions;
<div class="page-head"><div><div class="small text-muted"><a routerLink="/tickets">تیکت‌ها</a> / <span class="mono">{{ k.number }}</span></div><h1>{{ k.subject }}</h1>
  <div class="sub d-flex gap-2 align-items-center"><app-badge [value]="'t-' + k.status" [label]="k.status_label" /><span class="pr-{{ k.priority }}">اولویت {{ k.priority_label }}</span>@if (k.category) {<span class="chip">{{ k.category }}</span>}</div></div>
  <div class="d-flex gap-2 flex-wrap">
    @if (a?.to_task) {<button class="btn btn-sm btn-outline-primary" (click)="toTaskOpen = true"><i class="bi bi-arrow-left-right ms-1"></i>تبدیل به تسک و ارجاع</button>}
    @if (k.task_key) {<a class="btn btn-sm btn-light" [routerLink]="['/tasks', k.task_key]">تسک {{ k.task_key }}</a>}
    @if (a?.escalate) {<a class="btn btn-sm btn-light" routerLink="/followups" [queryParams]="{ticket: k.id, title: 'تیکت ' + k.number + ': ' + k.subject}"><i class="bi bi-flag"></i> اطلاع به مدیریت</a>}
    @if (a?.reopen) {<button class="btn btn-sm btn-outline-secondary" (click)="update({status: 'open'})">بازگشایی</button>}
  </div></div>
<div class="row g-4">
  <div class="col-lg-8">
    <div class="card mb-4"><div class="card-header d-flex justify-content-between"><span>{{ k.customer }} <small class="text-muted">{{ k.company }}</small></span><small class="text-muted">{{ k.created_at | fa }}</small></div><div class="card-body desc">{{ k.body }}</div></div>
    @for (m of d.messages; track m.id) {
      <div class="msg" [class.mine]="m.author_role === 'کاربر مشتری'" [class.internal]="m.internal">
        <div class="d-flex justify-content-between align-items-start small"><b>{{ m.author }} <span class="text-muted fw-normal">· {{ m.author_role }}</span>@if (m.internal) {<span class="badge bg-warning text-dark me-1">داخلی</span>}</b>
          <div class="d-flex align-items-center gap-2"><span class="text-muted">{{ m.created_at | fa }}</span><button class="btn btn-sm btn-outline-danger" type="button" title="حذف از نمای من" aria-label="حذف پیام از نمای من" (click)="dismissMessage('ticket_message', m.id)"><i class="bi bi-trash"></i></button></div>
        </div><div class="mt-1 desc">{{ m.body }}</div>
      </div>
    }
    @if (a?.reply || k.status !== 'closed') {<div class="card mt-3"><div class="card-body">
      <textarea class="form-control" rows="4" [(ngModel)]="reply" placeholder="پاسخ…"></textarea>
      <div class="d-flex justify-content-between align-items-center mt-2">
        @if (a?.internal) {<div class="form-check"><input class="form-check-input" type="checkbox" id="ti" [(ngModel)]="internal"><label class="form-check-label small" for="ti">یادداشت داخلی</label></div>} @else {<span></span>}
        <button class="btn btn-primary btn-sm" [disabled]="sending" (click)="send()">ارسال</button></div></div></div>}
    @if (a?.rate) {<div class="card mt-3 border-success"><div class="card-body"><b>از پاسخ‌گویی راضی بودید؟</b>
      <div class="my-2"><app-stars [value]="score" [editable]="true" (pick)="score = $event" /></div>
      <textarea class="form-control form-control-sm mb-2" rows="2" [(ngModel)]="rateComment" placeholder="نظر شما (اختیاری)"></textarea>
      <button class="btn btn-success btn-sm" [disabled]="!score" (click)="rate()">ثبت رضایت</button></div></div>}
    @if (k.rating) {<div class="small mt-3">رضایت مشتری: <app-stars [value]="k.rating" /></div>}
    @if (a?.internal) {<div class="mt-4"><app-agent targetType="ticket" [targetId]="k.id" /></div>}
  </div>
  <div class="col-lg-4">
    @if (a?.set_state) {<div class="card mb-4"><div class="card-header">مدیریت تیکت</div><div class="card-body">
      <label class="form-label small">کارشناس</label><select class="form-select form-select-sm mb-2" [(ngModel)]="assignee" (change)="update({assignee_id: +assignee})"><option [ngValue]="0">—</option>@for (p of staff; track p.id) {<option [ngValue]="p.id">{{ p.name }}</option>}</select>
      <label class="form-label small">وضعیت</label><select class="form-select form-select-sm mb-2" [ngModel]="k.status" (ngModelChange)="$event === 'closed' ? closeOpen = true : update({status: $event})">@for (s of a.statuses; track s.value) {<option [value]="s.value">{{ s.label }}</option>}</select>
      <label class="form-label small">اولویت</label><select class="form-select form-select-sm" [ngModel]="k.priority" (ngModelChange)="update({priority: $event})">@for (s of meta.list('priorities'); track s.value) {<option [value]="s.value">{{ s.label }}</option>}</select>
    </div></div>}
    <div class="card"><div class="card-body small"><dl class="row mb-0">
      <dt class="col-5">مشتری</dt><dd class="col-7">{{ k.customer }}</dd><dt class="col-5">کارشناس</dt><dd class="col-7">{{ k.assignee || '—' }}</dd>
      <dt class="col-5">پروژه</dt><dd class="col-7">{{ k.project || '—' }}</dd><dt class="col-5">اولین پاسخ</dt><dd class="col-7">{{ (k.first_response_at || '—') | fa }}</dd>
      <dt class="col-5">بسته شدن</dt><dd class="col-7">{{ (k.closed_at || '—') | fa }}</dd>
      @if (k.resolution) {<dt class="col-12 mt-2">راه‌حل</dt><dd class="col-12">{{ k.resolution }}</dd>}
    </dl></div></div>
  </div>
</div>
@if (closeOpen) {<app-modal title="بستن تیکت" (close)="closeOpen = false" width="540px">
  <p class="small">راه‌حل را بنویسید تا در پایگاه دانش ایجنت ذخیره شود (اگر خالی بماند، آخرین پاسخ شما ثبت می‌شود).</p>
  <textarea class="form-control mb-3" rows="4" [(ngModel)]="resolution"></textarea>
  <button class="btn btn-success" (click)="update({status: 'closed', resolution: resolution}); closeOpen = false">بستن تیکت</button></app-modal>}
@if (toTaskOpen) {<app-modal title="تبدیل تیکت به تسک" (close)="toTaskOpen = false" width="540px">
  <label class="form-label">ارجاع به</label><select class="form-select mb-3" [(ngModel)]="referTo"><option [ngValue]="0">ناظر پیش‌فرض</option>@for (p of referPeople; track p.id) {<option [ngValue]="p.id">{{ p.name }} · {{ p.role_label }}</option>}</select>
  <button class="btn btn-primary" (click)="toTask()">ایجاد تسک</button></app-modal>}
} @else {<app-loading />}`,
})
export class TicketDetail implements OnInit {
  @Input() id = '';
  private api = inject(ApiService); private toast = inject(ToastService); private router = inject(Router);
  auth = inject(AuthService); meta = inject(MetaService);
  d = signal<any>(null); reply = ''; internal = false; score = 0; rateComment = ''; assignee = 0; staff: any[] = [];
  closeOpen = false; resolution = ''; toTaskOpen = false; referTo = 0; referPeople: any[] = []; sending = false;
  private autoSub = inject(AutoRefreshService).ticks$.pipe(takeUntilDestroyed()).subscribe(() => {
    if (this.closeOpen || this.toTaskOpen || this.sending || this.reply.trim() || this.rateComment.trim()) return;
    this.load(true);
  });
  ngOnInit() {
    this.meta.load(); this.load();
    if (this.auth.can('tickets_desk')) {
      this.api.get('people', { role: ['support', 'supervisor'] }).subscribe({ next: p => this.staff = p || [], error: () => {} });
      this.api.get('people', { role: ['supervisor', 'project_manager'] }).subscribe({ next: p => this.referPeople = p || [], error: () => {} });
    }
  }
  load(silent = false) { this.api.get(`tickets/${this.id}`).subscribe({ next: (r: any) => { this.d.set(r); this.assignee = r.ticket.assignee_id || 0; }, error: e => { if (!silent) this.toast.error(e); } }); }
  send() {
    if (!this.reply.trim() || this.sending) return;
    this.sending = true;
    this.api.post(`tickets/${this.id}/messages`, { body: this.reply, internal: this.internal }).subscribe({
      next: () => { this.sending = false; this.reply = ''; this.internal = false; this.load(); },
      error: e => { this.sending = false; this.toast.error(e); },
    });
  }
  dismissMessage(kind: string, id: number) {
    this.api.delete(`my-messages/${kind}/${id}`).subscribe({
      next: () => { this.toast.ok('پیام فقط از نمای شما حذف شد.'); this.load(); },
      error: e => this.toast.error(e),
    });
  }
  update(body: any) { this.api.patch(`tickets/${this.id}`, body).subscribe({ next: () => { this.toast.ok('به‌روز شد.'); this.load(); }, error: e => this.toast.error(e) }); }
  rate() { this.api.post('satisfaction', { target_type: 'ticket', target_id: +this.id, score: this.score, comment: this.rateComment }).subscribe({ next: (r: any) => { this.toast.ok(r.detail); this.load(); }, error: e => this.toast.error(e) }); }
  toTask() {
    const k = this.d().ticket;
    this.api.post('tasks', { title: k.subject, description: k.body, category: k.category, priority: k.priority, type: 'support', ticket_id: k.id, project_id: k.project_id || 0, refer_to_id: this.referTo })
      .subscribe({ next: (r: any) => { this.toast.ok(`تسک ${r.key} ایجاد و ارجاع شد.`); this.router.navigate(['/tasks', r.key]); }, error: e => this.toast.error(e) });
  }
}

// ---------------------------------------------------------------- mail
@Component({
  selector: 'app-mail', imports: [FormsModule, RouterLink, Pager, Modal, FaPipe, FieldError],
  template: `
<div class="page-head"><div><h1>پیام‌ها و ایمیل‌ها</h1><div class="sub">{{ (data()?.unread ?? 0) | fa }} پیام خوانده‌نشده</div></div>
  <button class="btn btn-primary btn-sm" (click)="compose()"><i class="bi bi-pencil-square ms-1"></i>پیام جدید</button></div>
<div class="d-flex gap-2 mb-3 flex-wrap">
  <div class="btn-group btn-group-sm">@for (b of boxes; track b.v) {<button class="btn" [class.btn-secondary]="box === b.v" [class.btn-outline-secondary]="box !== b.v" (click)="box = b.v; load(1)">{{ b.l }}</button>}</div>
  <div class="input-group input-group-sm" style="max-width:340px"><input class="form-control" [(ngModel)]="q" (keyup.enter)="load(1)" placeholder="جستجو در پیام‌ها"><button type="button" class="btn btn-primary" (click)="load(1)">اعمال</button></div>
</div>
<div class="row g-3">
  <div class="col-lg-5"><div class="card"><div class="list-group list-group-flush">
    @for (m of data()?.results; track m.id) {<div class="list-group-item d-flex gap-2 align-items-start" [class.active-mail]="open()?.mail?.id === m.id" [class.fw-bold]="box === 'inbox' && !m.read_at">
      <a class="list-group-item-action flex-grow-1" (click)="view(m.id)" href="javascript:void(0)">
        <div class="d-flex justify-content-between small"><span>{{ box === 'sent' ? 'به: ' + m.to_name : m.from_name }}</span><span class="text-muted">{{ m.created_at | fa }}</span></div>
        <div>{{ m.subject }}</div><div class="small text-muted text-truncate">{{ m.preview }}</div>
      </a><button class="btn btn-sm btn-outline-danger" type="button" title="حذف پیام از نمای من" aria-label="حذف پیام از نمای من" (click)="dismissMessage('mail', m.id)"><i class="bi bi-trash"></i></button>
    </div>}
    @empty {<div class="p-4 text-center text-muted">پیامی نیست.</div>}
  </div><app-pager [page]="data()?.page" [pages]="data()?.pages" [count]="data()?.count" (go)="load($event)" /></div></div>
  <div class="col-lg-7">@if (open(); as o) {<div class="card"><div class="card-header d-flex justify-content-between"><span>{{ o.mail.subject }}</span>
    <div class="d-flex gap-2"><button class="btn btn-sm btn-light" (click)="compose(o.mail)"><i class="bi bi-reply"></i> پاسخ</button><button class="btn btn-sm btn-light" title="بایگانی" (click)="archive(o.mail.id)"><i class="bi bi-archive"></i></button><button class="btn btn-sm btn-outline-danger" title="حذف از نمای من" aria-label="حذف پیام از نمای من" (click)="dismissMessage('mail', o.mail.id)"><i class="bi bi-trash"></i></button></div></div>
    <div class="card-body"><div class="small text-muted mb-3">از {{ o.mail.from_name }} ({{ o.mail.from_role }}) به {{ o.mail.to_name }} · {{ o.mail.created_at | fa }}@if (o.mail.ticket_id) { · <a [routerLink]="['/tickets', o.mail.ticket_id]">تیکت مرتبط</a>}</div>
    <div class="desc">{{ o.mail.body }}</div>
    @for (t of o.thread; track t.id) {<hr><div class="d-flex justify-content-between align-items-start"><div class="small text-muted">{{ t.from_name }} · {{ t.created_at | fa }}</div><button class="btn btn-sm btn-outline-danger" title="حذف از نمای من" aria-label="حذف پیام از نمای من" (click)="dismissMessage('mail', t.id)"><i class="bi bi-trash"></i></button></div><div class="desc">{{ t.body }}</div>}</div></div>}
    @else {<div class="card card-body text-muted text-center py-5">پیامی را برای مشاهده انتخاب کنید.</div>}</div>
</div>
@if (form) {<app-modal title="پیام جدید" (close)="form = null">
  @if (err) {<div class="alert alert-danger py-2 small">{{ err }}</div>}
  <label class="form-label">گیرنده</label><select class="form-select mb-2" [(ngModel)]="form.to_id"><option [ngValue]="0">انتخاب کنید</option>@for (p of people; track p.id) {<option [ngValue]="p.id">{{ p.name }} · {{ p.role_label }}</option>}</select><app-ferr [errors]="errors" name="to_id" />
  <label class="form-label mt-2">موضوع <span class="text-danger">*</span></label><input class="form-control mb-1" [(ngModel)]="form.subject"><app-ferr [errors]="errors" name="subject" />
  <label class="form-label mt-2">متن <span class="text-danger">*</span></label><textarea class="form-control mb-1" rows="7" [(ngModel)]="form.body"></textarea><app-ferr [errors]="errors" name="body" />
  <div class="mt-3"><button class="btn btn-primary" (click)="sendMail()">ارسال</button></div></app-modal>}`,
})
export class Mail implements OnInit {
  private api = inject(ApiService); private toast = inject(ToastService); private route = inject(ActivatedRoute);
  data = signal<any>(null); open = signal<any>(null); box = 'inbox'; q = '';
  boxes = [{ v: 'inbox', l: 'دریافتی' }, { v: 'sent', l: 'ارسالی' }, { v: 'archive', l: 'بایگانی' }];
  form: any = null; people: any[] = []; errors: any = null; err = '';
  private autoSub = inject(AutoRefreshService).ticks$.pipe(takeUntilDestroyed()).subscribe(() => {
    if (this.form) return;
    this.api.get('mail', { box: this.box, q: this.q, page: this.data()?.page || 1 }).subscribe({ next: r => this.data.set(r), error: () => {} });
    const openId = this.open()?.mail?.id;
    if (openId) this.api.get(`mail/${openId}`).subscribe({ next: r => this.open.set(r), error: () => {} });
  });
  ngOnInit() {
    this.load(1);
    this.api.get('people').subscribe({ next: p => this.people = p || [], error: () => {} });
    const id = Number(this.route.snapshot.paramMap.get('id'));
    if (id) this.view(id);
  }
  load(p: number) { this.api.get('mail', { box: this.box, q: this.q, page: p }).subscribe({ next: r => this.data.set(r), error: e => this.toast.error(e) }); }
  view(id: number) {
    this.api.get(`mail/${id}`).subscribe({
      next: r => { this.open.set(r); this.load(this.data()?.page || 1); },
      error: e => { this.open.set(null); this.toast.error(e); },
    });
  }
  compose(reply?: any) {
    this.errors = null; this.err = '';
    this.form = reply
      ? { to_id: reply.from_id || reply.to_id || 0, subject: 'پاسخ: ' + reply.subject, body: '', parent_id: reply.parent_id || reply.id }
      : { to_id: 0, subject: '', body: '' };
  }
  sendMail() {
    this.errors = null; this.err = '';
    const errs: any = {};
    if (!this.form.to_id) errs.to_id = ['گیرنده را انتخاب کنید.'];
    if (!String(this.form.subject || '').trim()) errs.subject = ['موضوع پیام الزامی است.'];
    if (!String(this.form.body || '').trim()) errs.body = ['متن پیام الزامی است.'];
    if (Object.keys(errs).length) {
      this.errors = errs;
      this.err = 'لطفاً فیلدهای الزامی را تکمیل کنید.';
      return;
    }
    this.api.post('mail', this.form).subscribe({
      next: () => { this.toast.ok('پیام ارسال شد.'); this.form = null; this.load(1); },
      error: e => { this.errors = e.error?.errors; this.err = e.error?.detail; },
    });
  }
  archive(id: number) { this.api.post(`mail/${id}/archive`, {}).subscribe({ next: () => { this.open.set(null); this.load(1); }, error: e => this.toast.error(e) }); }
  dismissMessage(kind: string, id: number) {
    this.api.delete(`my-messages/${kind}/${id}`).subscribe({
      next: () => {
        this.toast.ok('پیام فقط از نمای شما حذف شد.');
        if (this.open()?.mail?.id === id) this.open.set(null);
        this.load(this.data()?.page || 1);
      },
      error: e => this.toast.error(e),
    });
  }
}