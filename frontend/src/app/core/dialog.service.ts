import { Injectable, signal } from '@angular/core';

export interface DialogState {
  kind: 'confirm' | 'prompt';
  title: string;
  message: string;
  okText: string;
  cancelText: string;
  danger: boolean;
  placeholder: string;
  expected?: string;
  resolve: (value: any) => void;
}

export interface ConfirmOptions {
  title?: string;
  okText?: string;
  cancelText?: string;
  danger?: boolean;
}

export interface PromptOptions extends ConfirmOptions {
  placeholder?: string;
  expected?: string;
}

@Injectable({ providedIn: 'root' })
export class DialogService {
  readonly state = signal<DialogState | null>(null);

  confirm(message: string, opts: ConfirmOptions = {}): Promise<boolean> {
    return new Promise<boolean>(resolve => {
      this.close(false);
      this.state.set({
        kind: 'confirm',
        title: opts.title ?? 'تأیید عملیات',
        message,
        okText: opts.okText ?? 'تأیید',
        cancelText: opts.cancelText ?? 'انصراف',
        danger: opts.danger ?? true,
        placeholder: '',
        resolve,
      });
    });
  }

  prompt(message: string, opts: PromptOptions = {}): Promise<string | null> {
    return new Promise<string | null>(resolve => {
      this.close(null);
      this.state.set({
        kind: 'prompt',
        title: opts.title ?? 'تأیید حذف',
        message,
        okText: opts.okText ?? 'تأیید و حذف',
        cancelText: opts.cancelText ?? 'انصراف',
        danger: opts.danger ?? true,
        placeholder: opts.placeholder ?? (opts.expected ? `نام دقیق را وارد کنید...` : ''),
        expected: opts.expected,
        resolve,
      });
    });
  }

  close(result: any) {
    const cur = this.state();
    if (!cur) return;
    this.state.set(null);
    cur.resolve(result);
  }
}
