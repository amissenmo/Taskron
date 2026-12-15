import { Component, inject } from '@angular/core';
import { ToastService } from '../core/toast.service';

@Component({
  selector: 'app-toasts',
  template: `<div class="toasts">@for (t of toast.items(); track t.id) {
    <div class="alert alert-{{t.kind}} shadow-sm py-2 d-flex align-items-center gap-2" role="alert">
      <span class="flex-grow-1">{{ t.text }}</span><button class="btn-close btn-sm" (click)="toast.dismiss(t.id)"></button></div>
  }</div>`,
})
export class ToastsComponent { toast = inject(ToastService); }
