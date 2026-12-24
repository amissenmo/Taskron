import { Component, Input, OnInit, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { ApiService } from '../core/api.service';
import { ToastService } from '../core/toast.service';
import { FaPipe } from './pipes';

/** The solution agent on a task / ticket / free question, with like-dislike and "how it was really solved". */
@Component({
  selector: 'app-agent', imports: [FormsModule, FaPipe],
  template: `<div class="card agent-card">
  <div class="card-header d-flex justify-content-between align-items-center">
    <span><i class="bi bi-robot ms-1"></i> ایجنت راهکار</span>
    <button class="btn btn-sm btn-primary" (click)="ask()" [disabled]="busy() || (free && !query.trim())">
      @if (busy()) {<span class="spinner-border spinner-border-sm ms-1"></span> در حال بررسی…} @else {<i class="bi bi-lightbulb ms-1"></i>{{ res() ? 'پیشنهاد دوباره' : 'پیشنهاد راهکار' }}}</button>
  </div>
  <div class="card-body">
    @if (free) {
      <textarea class="form-control mb-2" rows="3" [(ngModel)]="query" placeholder="مشکل را بنویسید؛ مثلاً: درگاه پرداخت در ساعات شلوغ تایم‌اوت می‌دهد"></textarea>
      @if (!res() && !busy()) {
        <div class="d-flex flex-wrap gap-2 mb-2">
          @for (ex of samples; track ex) {
            <button type="button" class="btn btn-sm btn-outline-secondary rounded-pill" (click)="query = ex">{{ ex }}</button>
          }
        </div>
      }
    }
    @if (!res() && !busy()) {<p class="small text-muted mb-0">ایجنت تسک‌ها، تیکت‌ها و راه‌حل‌های ثبت‌شده قبلی را بررسی می‌کند و می‌گوید همکاران قبلی با موارد مشابه چگونه برخورد کرده‌اند.</p>}
    @if (res(); as r) {
      <div class="agent-answer">{{ r.answer }}</div>
      <div class="small text-warning-emphasis bg-warning-subtle border border-warning-subtle rounded px-2 py-1 mt-2">
        <i class="bi bi-shield-exclamation ms-1"></i>این پاسخ بر اساس سوابق ثبت‌شده تولید شده است؛ پیش از اجرا، صحت آن را بررسی کنید.
      </div>
      <div class="small text-muted mt-2">موتور: {{ r.engine === 'gapgpt' ? 'گپ جی‌پی‌تی + پایگاه دانش' : 'پایگاه دانش سامانه' }} · {{ r.latency_ms | fa }} میلی‌ثانیه</div>
      @if (r.sources?.length) {<details class="mt-2"><summary class="small">منابع ({{ r.sources.length | fa }})</summary>
        <ul class="small mt-2 mb-0">@for (s of r.sources; track s.id) {<li><b>{{ s.title }}</b> <span class="text-muted">— {{ s.source_ref || s.source_type }} · پسند {{ s.likes | fa }} · عدم‌پسند {{ s.dislikes | fa }}</span></li>}</ul></details>}
      <hr>
      <div class="d-flex align-items-center gap-2 flex-wrap">
        <span class="small">این راهکار مفید بود؟</span>
        <button class="btn btn-sm" [class.btn-success]="vote === 1" [class.btn-outline-success]="vote !== 1" [disabled]="sending() || sent()" (click)="setVote(1)"><i class="bi bi-hand-thumbs-up"></i> لایک</button>
        <button class="btn btn-sm" [class.btn-danger]="vote === -1" [class.btn-outline-danger]="vote !== -1" [disabled]="sending() || sent()" (click)="setVote(-1)"><i class="bi bi-hand-thumbs-down"></i> دیسلایک</button>
        @if (sent()) {<span class="small text-success"><i class="bi bi-check2"></i> بازخورد شما ثبت شد</span>}
      </div>
      @if (vote && !sent()) {<div class="mt-2">
        <label class="form-label small mb-1">توضیحات (اختیاری): {{ vote === -1 ? 'اگر به روش دیگری حل شد، بنویسید چطور؛ ایجنت دفعه بعد همین را پیشنهاد می‌دهد.' : 'نکته تکمیلی برای همکاران بعدی' }}</label>
        <textarea class="form-control form-control-sm" rows="3" [(ngModel)]="comment" [disabled]="sending()"></textarea>
        <button class="btn btn-sm btn-primary mt-2" (click)="send()" [disabled]="sending()">{{ sending() ? 'در حال ثبت…' : 'ثبت بازخورد' }}</button>
      </div>}
    }
  </div></div>`,
})
export class AgentPanel implements OnInit {
  @Input() targetType: 'task' | 'ticket' | 'free' = 'free';
  @Input() targetKey = '';
  @Input() targetId = 0;
  @Input() free = false;
  private api = inject(ApiService); private toast = inject(ToastService);
  res = signal<any>(null); busy = signal(false);
  query = ''; vote = 0; comment = ''; sending = signal(false); sent = signal(false);
  samples = ['خطای CORS پس از دیپلوی', 'کندی کوئری در گزارش‌ها', 'عدم دریافت ایمیل گزارش'];

  ngOnInit() { this.free = this.free || this.targetType === 'free'; }
  ask() {
    if (this.free && !this.query.trim()) { this.toast.show('ابتدا مشکل را بنویسید.', 'warning'); return; }
    this.busy.set(true); this.vote = 0; this.comment = ''; this.sent.set(false);
    this.api.post('agent/suggest', { target_type: this.targetType, target_key: this.targetKey, target_id: this.targetId, query: this.query }).subscribe({
      next: r => { this.res.set(r); this.busy.set(false); },
      error: e => { this.busy.set(false); this.toast.error(e); },
    });
  }
  setVote(v: number) { if (this.sent() || this.sending()) return; this.vote = v; if (v === 1) this.send(); }
  send() {
    // One feedback per suggestion: once saved, the form closes and cannot be sent again.
    if (this.sending() || this.sent() || !this.vote) return;
    this.sending.set(true);
    this.api.post('agent/feedback', { suggestion_id: this.res().suggestion_id, vote: this.vote, comment: this.comment }).subscribe({
      next: (r: any) => { this.sending.set(false); this.sent.set(true); this.toast.ok(r.detail); },
      error: e => { this.sending.set(false); this.toast.error(e); },
    });
  }
}
