import { Pipe, PipeTransform } from '@angular/core';

export function faDigits(v: any): string {
  if (v === null || v === undefined) return '';
  return String(v).replace(/\d/g, d => '۰۱۲۳۴۵۶۷۸۹'[+d]);
}

@Pipe({ name: 'fa' })
export class FaPipe implements PipeTransform { transform(v: any) { return faDigits(v); } }

@Pipe({ name: 'pct' })
export class PctPipe implements PipeTransform {
  transform(v: any) { return v === null || v === undefined || v === '' ? '—' : faDigits(Math.round(+v)) + '٪'; }
}

/** Rial amount with thousands separators in Persian digits. */
@Pipe({ name: 'money' })
export class MoneyPipe implements PipeTransform {
  transform(v: any) {
    if (v === null || v === undefined || v === '') return '—';
    return faDigits(Number(v).toLocaleString('en-US').replace(/,/g, '٬')) + ' ریال';
  }
}
