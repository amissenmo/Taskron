import { Injectable, signal } from '@angular/core';

export interface Toast { id: number; text: string; kind: 'success' | 'danger' | 'warning' | 'info'; }

@Injectable({ providedIn: 'root' })
export class ToastService {
  readonly items = signal<Toast[]>([]);
  private n = 0;
  show(text: string, kind: Toast['kind'] = 'success') {
    const t = { id: ++this.n, text, kind };
    this.items.update(a => [...a, t]);
    setTimeout(() => this.dismiss(t.id), 4500);
  }
  ok(text: string) { this.show(text, 'success'); }
  error(err: any, fallback = 'خطایی رخ داد. دوباره تلاش کنید.') {
    const e = err?.error;
    let msg = (e && (e.detail || (e.non_field && e.non_field[0]))) || fallback;
    // 0 = network unreachable; 502/503/504 = the dev proxy or a gateway never reached
    // the API. Report that plainly instead of a generic failure the user cannot act on.
    const s = err?.status;
    if (s === 0 || s === 502 || s === 503 || s === 504) msg = 'ارتباط با سرور برقرار نشد. از اجرا بودن سرویس API مطمئن شوید.';
    this.show(msg, 'danger');
  }
  dismiss(id: number) { this.items.update(a => a.filter(x => x.id !== id)); }
}
