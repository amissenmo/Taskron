import { Component, ElementRef, HostListener, Input, forwardRef, inject } from '@angular/core';
import { ControlValueAccessor, NG_VALUE_ACCESSOR } from '@angular/forms';
import { MONTHS, WEEKDAYS, enDigits, fmt, monthLength, parse, toGregorian, toJalali } from '../core/jalali';
import { FaPipe, faDigits } from './pipes';

/** Text box + popup Persian (Jalali) calendar. Value is a Jalali string like 1405/09/20 ('' for empty). */
@Component({
  selector: 'app-jdate', imports: [FaPipe],
  providers: [{ provide: NG_VALUE_ACCESSOR, useExisting: forwardRef(() => JDateInput), multi: true }],
  template: `<div class="jdate position-relative">
    <div class="input-group" [class.input-group-sm]="small">
      <input class="form-control" dir="ltr" [placeholder]="placeholder" [value]="display" (input)="typed($any($event.target).value)"
        (focus)="open = true" [disabled]="disabled" autocomplete="off">
      <button type="button" class="btn btn-outline-secondary" (click)="open = !open" [disabled]="disabled"><i class="bi bi-calendar3"></i></button>
      @if (value) {<button type="button" class="btn btn-outline-secondary" (click)="set('')" title="پاک کردن"><i class="bi bi-x"></i></button>}
    </div>
    @if (open) {<div class="jcal shadow">
      <div class="d-flex justify-content-between align-items-center mb-2">
        <button type="button" class="btn btn-sm btn-light" (click)="move(-1)"><i class="bi bi-chevron-right"></i></button>
        <b>{{ months[vm - 1] }} {{ vy | fa }}</b>
        <button type="button" class="btn btn-sm btn-light" (click)="move(1)"><i class="bi bi-chevron-left"></i></button>
      </div>
      <div class="jgrid">@for (w of weekdays; track $index) {<span class="wd">{{ w }}</span>}
        @for (c of cells; track $index) {@if (c) {<button type="button" class="day" [class.sel]="isSel(c)" [class.today]="isToday(c)" (click)="pick(c)">{{ c | fa }}</button>} @else {<span></span>}}
      </div>
      <div class="d-flex justify-content-between mt-2"><button type="button" class="btn btn-sm btn-link p-0" (click)="pickToday()">امروز</button>
        <button type="button" class="btn btn-sm btn-link p-0 text-muted" (click)="open = false">بستن</button></div>
    </div>}
  </div>`,
})
export class JDateInput implements ControlValueAccessor {
  @Input() placeholder = '۱۴۰۵/۰۹/۲۰';
  @Input() small = false;
  value = ''; display = ''; open = false; disabled = false;
  months = MONTHS; weekdays = WEEKDAYS;
  vy = 1405; vm = 1; cells: (number | null)[] = [];
  private el = inject(ElementRef);
  private onChange: (v: string) => void = () => {};
  private onTouched: () => void = () => {};
  private today = toJalali(new Date());

  constructor() { this.view(this.today.jy, this.today.jm); }

  writeValue(v: string | null) { this.value = v || ''; this.display = faDigits(this.value); const p = parse(this.value); if (p) this.view(p.jy, p.jm); }
  registerOnChange(fn: any) { this.onChange = fn; }
  registerOnTouched(fn: any) { this.onTouched = fn; }
  setDisabledState(d: boolean) { this.disabled = d; }

  view(y: number, m: number) {
    this.vy = y; this.vm = m;
    const first = toGregorian(y, m, 1).getDay(); // 0=Sun
    const offset = (first + 1) % 7;               // Saturday first
    this.cells = [...Array(offset).fill(null), ...Array.from({ length: monthLength(y, m) }, (_, i) => i + 1)];
  }
  move(d: number) { let m = this.vm + d, y = this.vy; if (m < 1) { m = 12; y--; } if (m > 12) { m = 1; y++; } this.view(y, m); }
  isSel(d: number) { const p = parse(this.value); return !!p && p.jy === this.vy && p.jm === this.vm && p.jd === d; }
  isToday(d: number) { return this.today.jy === this.vy && this.today.jm === this.vm && this.today.jd === d; }
  pick(d: number) { this.set(fmt(this.vy, this.vm, d)); this.open = false; }
  pickToday() { this.view(this.today.jy, this.today.jm); this.pick(this.today.jd); }
  set(v: string) { this.value = v; this.display = faDigits(v); this.onChange(v); this.onTouched(); }
  typed(v: string) {
    this.display = v;
    const en = enDigits(v.trim());
    this.value = en; this.onChange(en);
    const p = parse(en); if (p) this.view(p.jy, p.jm);
  }
  @HostListener('document:click', ['$event'])
  outside(e: Event) { if (this.open && !this.el.nativeElement.contains(e.target)) this.open = false; }
}
