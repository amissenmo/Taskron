import { HttpClient, HttpParams, HttpResponse } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';

export type Params = Record<string, string | number | boolean | (string | number)[] | null | undefined>;

export function toParams(p: Params = {}): HttpParams {
  let hp = new HttpParams();
  for (const [k, v] of Object.entries(p)) {
    if (v === null || v === undefined || v === '' || v === false) continue;
    if (Array.isArray(v)) {
      for (const x of v) {
        if (x !== null && x !== undefined && String(x) !== '') {
          hp = hp.append(k, String(x));
        }
      }
    } else {
      hp = hp.set(k, String(v));
    }
  }
  return hp;
}

@Injectable({ providedIn: 'root' })
export class ApiService {
  private http = inject(HttpClient);
  readonly base = '/api';

  private url(path: string): string {
    const clean = (path || '').replace(/^\/+/, '');
    return `${this.base}/${clean}`;
  }

  get<T = any>(path: string, params?: Params): Observable<T> {
    return this.http.get<T>(this.url(path), { params: toParams(params) });
  }
  post<T = any>(path: string, body: any = {}): Observable<T> {
    return this.http.post<T>(this.url(path), body ?? {});
  }
  patch<T = any>(path: string, body: any = {}): Observable<T> {
    return this.http.patch<T>(this.url(path), body ?? {});
  }
  delete<T = any>(path: string): Observable<T> {
    return this.http.delete<T>(this.url(path));
  }

  /** Downloads the formal Excel export of any list: same filters + export=xlsx. */
  download(path: string, params: Params = {}): Promise<void> {
    return new Promise((resolve, reject) => {
      this.http.get(this.url(path), {
        params: toParams({ ...params, export: 'xlsx', page: null }),
        responseType: 'blob',
        observe: 'response',
      }).subscribe({
        next: (res: HttpResponse<Blob>) => {
          const cd = res.headers.get('Content-Disposition') || '';
          const utfMatch = /filename\*=UTF-8''([^;]+)/i.exec(cd);
          const stdMatch = /filename="?([^";]+)"?/i.exec(cd);
          let name = 'export.xlsx';
          if (utfMatch?.[1]) {
            try { name = decodeURIComponent(utfMatch[1]); } catch { name = utfMatch[1]; }
          } else if (stdMatch?.[1]) {
            name = stdMatch[1];
          }
          const url = URL.createObjectURL(res.body as Blob);
          const a = document.createElement('a');
          a.href = url;
          a.download = name;
          document.body.appendChild(a);
          a.click();
          a.remove();
          setTimeout(() => URL.revokeObjectURL(url), 2000);
          resolve();
        },
        error: async (err) => {
          if (err?.error instanceof Blob) {
            try {
              const txt = await err.error.text();
              err = { ...err, error: JSON.parse(txt) };
            } catch {
              // keep original error if body is not JSON
            }
          }
          reject(err);
        },
      });
    });
  }
}