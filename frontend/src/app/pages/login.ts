import { Component, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { ActivatedRoute } from '@angular/router';
import { AuthService } from '../core/auth.service';

@Component({
  selector: 'app-login', imports: [FormsModule],
  template: `<div class="login-wrap">
  <section class="login-side">
    <div class="ls-inner">
      <div class="ls-kicker">پلتفرم مدیریت کار و ارتباط با مشتری</div>
      <h2>پروژه، پشتیبانی و مشتری<br>در یک سامانه یکپارچه</h2>
      <ul class="ls-feats">
        <li><span class="fi"><i class="bi bi-diagram-2"></i></span><div><b>تسک و زیرتسک با ارجاع واقعی</b><small>هر کار شناسه یکتا، واحد و فرد مسئول دارد و کل مسیر ارجاع ثبت می‌شود.</small></div></li>
        <li><span class="fi"><i class="bi bi-headset"></i></span><div><b>تیکت، مکاتبه و پیگیری</b><small>صف پشتیبانی، نامه‌ها و اطلاع‌رسانی به مدیریت در یک جریان کار.</small></div></li>
        <li><span class="fi"><i class="bi bi-graph-up-arrow"></i></span><div><b>گزارش، رضایت و امتیاز</b><small>روند ماهانه و سالانه، رضایت مشتری و امتیاز و پاداش کارشناسان.</small></div></li>
        <li><span class="fi"><i class="bi bi-stars"></i></span><div><b>ایجنت راهکار</b><small>از راه‌حل تسک‌های بسته‌شده یاد می‌گیرد و به همکار بعدی پیشنهاد می‌دهد.</small></div></li>
      </ul>
      <div class="ls-foot">دسترسی نقش‌محور · ثبت کامل رویدادها · خروجی اکسل</div>
    </div>
  </section>

  <section class="login-form">
    <div class="login-card">
      <div class="login-brand-row">
        <span class="brand-mark brand-mark-lg">T</span>
        <b class="login-brand">Taskron</b>
      </div>
      <h1 class="login-title">ورود به حساب کاربری</h1>
      <p class="login-sub">نام کاربری و رمز عبور خود را وارد کنید.</p>

      @if (error()) {<div class="alert alert-danger py-2 small d-flex align-items-center gap-2"><i class="bi bi-exclamation-triangle"></i>{{ error() }}</div>}

      <form (ngSubmit)="submit()" novalidate>
        <label class="form-label" for="un">نام کاربری</label>
        <div class="input-group input-group-lg mb-3">
          <span class="input-group-text"><i class="bi bi-person"></i></span>
          <input id="un" class="form-control" dir="ltr" name="username" [(ngModel)]="username" autofocus autocomplete="username" placeholder="username">
        </div>

        <label class="form-label" for="pw">رمز عبور</label>
        <div class="input-group input-group-lg mb-3">
          <span class="input-group-text"><i class="bi bi-lock"></i></span>
          <input id="pw" class="form-control" dir="ltr" [type]="show ? 'text' : 'password'" name="password" [(ngModel)]="password" autocomplete="current-password" placeholder="••••••••">
          <button class="btn btn-outline-secondary" type="button" (click)="show = !show" [attr.aria-label]="show ? 'پنهان کردن رمز' : 'نمایش رمز'"><i class="bi" [class.bi-eye]="!show" [class.bi-eye-slash]="show"></i></button>
        </div>

        @if (need2fa()) {
          <label class="form-label" for="totp">کد تایید دومرحله‌ای (یا کد بازیابی)</label>
          <div class="input-group input-group-lg mb-3">
            <span class="input-group-text"><i class="bi bi-shield-lock"></i></span>
            <input id="totp" class="form-control text-center" dir="ltr" name="totp" [(ngModel)]="totpCode" autocomplete="one-time-code" inputmode="numeric" placeholder="123456">
          </div>
        }

        <div class="d-flex justify-content-between align-items-center mb-4 flex-wrap gap-2">
          <div class="form-check"><input class="form-check-input" type="checkbox" id="rem" name="remember" [(ngModel)]="remember"><label class="form-check-label small" for="rem">مرا به خاطر بسپار</label></div>
          <span class="small text-muted">فراموشی رمز: تماس با مدیر سازمان</span>
        </div>

        <button class="btn btn-primary w-100 py-2 login-btn" [disabled]="busy()">
          @if (busy()) {<span class="spinner-border spinner-border-sm ms-2"></span>} ورود
        </button>
      </form>

      <p class="login-note">تمامی فعالیت‌ها در این سامانه ثبت و پایش می‌شود.</p>
      <div class="d-flex justify-content-center gap-3 flex-wrap small text-muted mt-2 pt-3 border-top">
        <span><i class="bi bi-lock-fill ms-1 text-success"></i>ارتباط امن HTTPS</span>
        <span><i class="bi bi-shield-check ms-1 text-primary"></i>پشتیبانی از ورود دومرحله‌ای (2FA)</span>
      </div>
    </div>
  </section>
</div>`,
})
export class Login {
  private auth = inject(AuthService); private route = inject(ActivatedRoute);
  username = ''; password = ''; totpCode = ''; remember = false; show = false;
  busy = signal(false); error = signal(''); need2fa = signal(false);
  submit() {
    if (!this.username || !this.password) { this.error.set('نام کاربری و رمز عبور را وارد کنید.'); return; }
    if (this.need2fa() && !this.totpCode.trim()) { this.error.set('کد ۶ رقمی تایید دومرحله‌ای یا کد بازیابی را وارد کنید.'); return; }
    this.busy.set(true); this.error.set('');
    this.auth.login(this.username, this.password, this.remember, this.totpCode.trim()).subscribe({
      next: (r: any) => {
        if (r?.require_2fa) {
          this.busy.set(false);
          this.need2fa.set(true);
          return;
        }
        const n = this.route.snapshot.queryParamMap.get('next');
        const requested = n && n !== '/' ? n : '/dashboard';
        try {
          const destination = new URL(requested, window.location.origin);
          const target = destination.origin === window.location.origin
            ? destination.pathname + destination.search + destination.hash
            : '/dashboard';
          window.location.assign(target);
        } catch (e) {
          console.error('Post-login redirect failed', e);
          this.busy.set(false);
          this.error.set('ورود انجام شد، اما بازکردن صفحهٔ بعدی ناموفق بود.');
        }
      },
      error: e => {
        this.busy.set(false);
        // 0 = network unreachable, 502/503/504 = the dev proxy or a gateway could not
        // reach the API. In both cases the credentials were never checked, so saying
        // "ورود انجام نشد" would send the user hunting for a password problem.
        const down = e?.status === 0 || e?.status === 502 || e?.status === 503 || e?.status === 504;
        this.error.set(e?.error?.detail
          || (down ? 'ارتباط با سرور برقرار نشد. از اجرا بودن سرویس API مطمئن شوید.' : 'ورود انجام نشد.'));
      },
    });
  }
}
