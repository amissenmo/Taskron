import { Injectable, inject, signal } from '@angular/core';
import { firstValueFrom } from 'rxjs';
import { ApiService } from './api.service';
import { Choice, Meta } from './models';

@Injectable({ providedIn: 'root' })
export class MetaService {
  private api = inject(ApiService);
  readonly meta = signal<Meta | null>(null);
  private loading: Promise<Meta> | null = null;
  load(): Promise<Meta> {
    if (this.meta()) return Promise.resolve(this.meta()!);
    this.loading ??= firstValueFrom(this.api.get<Meta>('meta')).then(m => { this.meta.set(m); return m; });
    return this.loading;
  }
  list(key: keyof Meta): Choice[] { return ((this.meta() as any)?.[key] || []) as Choice[]; }
  label(key: keyof Meta, value: string): string { return this.list(key).find(c => c.value === value)?.label || value; }
}
