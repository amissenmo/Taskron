import { Component, ElementRef, HostListener, effect, inject, viewChild } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { DialogService } from '../core/dialog.service';

@Component({
  selector: 'app-dialog',
  imports: [FormsModule],
  template: `
    @if (dialog.state(); as s) {
      <div class="dlg-backdrop" (click)="cancel()">
        <div class="dlg-card" dir="rtl" role="dialog" aria-modal="true" (click)="$event.stopPropagation()">
          <div class="dlg-head">
            <h5 class="dlg-title mb-0">{{ s.title }}</h5>
            <button type="button" class="btn-close" aria-label="بستن" (click)="cancel()"></button>
          </div>
          <div class="dlg-body">
            <p class="dlg-msg mb-0">{{ s.message }}</p>
            @if (s.kind === 'prompt') {
              <input
                #inputEl
                type="text"
                class="form-control mt-3"
                [(ngModel)]="value"
                [placeholder]="s.placeholder"
                (keydown.enter)="submit()"
                autocomplete="off" />
              @if (s.expected && value.trim() && !matches(s.expected)) {
                <div class="form-text text-danger mt-1">نام واردشده هنوز مطابقت ندارد.</div>
              }
            }
          </div>
          <div class="dlg-foot">
            <button type="button" class="btn btn-outline-secondary" (click)="cancel()">{{ s.cancelText }}</button>
            <button
              type="button"
              class="btn"
              [class.btn-danger]="s.danger"
              [class.btn-primary]="!s.danger"
              [disabled]="s.kind === 'prompt' && !!s.expected && !matches(s.expected)"
              (click)="submit()">
              {{ s.okText }}
            </button>
          </div>
        </div>
      </div>
    }
  `,
  styles: [`
    .dlg-backdrop {
      position: fixed;
      inset: 0;
      z-index: 2050;
      display: flex;
      align-items: center;
      justify-content: center;
      padding: 1rem;
      background: rgba(15, 23, 42, 0.55);
      backdrop-filter: blur(4px);
    }
    .dlg-card {
      width: 100%;
      max-width: 460px;
      background: var(--card, var(--surface, var(--bs-body-bg, #ffffff)));
      color: var(--ink, var(--text, var(--bs-body-color, #0f172a)));
      border: 1px solid var(--line, var(--bs-border-color, rgba(148, 163, 184, 0.35)));
      border-radius: 14px;
      box-shadow: 0 20px 50px rgba(0, 0, 0, 0.35);
      overflow: hidden;
      font-family: inherit;
    }
    :host-context([data-theme="dark"]) .dlg-card,
    :host-context(.dark) .dlg-card,
    :host-context([data-bs-theme="dark"]) .dlg-card {
      background: #162133;
      color: #e5edf8;
      border-color: rgba(148, 163, 184, 0.22);
    }
    :host-context([data-theme="dark"]) .dlg-head,
    :host-context([data-theme="dark"]) .dlg-foot,
    :host-context(.dark) .dlg-head,
    :host-context(.dark) .dlg-foot,
    :host-context([data-bs-theme="dark"]) .dlg-head,
    :host-context([data-bs-theme="dark"]) .dlg-foot {
      border-color: rgba(148, 163, 184, 0.18);
    }
    :host-context([data-theme="dark"]) .btn-close,
    :host-context(.dark) .btn-close,
    :host-context([data-bs-theme="dark"]) .btn-close {
      filter: invert(1) grayscale(100%) brightness(200%);
    }
    .dlg-head {
      display: flex;
      align-items: center;
      justify-content: space-between;
      padding: 0.95rem 1.25rem;
      border-bottom: 1px solid var(--bs-border-color, rgba(148, 163, 184, 0.25));
    }
    .dlg-title {
      font-size: 1rem;
      font-weight: 700;
    }
    .dlg-body {
      padding: 1.15rem 1.25rem;
    }
    .dlg-msg {
      line-height: 1.75;
      font-size: 0.93rem;
      white-space: pre-line;
    }
    .dlg-foot {
      display: flex;
      align-items: center;
      justify-content: flex-end;
      gap: 0.5rem;
      padding: 0.85rem 1.25rem;
      border-top: 1px solid var(--bs-border-color, rgba(148, 163, 184, 0.25));
    }
  `],
})
export class DialogComponent {
  readonly dialog = inject(DialogService);
  private readonly inputEl = viewChild<ElementRef<HTMLInputElement>>('inputEl');
  value = '';

  constructor() {
    effect(() => {
      const s = this.dialog.state();
      if (s?.kind === 'prompt') {
        this.value = '';
        setTimeout(() => this.inputEl()?.nativeElement?.focus(), 0);
      }
    });
  }

  matches(expected: string): boolean {
    return this.value.trim() === expected.trim();
  }

  @HostListener('document:keydown.escape')
  onEscape() {
    if (this.dialog.state()) this.cancel();
  }

  cancel() {
    const s = this.dialog.state();
    if (!s) return;
    this.dialog.close(s.kind === 'prompt' ? null : false);
  }

  submit() {
    const s = this.dialog.state();
    if (!s) return;
    if (s.kind === 'prompt') {
      if (s.expected && !this.matches(s.expected)) return;
      this.dialog.close(this.value);
    } else {
      this.dialog.close(true);
    }
  }
}
