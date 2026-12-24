import { DOCUMENT } from '@angular/common';
import { Component, ElementRef, HostListener, OnDestroy, OnInit, ViewChild, computed, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { NavigationEnd, Router, RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';
import { Subject, Subscription, debounceTime, distinctUntilChanged, filter, of, switchMap } from 'rxjs';
import { ApiService } from '../core/api.service';
import { AuthService } from '../core/auth.service';
import { AutoRefreshService } from '../core/auto-refresh.service';
import { MetaService } from '../core/meta.service';
import { MENU, NavSection, allowedSections } from '../core/nav';
import { FaPipe } from '../shared/pipes';

@Component({ selector: 'app-shell', imports: [RouterOutlet, RouterLink, RouterLinkActive, FormsModule, FaPipe], templateUrl: './shell.html' })
export class Shell implements OnInit, OnDestroy {
  auth = inject(AuthService); meta = inject(MetaService);
  private doc = inject(DOCUMENT); private api = inject(ApiService); private router = inject(Router); private auto = inject(AutoRefreshService);
  dark = signal(localStorage.getItem('crm.theme') === 'dark');

  constructor() { this.applyTheme(); }
  @ViewChild('searchBox') searchBox?: ElementRef<HTMLInputElement>;
  user = this.auth.user;
  counters = signal<any>({});
  q = ''; hits = signal<any[]>([]); showHits = false; menuOpen = false; sidebarOpen = false;
  sidebarCollapsed = signal(false); crumbTitles = signal<Record<string, string>>({});
  url = signal('/dashboard');
  // The back button walks a real page stack: every visited page is remembered,
  // so pressing back returns to the page the user came from — not the dashboard.
  private history = signal<string[]>([]);
  private cursor = signal(-1);
  private suppressTrack = false;
  private q$ = new Subject<string>(); private subs: Subscription[] = []; private timer: any;

  sections = computed<NavSection[]>(() => allowedSections(this.auth.perms()));
  collapsedSects = signal<Record<string, boolean>>(this.loadCollapsedSects());
  private loadCollapsedSects(): Record<string, boolean> {
    try { return JSON.parse(localStorage.getItem('crm.nav.collapsed') || '{}') || {}; } catch { return {}; }
  }
  toggleSect(title: string) {
    this.collapsedSects.update(m => {
      const next = { ...m, [title]: !m[title] };
      try { localStorage.setItem('crm.nav.collapsed', JSON.stringify(next)); } catch {}
      return next;
    });
  }
  isSectCollapsed(title: string) { return !!this.collapsedSects()[title]; }
  canBack = computed(() => this.cursor() > 0 && this.url() !== '/dashboard');
  crumbs = computed(() => {
    const parts = this.url().split('/').filter(Boolean);
    const out = [{ label: 'داشبورد', link: '/dashboard' }];
    if (!parts.length || parts[0] === 'dashboard') return out;
    let path = '';
    for (const part of parts) {
      path += '/' + part;
      const nav = MENU.flatMap(s => s.items).find(i => i.link === path && !i.query);
      out.push({ label: this.crumbTitles()[path] || nav?.label || this.segmentLabel(part, path), link: path });
    }
    return out;
  });

  ngOnInit() {
    this.meta.load().catch(() => {});
    this.poll(); this.timer = setInterval(() => {
      if (this.doc.visibilityState !== 'visible') return;
      this.poll(); this.auto.tick();
    }, 30000);
    this.subs.push(this.q$.pipe(debounceTime(250), distinctUntilChanged(),
      switchMap(q => q.trim().length < 2 ? of({ results: [] }) : this.api.get('tasks', { q, page_size: 8 })))
      .subscribe((r: any) => this.hits.set(r.results || [])));
    this.subs.push(this.router.events.pipe(filter(e => e instanceof NavigationEnd)).subscribe((e: any) => {
      this.sidebarOpen = false; this.menuOpen = false; this.poll(); this.track(e.urlAfterRedirects || e.url);
    }));
  }
  ngOnDestroy() { this.subs.forEach(s => s.unsubscribe()); clearInterval(this.timer); }
  private track(full: string) {
    const path = (full || '/dashboard').split('?')[0];
    this.url.set(path);
    if (!this.suppressTrack) {
      const h = this.history();
      const c = this.cursor();
      if (h[c] !== full) {
        const next = h.slice(0, c + 1);
        next.push(full);
        if (next.length > 40) next.shift();
        this.history.set(next);
        this.cursor.set(next.length - 1);
      }
    } else {
      this.suppressTrack = false; // this navigation was caused by Back; do not push a new entry
    }
    const m = /^\/tasks\/([^/]+)$/.exec(path);
    if (m && m[1] !== 'new') {
      this.api.get(`tasks/${m[1]}`).subscribe({
        next: (r: any) => this.crumbTitles.update(t => ({ ...t, [path]: r.task?.title || m[1] })),
        error: () => {},
      });
    }
  }
  back() {
    const c = this.cursor();
    if (c <= 0) { this.closePage(); return; }
    const target = this.history()[c - 1];
    this.cursor.set(c - 1);
    this.suppressTrack = true;
    this.router.navigateByUrl(target).catch(() => { this.suppressTrack = false; });
  }

  closePage() { this.history.set(['/dashboard']); this.cursor.set(0); this.router.navigateByUrl('/dashboard'); }
  poll() { this.api.get('counters').subscribe({ next: r => this.counters.set(r), error: () => {} }); }
  onType(v: string) { this.q = v; this.showHits = true; this.q$.next(v); }
  submitSearch() { this.showHits = false; if (this.q.trim()) this.router.navigate(['/tasks'], { queryParams: { q: this.q.trim() } }); }
  open(key: string) { this.showHits = false; this.router.navigate(['/tasks', key]); }
  initial() { return (this.user()?.name || '?').slice(0, 1); }
  toggleSidebar() {
    if (window.innerWidth <= 991) this.sidebarOpen = !this.sidebarOpen;
    else this.sidebarCollapsed.update(v => !v);
  }
  toggleTheme() {
    this.dark.update(v => !v);
    localStorage.setItem('crm.theme', this.dark() ? 'dark' : 'light');
    this.applyTheme();
  }
  private applyTheme() { this.doc.documentElement.setAttribute('data-theme', this.dark() ? 'dark' : 'light'); }
  private segmentLabel(part: string, path: string) {
    const known: Record<string, string> = { tasks: 'تسک‌ها', projects: 'پروژه‌ها', admin: 'مدیریت', reports: 'گزارش‌ها',
      edit: 'ویرایش تسک', new: 'تعریف جدید', profile: 'پروفایل', board: 'برد',
      followups: 'اطلاع‌رسانی و پیگیری', letters: 'دفتر نامه‌ها', reviews: 'بررسی سورس‌ها',
      tickets: 'تیکت‌ها', mail: 'پیام‌ها و ایمیل', notifications: 'اعلان‌ها',
      points: 'امتیازها و عملکرد', satisfaction: 'رضایت مشتریان', payments: 'واریزی‌ها',
      'task-store': 'انبار تسک',
      users: 'کاربران و نقش‌ها', units: 'واحدها و ظرفیت', orgs: 'سازمان‌ها', audit: 'لاگ ممیزی', api: 'API و پایش سلامت', agent: 'ایجنت' };
    if (known[part]) return known[part];
    if (/^\d+$/.test(part)) return path.includes('/projects/') ? 'پروژه' : 'جزئیات';
    if (path.startsWith('/tasks/') && part !== 'new') return part;
    return decodeURIComponent(part);
  }

  @HostListener('document:keydown', ['$event']) key(e: KeyboardEvent) {
    if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') { e.preventDefault(); this.searchBox?.nativeElement.focus(); }
    if (e.key === 'Escape') { this.showHits = false; this.menuOpen = false; this.sidebarOpen = false; }
  }
  @HostListener('document:click', ['$event']) click(e: Event) {
    const t = e.target as HTMLElement;
    if (!t.closest('.search')) this.showHits = false;
    if (!t.closest('.user-menu')) this.menuOpen = false;
  }
}
