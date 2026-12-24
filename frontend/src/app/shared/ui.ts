import { Component, EventEmitter, Input, Output, inject } from '@angular/core';
import { RouterLink } from '@angular/router';
import { ApiService, Params } from '../core/api.service';
import { ToastService } from '../core/toast.service';
import { FaPipe } from './pipes';

@Component({ selector: 'app-badge', template: `<span class="badge-st st-{{ value }}">{{ label || value }}</span>` })
export class Badge { @Input() value = ''; @Input() label: string | null = ''; }

@Component({
  selector: 'app-due', imports: [FaPipe],
  template: `@if (t?.due_date) {<span [class.due-over]="t.is_overdue">{{ t.due_date | fa }}@if (t.is_overdue) {<small> ({{ t.overdue_days | fa }} روز تأخیر)</small>}</span>} @else {<span class="text-muted">—</span>}`,
})
export class Due { @Input() t: any; }

@Component({
  selector: 'app-excel',
  template: `<button type="button" class="btn btn-excel btn-sm" [disabled]="busy || disabled" [attr.title]="disabled ? 'داده‌ای برای خروجی وجود ندارد' : 'خروجی اکسل'" (click)="go()">
    @if (busy) {<span class="spinner-border spinner-border-sm ms-1"></span>} @else {<i class="bi bi-file-earmark-excel ms-1"></i>} خروجی اکسل</button>`,
})
export class ExcelButton {
  @Input({ required: true }) path!: string;
  @Input() params: Params = {};
  @Input() disabled = false;
  busy = false;
  private api = inject(ApiService); private toast = inject(ToastService);
  async go() {
    this.busy = true;
    try { await this.api.download(this.path, this.params); this.toast.ok('فایل اکسل آماده شد.'); }
    catch (e) { this.toast.error(e, 'تهیه فایل اکسل انجام نشد.'); }
    this.busy = false;
  }
}

@Component({
  selector: 'app-pager', imports: [FaPipe],
  template: `@if (pages > 1) {<nav class="d-flex justify-content-between align-items-center p-3 border-top small">
    <span class="text-muted">صفحه {{ page | fa }} از {{ pages | fa }} · {{ count | fa }} مورد</span>
    <div class="btn-group btn-group-sm">
      <button class="btn btn-outline-secondary" [disabled]="page <= 1" (click)="go.emit(1)">اول</button>
      <button class="btn btn-outline-secondary" [disabled]="page <= 1" (click)="go.emit(page - 1)">قبلی</button>
      <button class="btn btn-outline-secondary" [disabled]="page >= pages" (click)="go.emit(page + 1)">بعدی</button>
      <button class="btn btn-outline-secondary" [disabled]="page >= pages" (click)="go.emit(pages)">آخر</button>
    </div></nav>} @else if (count) {<div class="p-2 px-3 border-top small text-muted">{{ count | fa }} مورد</div>}`,
})
export class Pager { @Input() page = 1; @Input() pages = 1; @Input() count = 0; @Output() go = new EventEmitter<number>(); }

@Component({
  selector: 'app-ferr',
  template: `@for (e of list; track $index) {<div class="text-danger small mt-1">{{ e }}</div>}`,
})
export class FieldError {
  @Input() errors: Record<string, string[] | string> | null = null;
  @Input({ required: true }) name!: string;
  get list(): string[] {
    const v = this.errors?.[this.name];
    return Array.isArray(v) ? v : v ? [v] : [];
  }
}

@Component({
  selector: 'app-modal',
  template: `<div class="modal-back" (click)="close.emit()"></div>
  <div class="modal-box card" [style.max-width]="width" style="max-height:88vh;display:flex;flex-direction:column"><div class="card-header d-flex justify-content-between align-items-center" style="flex:0 0 auto"><span>{{ title }}</span>
  <button type="button" class="btn-close" (click)="close.emit()"></button></div><div class="card-body" style="overflow-y:auto;flex:1 1 auto"><ng-content /></div></div>`,
})
export class Modal { @Input() title = ''; @Input() width = '720px'; @Output() close = new EventEmitter<void>(); }

@Component({
  selector: 'app-loading',
  template: `<div class="skeleton-wrap py-3" aria-busy="true" aria-label="در حال بارگذاری">
    <div class="skeleton-line w-40 mb-3" style="height:20px"></div>
    <div class="skeleton-card mb-3">
      <div class="skeleton-line w-75 mb-2"></div>
      <div class="skeleton-line w-100 mb-2"></div>
      <div class="skeleton-line w-60"></div>
    </div>
    <div class="skeleton-card">
      <div class="skeleton-line w-50 mb-2"></div>
      <div class="skeleton-line w-100 mb-2"></div>
      <div class="skeleton-line w-85"></div>
    </div>
  </div>`,
})
export class Loading {}

@Component({
  selector: 'app-stars', imports: [],
  template: `<span class="stars">@for (i of [1,2,3,4,5]; track i) {<i class="bi" [class.bi-star-fill]="i <= (value || 0)" [class.bi-star]="i > (value || 0)"
    [class.pick]="editable" (click)="editable && pick.emit(i)"></i>}</span>`,
})
export class Stars { @Input() value: number | null = 0; @Input() editable = false; @Output() pick = new EventEmitter<number>(); }

@Component({
  selector: 'app-task-table', imports: [RouterLink, Badge, Due, Stars, FaPipe],
  template: `<div class="table-responsive"><table class="table table-hover align-middle mb-0 task-table-v2"><thead><tr><th scope="col" style="width:110px">کلید</th><th scope="col">عنوان</th>
  @if (cols.includes('project')) {<th scope="col">پروژه</th>} @if (cols.includes('assignee')) {<th scope="col">مسئول</th>} @if (cols.includes('holder')) {<th scope="col">در دست</th>}
  <th scope="col" style="width:130px">وضعیت</th><th scope="col" style="width:90px">اولویت</th><th scope="col" style="width:140px">ددلاین</th>@if (purgeable) {<th scope="col" style="width:48px" aria-label="عملیات"></th>}</tr></thead><tbody>
  @for (t of tasks; track t.id) {
  <!-- the whole row opens the task; nested links/buttons stop propagation -->
  <tr class="clickable-row" [class.row-overdue]="t.is_overdue" [routerLink]="['/tasks', t.key]" [attr.title]="'باز کردن ' + t.key">
    <td class="text-nowrap"><span class="mono task-key-pill">{{ t.key }}</span></td>
    <td>
      <div class="fw-semibold task-title-line">@if (t.parent_id) {<i class="bi bi-arrow-return-left text-muted ms-1" title="زیرتسک"></i>}{{ t.title }}</div>
      @if (t.subtask_count || t.rating || t.category || t.attach_count) {
        <div class="d-flex flex-wrap align-items-center gap-2 mt-1 small task-meta-line">
          @if (t.subtask_count) {<span class="text-muted"><i class="bi bi-diagram-2 ms-1"></i>{{ t.subtask_done | fa }}/{{ t.subtask_count | fa }} زیرتسک</span>}
          @if (t.category) {<span class="chip m-0">{{ t.category }}</span>}
          @if (t.rating) {<app-stars [value]="t.rating" [attr.title]="'امتیاز تسک'"></app-stars>}
          @if (t.attach_count) {<span class="text-muted"><i class="bi bi-paperclip ms-1" [attr.title]="t.attach_count + ' فایل پیوست'"></i>{{ t.attach_count | fa }}</span>}
        </div>
      }
    </td>
    @if (cols.includes('project')) {<td class="small">{{ t.project_name || '—' }}</td>}
    @if (cols.includes('assignee')) {<td class="small">{{ t.assignee || '—' }}</td>}
    @if (cols.includes('holder')) {<td class="small">{{ t.holder || '—' }}</td>}
    <td><app-badge [value]="t.status" [label]="t.status_label" /></td>
    <td class="small fw-medium pr-{{ t.priority }}">{{ t.priority_label }}</td>
    <td class="small text-nowrap"><app-due [t]="t" /></td>
    @if (purgeable) {<td class="text-nowrap text-center position-relative" (click)="$event.stopPropagation(); $event.preventDefault()">
      <button type="button" class="btn btn-sm btn-link text-secondary p-1" aria-label="منوی عملیات تسک" [attr.aria-expanded]="openMenuId === t.id"
              (click)="toggleMenu(t.id)"><i class="bi bi-three-dots-vertical"></i></button>
      @if (openMenuId === t.id) {
        <div class="dropdown-menu show shadow-sm" style="left:0;right:auto;top:100%;min-width:160px;z-index:20">
          <button type="button" class="dropdown-item text-danger small" (click)="openMenuId = null; purge.emit(t)">
            <i class="bi bi-trash3 ms-2"></i>تخلیهٔ کامل تسک
          </button>
        </div>
      }
    </td>}</tr>
  } @empty {<tr><td [attr.colspan]="purgeable ? 9 : 8" class="text-center text-muted py-4">{{ empty }}</td></tr>}
  </tbody></table></div>`,
})
export class TaskTable {
  @Input() tasks: any[] = [];
  @Input() empty = 'موردی وجود ندارد.';
  @Input() cols: string[] = ['project', 'assignee'];
  /** show a per-row purge action inside the three-dot menu; only the super admin sets this */
  @Input() purgeable = false;
  @Output() purge = new EventEmitter<any>();
  openMenuId: number | string | null = null;
  toggleMenu(id: number | string) { this.openMenuId = this.openMenuId === id ? null : id; }
}
