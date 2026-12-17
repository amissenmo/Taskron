import { Injectable } from '@angular/core';
import { Subject } from 'rxjs';

/** Emits one tick every 30 seconds so open pages can reload their live data. */
@Injectable({ providedIn: 'root' })
export class AutoRefreshService {
  private readonly tick$ = new Subject<void>();
  readonly ticks$ = this.tick$.asObservable();

  tick() { this.tick$.next(); }
}
