import { Component, OnInit, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { FormsModule } from '@angular/forms';
import { Router, RouterLink } from '@angular/router';
import { ApiService } from '../core/api.service';
import { AuthService } from '../core/auth.service';
import { AutoRefreshService } from '../core/auto-refresh.service';
import { DialogService } from '../core/dialog.service';
import { ToastService } from '../core/toast.service';
import { FaPipe } from '../shared/pipes';
import { Badge, Due, Modal, Pager, Stars } from '../shared/ui';

// A small, focused workbench for the four manager roles: refer and rate a task in one place.
@Component({
  selector: 'app-task-store',
  imports: [FormsModule, RouterLink, Badge, Due, Pager, Stars, FaPipe, Modal],
  template: `
<div class="page-head"><div><h1>انبار تسک</h1>
  <div class="sub">ارجاع تسک به فرد یا واحد و مشاهده امتیاز ستاره تسک — مخصوص مدیر ارشد، مدیر ناظر، مدیر سازمان و اسکرام مستر</div></div></div>

<div class="filter-box row g-2 align-items-end mb-3">
  <div class="col-md-4"><label>جستجو (کلید یا عنوان)</label><div class="input-group input-group-sm"><input class="form-control" [(ngModel)]="f.q" (keyup.enter)="apply()" placeholder="مثلاً: CRM-12"><button type="button" class="btn btn-primary" (click)="apply()">اعمال</button></div></div>
  <div class="col-md-2"><label>وضعیت</label><select class="form-select form-select-sm" [(ngModel)]="f.status" (change)="apply()"><option value="">همه</option><option value="new">جدید</option><option value="todo">آماده انجام</option><option value="in_progress">در حال انجام</option><option value="review">بازبینی</option><option value="done">انجام‌شده</option></select></div>
  <div class="col-md-2"><label>موقعیت</label><select class="form-select form-select-sm" [(ngModel)]="f.state" (change)="apply()"><option value="">همه</option><option value="unassigned">بدون مسئول</option><option value="inbox">در کارتابل من</option></select></div>
  <div class="col-md-2"><label>ستاره تسک</label><select class="form-select form-select-sm" [(ngModel)]="f.rating" (change)="apply()"><option value="">همه</option><option value="5">۵ ستاره</option><option value="4">۴ ستاره</option><option value="3">۳ ستاره</option><option value="2">۲ ستاره</option><option value="1">۱ ستاره</option></select></div>
  <div class="col-md-2"><button class="btn btn-sm btn-primary w-100" (click)="apply()">جستجو</button></div>
</div>

@if (selectedCount() > 0) {
<div class="alert alert-secondary d-flex flex-wrap gap-2 align-items-center mb-3">
  <b>{{ selectedCount() | fa }}</b> <span>تسک انتخاب شده</span>
  <div class="d-flex flex-wrap gap-2 align-items-center ms-auto">
    <input class="form-control form-control-sm" style="width:180px" [(ngModel)]="bulkCategory" placeholder="دسته‌بندی جدید">
    <select class="form-select form-select-sm" style="width:170px" [(ngModel)]="bulkStatus">
      <option value="">تغییر وضعیت...</option>
      <option value="new">جدید</option>
      <option value="todo">آماده انجام</option>
      <option value="in_progress">در حال انجام</option>
      <option value="review">بازبینی</option>
      <option value="done">انجام‌شده</option>
      <option value="rejected">رد شده</option>
    </select>
    <button class="btn btn-sm btn-outline-primary" (click)="bulkUpdate()" [disabled]="busy"><i class="bi bi-check2-square ms-1"></i>اعمال تغییر گروهی</button>
    @if (auth.is('super_admin')) {<button class="btn btn-sm btn-outline-danger" (click)="bulkDelete()" [disabled]="busy"><i class="bi bi-trash3 ms-1"></i>حذف انتخاب‌شده‌ها</button>}
    <button class="btn btn-sm btn-light" (click)="clearSelection()">لغو انتخاب</button>
  </div>
</div>}

@if (data(); as d) {
<div class="card"><div class="table-responsive"><table class="table table-hover mb-0"><thead><tr>
  <th style="width:36px"><input type="checkbox" class="form-check-input" [checked]="allSelectedOnPage()" (change)="toggleAll($any($event.target).checked)" title="انتخاب همه"></th>
  <th>تسک</th><th>وضعیت</th><th>امتیاز تسک</th><th>آخرین ارجاع</th><th>کارتابل گیرنده</th><th>اقدام</th>
</tr></thead><tbody>
  @for (t of d.results; track t.id) {<tr class="clickable-row" [class.table-active]="isSelected(t.key)" role="link" tabindex="0" [attr.aria-label]="'باز کردن تسک ' + t.key" (click)="openTask(t, $event)" (keydown.enter)="openTask(t, $event)" (keydown.space)="$event.preventDefault(); openTask(t, $event)">
    <td (click)="$event.stopPropagation()"><input type="checkbox" class="form-check-input" [checked]="isSelected(t.key)" (change)="toggleOne(t.key, $any($event.target).checked)"></td>
    <td><a class="mono text-muted ms-1" [routerLink]="['/tasks', t.key]">{{ t.key }}</a><a class="text-dark d-block" [routerLink]="['/tasks', t.key]">{{ t.title }}</a>
      <small class="text-muted">{{ t.creator || '—' }} @if (t.assignee) { • مسئول: {{ t.assignee }}} @if (t.unit) { • {{ t.unit }}}</small></td>
    <td><app-badge [value]="t.status" [label]="t.status_label" /><div class="small mt-1"><app-due [t]="t" /></div></td>
    <td>@if (t.rating) {<app-stars [value]="t.rating" [attr.title]="'امتیاز تعیین‌شده توسط ایجادکننده'" />} @else {<span class="text-muted small">امتیاز نشده</span>}</td>
    <td class="small">@if (t.last_referral_to || t.last_referral_unit) {<b>{{ t.last_referral_to || t.last_referral_unit }}</b><div class="text-muted">{{ t.last_referral_at | fa }}</div>} @else {<span class="text-muted">—</span>}</td>
    <td>@if (t.reached_inbox) {<span class="badge bg-success-subtle text-success"><i class="bi bi-check2-circle ms-1"></i>در کارتابل گیرنده</span>} @else {<span class="badge bg-secondary-subtle text-secondary">ارجاع نشده / در جریان</span>}</td>
    <td class="text-nowrap">
      @if (t.can_refer) {<button class="btn btn-sm btn-outline-primary ms-1" (click)="$event.stopPropagation(); openRefer(t)"><i class="bi bi-signpost-split ms-1"></i>ارجاع</button>}
      <a class="btn btn-sm btn-light ms-1" [routerLink]="['/tasks', t.key, 'edit']" (click)="$event.stopPropagation()" title="ویرایش"><i class="bi bi-pencil"></i></a>
    </td></tr>}
    @empty {<tr><td colspan="7" class="text-center text-muted py-4">تسکی یافت نشد.</td></tr>}
</tbody></table></div><app-pager [page]="d.page" [pages]="d.pages" [count]="d.count" (go)="go($event)" /></div>
} @else {<div class="text-center text-muted py-5"><span class="spinner-border"></span></div>}

@if (referOpen()) {
<app-modal [title]="'ارجاع تسک ' + refTask?.key" (close)="referOpen.set(false)" width="600px">
  <label class="form-label">واحد (اختیاری)</label>
  <select class="form-select form-select-sm mb-3" [(ngModel)]="ref.to_unit" (change)="onUnitChange()">
    <option [ngValue]="0">— بدون واحد —</option>
    @for (u of targets().units; track u.id) {<option [ngValue]="u.id">{{ u.name }}</option>}
  </select>
  <label class="form-label">گیرنده</label>
  <div class="pick-wrap">
    <div class="input-group input-group-sm">
      <input class="form-control" [(ngModel)]="pickQ" (focus)="showPick = true" (input)="onPickType()" placeholder="نام فرد را بنویسید یا از فهرست انتخاب کنید">
      @if (selPerson) {<button class="btn btn-outline-secondary" type="button" (click)="clearPerson()"><i class="bi bi-x-lg"></i></button>}
      <button class="btn btn-outline-secondary" type="button" (click)="showPick = !showPick"><i class="bi bi-chevron-down"></i></button>
    </div>
    @if (showPick) {<div class="pick-list">
      @for (p of filteredPeople(); track p.id) {<button type="button" [class.sel]="selPerson?.id === p.id" (click)="choosePerson(p)"><b>{{ p.name }}</b><span class="u"> · {{ p.role_label }}@if (p.unit) { · {{ p.unit }}} · {{ p.open_tasks | fa }} تسک باز</span></button>}
      @empty {<div class="p-2 small text-muted">فردی یافت نشد.</div>}
    </div>}
  </div>
  @if (selPerson) {<div class="unit-hint mt-2">واحد گیرنده: <b>{{ selPerson.unit || 'بدون واحد' }}</b> — پس از ارجاع، تسک در کارتابل همین فرد قرار می گیرد.</div>}
  <label class="form-label mt-3">توضیح ارجاع</label><textarea class="form-control mb-3" rows="3" [(ngModel)]="ref.note" placeholder="چه کاری از گیرنده انتظار دارید؟"></textarea>
  <div class="d-flex gap-2 align-items-center"><button class="btn btn-primary" (click)="doRefer()" [disabled]="busy || (!ref.to_user && !ref.to_unit)">ارجاع به کارتابل</button>
    <span class="small text-muted">@if (selPerson) {به {{ selPerson.name }}} @else if (ref.to_unit) {به واحد انتخاب‌شده} @else {فرد یا واحد را انتخاب کنید}</span></div>
</app-modal>}`,
})
export class TaskStore implements OnInit {
  private api = inject(ApiService); private toast = inject(ToastService); private router = inject(Router); private dialog = inject(DialogService);
  auth = inject(AuthService);
  data = signal<any>(null); f: any = { q: '', status: '', state: '', rating: '' }; page = 1;
  referOpen = signal(false); targets = signal<any>({ people: [], units: [] }); refTask: any = null;
  ref: any = { to_user: 0, to_unit: 0, note: '' }; pickQ = ''; showPick = false; selPerson: any = null;
  busy = false;
  selected = signal<Set<string>>(new Set());
  bulkCategory = '';
  bulkStatus = '';
  private autoSub = inject(AutoRefreshService).ticks$.pipe(takeUntilDestroyed()).subscribe(() => {
    if (this.referOpen() || this.busy) return;
    this.api.get('task-store', { ...this.f, page: this.page }).subscribe({ next: r => { this.data.set(r); this.pruneSelection(); }, error: () => {} });
  });

  ngOnInit() { this.load(1); }
  load(p: number) {
    this.page = p;
    const params: any = { ...this.f, page: p };
    this.api.get('task-store', params).subscribe({ next: r => { this.data.set(r); this.pruneSelection(); }, error: e => this.toast.error(e) });
  }
  apply() { this.selected.set(new Set()); this.load(1); }
  go(p: number) { this.page = p; this.load(p); }
  openTask(task: any, event: Event) {
    const target = event.target as HTMLElement;
    if (target.closest('a,button,input,label')) return;
    this.router.navigate(['/tasks', task.key]);
  }
  selectedCount() { return this.selected().size; }
  isSelected(key: string) { return this.selected().has(key); }
  toggleOne(key: string, checked: boolean) {
    const next = new Set(this.selected());
    if (checked) next.add(key); else next.delete(key);
    this.selected.set(next);
  }
  allVisibleKeys(): string[] { return (this.data()?.results || []).map((t: any) => t.key); }
  allSelectedOnPage() { const keys = this.allVisibleKeys(); return keys.length > 0 && keys.every(k => this.selected().has(k)); }
  toggleAll(checked: boolean) {
    const next = new Set(this.selected());
    for (const k of this.allVisibleKeys()) { if (checked) next.add(k); else next.delete(k); }
    this.selected.set(next);
  }
  pruneSelection() {
    const visible = new Set(this.allVisibleKeys());
    // keep selections across pages only if still visible? keep all; no-op
    if (!visible.size && !this.selected().size) return;
  }
  clearSelection() { this.selected.set(new Set()); this.bulkCategory = ''; this.bulkStatus = ''; }
  selectedKeys(): string[] { return Array.from(this.selected()); }
  async bulkDelete() {
    const keys = this.selectedKeys();
    if (!keys.length || this.busy) return;
    if (!await this.dialog.confirm(`حذف ${keys.length} تسک انتخاب‌شده؟ این کار تسک‌ها و فایل‌های پیوست‌شان را حذف می‌کند و برگشت‌پذیر نیست.`, { title: 'حذف گروهی تسک‌ها', okText: 'حذف' })) return;
    this.busy = true;
    this.api.post('task-store/bulk-delete', { keys }).subscribe({
      next: (r: any) => { this.busy = false; this.toast.ok(r?.detail || 'تسک‌ها حذف شدند.'); this.clearSelection(); this.load(this.page); },
      error: e => { this.busy = false; this.toast.error(e, 'حذف گروهی انجام نشد.'); },
    });
  }
  bulkUpdate() {
    const keys = this.selectedKeys();
    if (!keys.length || this.busy) return;
    const body: any = { keys };
    if (this.bulkCategory.trim()) body.category = this.bulkCategory.trim();
    if (this.bulkStatus) body.status = this.bulkStatus;
    if (!body.category && !body.status) { this.toast.show('یک تغییر انتخاب کنید (دسته‌بندی یا وضعیت).', 'warning'); return; }
    this.busy = true;
    this.api.post('task-store/bulk-update', body).subscribe({
      next: (r: any) => { this.busy = false; this.toast.ok(r?.detail || 'تغییرات گروهی ذخیره شد.'); this.clearSelection(); this.load(this.page); },
      error: e => { this.busy = false; this.toast.error(e, 'تغییر گروهی انجام نشد.'); },
    });
  }

  openRefer(t: any) {
    this.refTask = t; this.ref = { to_user: 0, to_unit: 0, note: '' };
    this.pickQ = ''; this.showPick = false; this.selPerson = null;
    this.api.get(`tasks/${t.key}/refer-targets`).subscribe({
      next: r => { this.targets.set(r); this.referOpen.set(true); },
      error: e => this.toast.error(e),
    });
  }
  onUnitChange() { this.ref.to_user = 0; this.selPerson = null; this.pickQ = ''; }
  onPickType() {
    this.showPick = true;
    if (this.selPerson && this.pickQ !== this.selPerson.name) { this.selPerson = null; this.ref.to_user = 0; }
  }
  filteredPeople() {
    const q = (this.pickQ || '').trim();
    const all = this.targets().people || [];
    const unit = +this.ref.to_unit || 0;
    const scoped = unit ? all.filter((p: any) => +p.unit_id === unit) : all;
    const hit = scoped.filter((p: any) => !q || (p.name || '').includes(q) || (p.username || '').includes(q));
    return (hit.length ? hit : all.filter((p: any) => q && (p.name || '').includes(q))).slice(0, 60);
  }
  choosePerson(p: any) {
    this.selPerson = p; this.ref.to_user = p.id; this.ref.to_unit = +p.unit_id || this.ref.to_unit;
    this.pickQ = p.name; this.showPick = false;
  }
  clearPerson() { this.selPerson = null; this.ref.to_user = 0; this.pickQ = ''; }
  doRefer() {
    if (!this.ref.to_user && !this.ref.to_unit) return;
    this.busy = true;
    this.api.post(`tasks/${this.refTask.key}/refer`, this.ref).subscribe({
      next: () => { this.busy = false; this.referOpen.set(false); this.toast.ok('تسک به کارتابل گیرنده ارجاع شد.'); this.load(this.page); },
      error: e => { this.busy = false; this.toast.error(e); },
    });
  }
}
