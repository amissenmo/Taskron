import { Component } from '@angular/core';
import { RouterLink } from '@angular/router';

@Component({
  standalone: true,
  imports: [RouterLink],
  template: `
    <div class="card" style="max-width:480px;margin:64px auto;text-align:center;padding:40px 24px">
      <div style="font-size:48px;font-weight:800;line-height:1;opacity:.35;margin-bottom:12px">۴۰۴</div>
      <h2 style="margin:0 0 8px;font-size:18px;font-weight:700">صفحه مورد نظر پیدا نشد</h2>
      <p style="margin:0 0 24px;color:var(--muted,#64748b);font-size:14px">آدرسی که وارد کرده‌اید وجود ندارد یا منتقل شده است.</p>
      <a routerLink="/dashboard" class="btn primary">بازگشت به داشبورد</a>
    </div>
  `,
})
export class NotFound {}
