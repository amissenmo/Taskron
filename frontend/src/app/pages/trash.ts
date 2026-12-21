import { Component, OnInit, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { ApiService } from '../core/api.service';
import { AuthService } from '../core/auth.service';
import { DialogService } from '../core/dialog.service';
import { ToastService } from '../core/toast.service';
import { FaPipe } from '../shared/pipes';
import { Loading } from '../shared/ui';

@Component({
  selector: 'app-trash',
  imports: [FormsModule, FaPipe, Loading],
  template: `
<div class="page-head">
  <div>
    <h1>سطل زباله</h1>
    <div class="sub">موارد حذف‌شده تا {{ retentionDays() | fa }} روز نگهداری می‌شوند و قابل بازیابی هستند.</div>
  </div>
  <button type="button" class="btn btn-sm btn-outline-primary" (click)="load()"><i class="bi bi-arrow-clockwise ms-1"></i>به‌روزرسانی</button>
</div>
@if (loading()) {
  <app-loading />
} @else {
  <div class="card">
    <div class="table-responsive">
      <table class="table table-hover mb-0 align-middle">
        <thead>
          <tr>
            <th>نوع</th>
            <th>شناسه</th>
            <th>عنوان</th>
            <th>حذف‌شده توسط</th>
            <th>زمان حذف</th>
            <th>باقیمانده</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          @for (it of items(); track it.kind + '-' + it.id) {
            <tr>
              <td><span class="badge text-bg-light border">{{ kindLabel(it.kind) }}</span></td>
              <td class="mono small">{{ it.ref }}</td>
              <td>{{ it.label }}</td>
              <td class="small text-muted">{{ it.deleted_by_name || '—' }}</td>
              <td class="small text-muted text-nowrap">{{ it.deleted_at | fa }}</td>
              <td class="small">
                <span class="badge" [class.bg-warning]="it.days_left <= 5" [class.text-dark]="it.days_left <= 5" [class.text-bg-light]="it.days_left > 5">
                  {{ it.days_left | fa }} روز
                </span>
              </td>
              <td class="text-nowrap">
                <div class="d-flex gap-1 justify-content-end">
                  <button type="button" class="btn btn-sm btn-outline-success" (click)="restore(it)">
                    <i class="bi bi-arrow-counterclockwise ms-1"></i>بازیابی
                  </button>
                  @if (auth.is('super_admin')) {
                    <button type="button" class="btn btn-sm btn-outline-danger" (click)="purge(it)">
                      <i class="bi bi-trash ms-1"></i>حذف دائمی
                    </button>
                  }
                </div>
              </td>
            </tr>
          } @empty {
            <tr>
              <td colspan="7" class="text-center text-muted py-5">سطل زباله خالی است.</td>
            </tr>
          }
        </tbody>
      </table>
    </div>
  </div>
}
  `,
})
export class Trash implements OnInit {
  private api = inject(ApiService);
  private dialog = inject(DialogService);
  private toast = inject(ToastService);
  auth = inject(AuthService);

  loading = signal(true);
  items = signal<any[]>([]);
  retentionDays = signal(30);

  ngOnInit() { this.load(); }

  kindLabel(k: string): string {
    return k === 'task' ? 'تسک'
      : k === 'ticket' ? 'تیکت'
      : k === 'project' ? 'پروژه'
      : k === 'mail' ? 'پیام'
      : k === 'notification' ? 'اعلان'
      : k === 'letter' ? 'نامه'
      : k;
  }

  load() {
    this.loading.set(true);
    this.api.get('trash').subscribe({
      next: (r: any) => {
        this.items.set(r?.results || []);
        this.retentionDays.set(r?.retention_days || 30);
        this.loading.set(false);
      },
      error: e => {
        this.loading.set(false);
        this.toast.error(e);
      },
    });
  }

  async restore(it: any) {
    const ok = await this.dialog.confirm(`«${it.label}» بازیابی شود؟`, {
      title: 'بازیابی از سطل زباله',
      okText: 'بازیابی',
      danger: false,
    });
    if (!ok) return;
    this.api.post(`trash/${it.kind}/${it.id}/restore`, {}).subscribe({
      next: (r: any) => { this.toast.ok(r?.detail || 'بازیابی شد.'); this.load(); },
      error: e => this.toast.error(e),
    });
  }

  async purge(it: any) {
    const typed = await this.dialog.prompt(`این عمل غیرقابل بازگشت است. برای حذف دائمی، نام «${it.label}» را دقیقاً وارد کنید:`, {
      title: 'حذف دائمی (مدیر ارشد)',
      expected: String(it.label),
      placeholder: it.label,
      okText: 'مرحله بعد',
    });
    if (typed === null || typed.trim() !== String(it.label).trim()) return;
    const reason = await this.dialog.prompt('دلیل حذف دائمی را وارد کنید:', {
      title: 'ثبت دلیل حذف دائمی',
      placeholder: 'مثلاً: درخواست رسمی مدیر سازمان / داده تستی',
      okText: 'حذف دائمی',
    });
    if (!reason || !reason.trim()) return;
    this.api.post(`trash/${it.kind}/${it.id}/purge`, { confirm_name: typed.trim(), reason: reason.trim() }).subscribe({
      next: (r: any) => { this.toast.ok(r?.detail || 'برای همیشه حذف شد.'); this.load(); },
      error: e => this.toast.error(e),
    });
  }
}
