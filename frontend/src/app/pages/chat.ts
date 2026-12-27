import { Component, OnInit, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { FormsModule } from '@angular/forms';
import { ApiService } from '../core/api.service';
import { AuthService } from '../core/auth.service';
import { AutoRefreshService } from '../core/auto-refresh.service';
import { ToastService } from '../core/toast.service';
import { FaPipe } from '../shared/pipes';

interface ChatTarget {
  type: 'dm' | 'group';
  id: number;
  name: string;
  subtitle: string;
}

@Component({
  selector: 'app-chat',
  imports: [FormsModule, FaPipe],
  template: `
<div class="page-head mb-3">
  <div>
    <h1 class="d-flex align-items-center gap-2 mb-0"><i class="bi bi-chat-dots text-primary"></i><span>چت باکس</span></h1>
  </div>
  @if (canManageGroups()) {
    <button type="button" class="btn btn-primary btn-sm d-inline-flex align-items-center gap-1" (click)="showGroupModal.set(!showGroupModal())">
      <i class="bi bi-people-fill"></i><span>{{ showGroupModal() ? 'بستن فرم گروه' : 'ایجاد گروه جدید' }}</span>
    </button>
  }
</div>

@if (showGroupModal() && canManageGroups()) {
  <div class="card mb-3">
    <div class="card-header">ایجاد گروه چت جدید</div>
    <div class="card-body">
      <div class="row g-3 align-items-end">
        <div class="col-md-5">
          <label class="form-label small">نام گروه</label>
          <input class="form-control form-control-sm" [(ngModel)]="groupName" placeholder="مثلاً: تیم فنی یا پشتیبانی">
        </div>
        <div class="col-md-7">
          <label class="form-label small d-block">اعضای گروه (از کاربران سازمان)</label>
          <div class="d-flex flex-wrap gap-2">
            @for (u of users(); track u.id) {
              <label class="badge fw-normal px-2 py-2 d-inline-flex align-items-center gap-1" style="cursor:pointer;background:var(--bg,var(--card));color:var(--text,inherit);border:1px solid var(--line,#cbd5e1)">
                <input type="checkbox" class="form-check-input m-0" [checked]="selectedMembers().includes(u.id)" (change)="toggleMember(u.id)">
                <span>{{ u.name }}</span>
              </label>
            } @empty {
              <span class="small text-muted">کاربر دیگری در این سازمان ثبت نشده است.</span>
            }
          </div>
        </div>
      </div>
      <div class="mt-3 d-flex gap-2">
        <button type="button" class="btn btn-sm btn-primary" [disabled]="busyGroup() || !groupName.trim()" (click)="createGroup()">ساخت گروه</button>
        <button type="button" class="btn btn-sm btn-outline-secondary" (click)="showGroupModal.set(false)">انصراف</button>
      </div>
    </div>
  </div>
}

<div class="card overflow-hidden" style="min-height:68vh">
  <div class="row g-0 flex-md-row-reverse" style="min-height:68vh">
    <!-- Conversation list on the LEFT side (Telegram Web style) -->
    <div class="col-md-4 col-lg-3 d-flex flex-column" style="border-right:1px solid var(--line,#e2e8f0);background:var(--card,transparent)">
      <div class="p-2 border-bottom">
        <input class="form-control form-control-sm" [(ngModel)]="search" placeholder="جستجو در همکاران و گروه‌ها…">
      </div>
      <div class="flex-grow-1 overflow-auto" style="max-height:62vh">
        @if (filteredGroups().length) {
          <div class="px-3 pt-2 pb-1 small fw-bold text-muted">گروه‌ها</div>
          @for (g of filteredGroups(); track g.id) {
            <button type="button" class="w-100 text-start border-0 px-3 py-2 d-flex align-items-center gap-2"
              [style.background]="active()?.type === 'group' && active()?.id === g.id ? 'rgba(13,110,253,.14)' : 'transparent'"
              style="color:inherit;cursor:pointer"
              (click)="selectTarget({ type: 'group', id: g.id, name: g.name, subtitle: (g.member_count || 1) + ' عضو' })">
              <span class="avatar" style="background:#dbeafe;color:#1d4ed8;flex-shrink:0"><i class="bi bi-people"></i></span>
              <span class="flex-grow-1 text-truncate">
                <b class="d-block small text-truncate">{{ g.name }}</b>
                <small class="text-muted d-flex align-items-center gap-1 flex-wrap">@if (isSuperAdmin() && g.org) {<span dir="ltr">{{ g.org }}</span><span>·</span>}<span>{{ g.member_count | fa }} عضو</span></small>
              </span>
              @if (g.unread > 0) {
                <span class="badge rounded-pill bg-danger">{{ g.unread | fa }}</span>
              }
            </button>
          }
        }
        <div class="px-3 pt-2 pb-1 small fw-bold text-muted">{{ isSuperAdmin() ? 'سازمان‌ها و کاربران' : 'کاربران سازمان' }}</div>
        @if (isSuperAdmin() && !search.trim()) {
          @for (grp of orgGroups(); track grp.org) {
            <button type="button" class="w-100 text-end border-0 px-3 py-2 d-flex align-items-center gap-2"
              style="background:transparent;color:var(--text,inherit);cursor:pointer;border-bottom:1px solid var(--line,rgba(148,163,184,.2)) !important"
              (click)="toggleOrg(grp.org)">
              <span class="avatar" style="background:rgba(37,99,235,.15);color:#2563eb;flex-shrink:0"><i class="bi bi-building"></i></span>
              <span class="flex-grow-1 text-truncate">
                <b class="d-block small text-truncate">{{ grp.org }}</b>
                <small class="text-muted">{{ grp.users.length | fa }} کاربر</small>
              </span>
              @if (grp.unread > 0) {
                <span class="badge rounded-pill bg-danger">{{ grp.unread | fa }}</span>
              }
              <i class="bi small text-muted" [class.bi-chevron-down]="expandedOrg() === grp.org" [class.bi-chevron-left]="expandedOrg() !== grp.org"></i>
            </button>
            @if (expandedOrg() === grp.org) {
              @for (u of grp.users; track u.id) {
                <button type="button" class="w-100 text-end border-0 pe-4 ps-3 py-2 d-flex align-items-center gap-2"
                  [style.background]="active()?.type === 'dm' && active()?.id === u.id ? 'rgba(13,110,253,.14)' : 'transparent'"
                  style="color:var(--text,inherit);cursor:pointer"
                  (click)="selectTarget({ type: 'dm', id: u.id, name: u.name, subtitle: grp.org + ' · ' + u.role_label + (u.unit ? ' · ' + u.unit : '') })">
                  <span class="avatar" style="width:28px;height:28px;font-size:12px;flex-shrink:0">{{ (u.name || '?').slice(0,1) }}</span>
                  <span class="flex-grow-1 text-truncate">
                    <b class="d-block small text-truncate">{{ u.name }}</b>
                    <small class="text-muted text-truncate d-block">{{ u.role_label }}@if (u.unit) { · {{ u.unit }}}</small>
                  </span>
                  @if (u.unread > 0) {
                    <span class="badge rounded-pill bg-danger">{{ u.unread | fa }}</span>
                  }
                </button>
              }
            }
          } @empty {
            <div class="p-3 small text-muted text-center">سازمانی یافت نشد.</div>
          }
        } @else {
          @for (u of filteredUsers(); track u.id) {
            <button type="button" class="w-100 text-end border-0 px-3 py-2 d-flex align-items-center gap-2"
              [style.background]="active()?.type === 'dm' && active()?.id === u.id ? 'rgba(13,110,253,.14)' : 'transparent'"
              style="color:var(--text,inherit);cursor:pointer"
              (click)="selectTarget({ type: 'dm', id: u.id, name: u.name, subtitle: (u.org ? u.org + ' · ' : '') + u.role_label + (u.unit ? ' · ' + u.unit : '') })">
              <span class="avatar" style="flex-shrink:0">{{ (u.name || '?').slice(0,1) }}</span>
              <span class="flex-grow-1 text-truncate">
                <b class="d-block small text-truncate">{{ u.name }}</b>
                <small class="text-muted text-truncate d-block">@if (isSuperAdmin() && u.org) { {{ u.org }} · }{{ u.role_label }}@if (u.unit) { · {{ u.unit }}}</small>
              </span>
              @if (u.unread > 0) {
                <span class="badge rounded-pill bg-danger">{{ u.unread | fa }}</span>
              }
            </button>
          } @empty {
            <div class="p-3 small text-muted text-center">کاربری یافت نشد.</div>
          }
        }
      </div>
    </div>

    <!-- Active chat thread -->
    <div class="col-md-8 col-lg-9 d-flex flex-column">
      @if (active(); as cur) {
        <div class="px-3 py-2 border-bottom d-flex align-items-center gap-2" style="min-height:56px">
          <div class="d-flex align-items-center gap-2"
            [style.cursor]="cur.type === 'group' ? 'pointer' : 'default'"
            (click)="cur.type === 'group' && openGroupMembers(cur.id)">
            <span class="avatar" style="width:34px;height:34px">
              @if (cur.type === 'group') {<i class="bi bi-people"></i>} @else {{{ cur.name.slice(0,1) }}}
            </span>
            <div>
              <b class="d-block small">{{ cur.name }}</b>
              <small class="text-muted">{{ cur.subtitle }}</small>
            </div>
          </div>
          @if (cur.type === 'group' && canManageGroups()) {
            <button type="button" class="btn btn-sm border-0 d-inline-flex align-items-center justify-content-center rounded-circle"
              style="width:32px;height:32px;margin-right:auto;background:rgba(239,68,68,.12);color:#ef4444"
              title="حذف گروه" (click)="deleteGroup(cur.id, cur.name)">
              <i class="bi bi-trash3" style="font-size:14px"></i>
            </button>
          }
        </div>
        <div class="flex-grow-1 overflow-auto p-3 d-flex flex-column gap-2" style="max-height:54vh">
          @for (m of messages(); track m.id) {
            <div class="d-flex flex-column" [class.align-items-start]="m.sender_id === meId" [class.align-items-end]="m.sender_id !== meId">
              @if (editingMsgId() === m.id) {
                <div class="d-flex align-items-center gap-1" style="max-width:78%">
                  <input class="form-control form-control-sm" [(ngModel)]="editingBody" (keydown.enter)="saveEditMessage(m.id)" (keydown.escape)="editingMsgId.set(null)">
                  <button type="button" class="btn btn-sm btn-primary border-0 px-2" title="ذخیره" (click)="saveEditMessage(m.id)"><i class="bi bi-check-lg"></i></button>
                  <button type="button" class="btn btn-sm btn-outline-secondary px-2" title="انصراف" (click)="editingMsgId.set(null)"><i class="bi bi-x-lg"></i></button>
                </div>
              } @else {
                <div class="d-flex align-items-end gap-1" style="max-width:78%">
                  <div class="px-3 py-2 rounded-3 small" style="word-break:break-word;white-space:pre-wrap"
                    [style.background]="m.sender_id === meId ? 'var(--primary,#2563eb)' : 'var(--bg,rgba(148,163,184,.16))'"
                    [style.color]="m.sender_id === meId ? '#fff' : 'var(--text,inherit)'">
                    @if (cur.type === 'group' && m.sender_id !== meId) {
                      <b class="d-block pb-1 mb-1" style="font-size:11px;color:var(--primary,#3b82f6);border-bottom:1px solid var(--line,rgba(148,163,184,.3))">{{ m.sender_name }}</b>
                    }
                    <div>{{ m.body }}</div>
                  </div>
                  @if (m.sender_id === meId) {
                    <div class="position-relative">
                      <button type="button" class="btn btn-sm border-0 p-1 text-muted" style="line-height:1"
                        title="گزینه‌های پیام" (click)="openMsgMenuId.set(openMsgMenuId() === m.id ? null : m.id)">
                        <i class="bi bi-three-dots-vertical" style="font-size:13px"></i>
                      </button>
                      @if (openMsgMenuId() === m.id) {
                        <div class="card shadow border-0 position-absolute" style="top:0;right:100%;margin-right:6px;min-width:132px;z-index:40;background:var(--card);border:1px solid var(--line) !important;border-radius:10px;overflow:hidden">
                          <button type="button" class="btn btn-sm border-0 w-100 text-end px-3 py-2 d-flex align-items-center gap-2"
                            style="background:transparent;color:var(--text)" (click)="startEditMessage(m)">
                            <i class="bi bi-pencil" style="font-size:12px"></i><span>ویرایش پیام</span>
                          </button>
                          <button type="button" class="btn btn-sm border-0 w-100 text-end px-3 py-2 d-flex align-items-center gap-2"
                            style="background:transparent;color:#ef4444;border-top:1px solid var(--line) !important" (click)="deleteMessage(m.id)">
                            <i class="bi bi-trash3" style="font-size:12px"></i><span>حذف پیام</span>
                          </button>
                        </div>
                      }
                    </div>
                  }
                </div>
              }
              <small class="text-muted mt-1" style="font-size:10px">{{ m.created_at | fa }}</small>
            </div>
          } @empty {
            <div class="m-auto text-center text-muted small">
              <i class="bi bi-chat-square-text fs-2 d-block mb-2 opacity-50"></i>
              هنوز پیامی ردوبدل نشده است. اولین پیام را ارسال کنید!
            </div>
          }
        </div>
        <form class="p-2 border-top d-flex gap-2" (ngSubmit)="send()">
          <input class="form-control form-control-sm" [(ngModel)]="draft" name="draft" placeholder="پیام خود را بنویسید…" autocomplete="off">
          <button class="btn btn-primary btn-sm px-3 d-inline-flex align-items-center gap-1" type="submit" [disabled]="sending() || !draft.trim()">
            <i class="bi bi-send"></i><span>ارسال</span>
          </button>
        </form>
      } @else {
        <div class="m-auto text-center text-muted p-4">
          <i class="bi bi-chat-dots fs-1 d-block mb-2 opacity-50"></i>
          <div>یک همکار یا گروه را از فهرست سمت چپ انتخاب کنید.</div>
        </div>
      }
    </div>
  </div>
</div>

@if (confirmDeleteGroup(); as dg) {
  <div class="position-fixed top-0 start-0 w-100 h-100 d-flex align-items-center justify-content-center p-3"
    style="background:rgba(15,23,42,.55);backdrop-filter:blur(4px);z-index:1060"
    (click)="confirmDeleteGroup.set(null)">
    <div class="card shadow-lg border-0" style="max-width:400px;width:100%;border-radius:14px;background:var(--card);color:var(--text)"
      (click)="$event.stopPropagation()">
      <div class="card-body p-4 text-center">
        <div class="d-inline-flex align-items-center justify-content-center rounded-circle mb-3"
          style="width:48px;height:48px;background:rgba(239,68,68,.12);color:#ef4444">
          <i class="bi bi-trash3 fs-5"></i>
        </div>
        <h6 class="fw-bold mb-2">حذف گروه چت</h6>
        <p class="small text-muted mb-4">آیا از حذف گروه «<b style="color:var(--text)">{{ dg.name }}</b>» و تمام پیام‌های آن مطمئن هستید؟ این عمل قابل بازگشت نیست.</p>
        <div class="d-flex justify-content-center gap-2">
          <button type="button" class="btn btn-sm btn-danger px-4" (click)="performDeleteGroup(dg.id)">بله، حذف شود</button>
          <button type="button" class="btn btn-sm btn-outline-secondary px-4" (click)="confirmDeleteGroup.set(null)">انصراف</button>
        </div>
      </div>
    </div>
  </div>
}
@if (showMembersModal() && active(); as cur) {
  <div class="position-fixed top-0 start-0 w-100 h-100 d-flex align-items-center justify-content-center p-3"
    style="background:rgba(15,23,42,.55);backdrop-filter:blur(4px);z-index:1060"
    (click)="showMembersModal.set(false)">
    <div class="card shadow-lg border-0" style="max-width:440px;width:100%;border-radius:14px;background:var(--card);color:var(--text)"
      (click)="$event.stopPropagation()">
      <div class="card-header d-flex align-items-center justify-content-between" style="background:transparent;border-bottom:1px solid var(--line)">
        <span class="fw-bold small d-inline-flex align-items-center gap-2"><i class="bi bi-people text-primary"></i>اعضای گروه «{{ cur.name }}»</span>
        <button type="button" class="btn-close btn-sm" (click)="showMembersModal.set(false)"></button>
      </div>
      <div class="card-body p-3">
        @if (canManageGroups()) {
          <input class="form-control form-control-sm mb-2" [(ngModel)]="memberSearch" placeholder="جستجو در نام یا نقش کاربر…">
          @if (memberSearch.trim()) {
            <div class="d-flex flex-column gap-1 mb-2 overflow-auto" style="max-height:150px">
              @for (u of availableToAdd(); track u.id) {
                <div class="d-flex align-items-center justify-content-between gap-2 px-2 py-1 rounded-3" style="background:var(--bg,rgba(148,163,184,.12))">
                  <span class="small text-truncate"><b>{{ u.name }}</b> <span class="text-muted">({{ u.role_label }})</span></span>
                  <button type="button" class="btn btn-sm btn-primary py-0 px-2 text-nowrap flex-shrink-0" (click)="addMemberById(cur.id, u.id)">افزودن</button>
                </div>
              } @empty {
                <div class="small text-muted px-2 py-1">کاربری مطابق جستجو یافت نشد.</div>
              }
            </div>
          }
          <div class="d-flex gap-2 mb-3">
            <select class="form-select form-select-sm" [(ngModel)]="addMemberId">
              <option [ngValue]="0">انتخاب کاربر از فهرست…</option>
              @for (u of availableToAddAll(); track u.id) {
                <option [ngValue]="u.id">{{ u.name }} ({{ u.role_label }})</option>
              }
            </select>
            <button type="button" class="btn btn-sm btn-primary px-3 text-nowrap flex-shrink-0" [disabled]="!addMemberId" (click)="addMemberToGroup(cur.id)">افزودن</button>
          </div>
        }
        <div class="d-flex flex-column gap-2 overflow-auto" style="max-height:50vh">
          @for (gm of groupMembers(); track gm.id) {
            <div class="d-flex align-items-center gap-2 px-2 py-2 rounded-3" style="background:var(--bg,rgba(148,163,184,.12))">
              <span class="avatar" style="width:30px;height:30px;font-size:12px;flex-shrink:0">{{ (gm.name || '?').slice(0,1) }}</span>
              <div class="flex-grow-1 text-truncate">
                <b class="d-block small text-truncate">{{ gm.name }}</b>
                <small class="text-muted">{{ gm.role_label }}@if (gm.unit) { · {{ gm.unit }}}</small>
              </div>
              @if (canManageGroups() && gm.id !== meId) {
                <button type="button" class="btn btn-sm border-0 rounded-circle d-inline-flex align-items-center justify-content-center"
                  style="width:28px;height:28px;background:rgba(239,68,68,.12);color:#ef4444"
                  title="حذف از گروه" (click)="removeMemberFromGroup(cur.id, gm.id)">
                  <i class="bi bi-x-lg" style="font-size:12px"></i>
                </button>
              }
            </div>
          } @empty {
            <div class="text-center small text-muted py-3">عضوی یافت نشد.</div>
          }
        </div>
      </div>
    </div>
  </div>
}
`,
})
export class Chat implements OnInit {
  private api = inject(ApiService);
  private auth = inject(AuthService);
  private toast = inject(ToastService);

  meId = this.auth.user()?.id || 0;
  users = signal<any[]>([]);
  groups = signal<any[]>([]);
  canManageGroups = signal(false);
  isSuperAdmin = signal(false);
  expandedOrg = signal<string | null>(null);
  active = signal<ChatTarget | null>(null);
  messages = signal<any[]>([]);
  showGroupModal = signal(false);
  confirmDeleteGroup = signal<{ id: number; name: string } | null>(null);
  showMembersModal = signal(false);
  groupMembers = signal<any[]>([]);
  addMemberId = 0;
  memberSearch = '';
  editingMsgId = signal<number | null>(null);
  openMsgMenuId = signal<number | null>(null);
  editingBody = '';
  selectedMembers = signal<number[]>([]);
  busyGroup = signal(false);
  sending = signal(false);

  search = '';
  draft = '';
  groupName = '';

  private autoSub = inject(AutoRefreshService).ticks$.pipe(takeUntilDestroyed()).subscribe(() => {
    this.loadPeers(true);
    if (this.active()) this.loadMessages(true);
  });

  ngOnInit() {
    this.loadPeers(false);
  }

  orgGroups() {
    const map = new Map<string, any[]>();
    for (const u of this.users()) {
      const org = u.org || 'بدون سازمان';
      if (!map.has(org)) map.set(org, []);
      map.get(org)!.push(u);
    }
    return Array.from(map.entries()).map(([org, users]) => ({
      org,
      users,
      unread: users.reduce((sum, x) => sum + (+x.unread || 0), 0),
    }));
  }

  toggleOrg(org: string) {
    this.expandedOrg.set(this.expandedOrg() === org ? null : org);
  }

  filteredUsers() {
    const q = this.search.trim().toLowerCase();
    return this.users().filter(u => !q || `${u.name} ${u.role_label} ${u.unit} ${u.org || ''}`.toLowerCase().includes(q));
  }

  filteredGroups() {
    const q = this.search.trim().toLowerCase();
    return this.groups().filter(g => !q || `${g.name}`.toLowerCase().includes(q));
  }

  loadPeers(silent: boolean) {
    this.api.get('chat/peers').subscribe({
      next: (r: any) => {
        this.users.set(r.users || []);
        this.groups.set(r.groups || []);
        const cur = this.active();
        if (cur?.type === 'group') {
          const g = (r.groups || []).find((x: any) => x.id === cur.id);
          if (g) this.active.set({ ...cur, subtitle: (g.member_count || 1) + ' عضو' });
        }
        this.canManageGroups.set(!!r.can_manage_groups);
        this.isSuperAdmin.set(!!r.is_super_admin);
      },
      error: e => { if (!silent) this.toast.error(e); },
    });
  }

  selectTarget(t: ChatTarget) {
    this.active.set(t);
    this.loadMessages(false);
  }

  loadMessages(silent: boolean) {
    const cur = this.active();
    if (!cur) return;
    const params = cur.type === 'group' ? { type: 'group', group_id: cur.id } : { type: 'dm', peer_id: cur.id };
    this.api.get('chat/messages', params).subscribe({
      next: (r: any) => {
        this.messages.set(r.results || []);
        this.loadPeers(true);
      },
      error: e => { if (!silent) this.toast.error(e); },
    });
  }

  send() {
    const cur = this.active();
    const body = this.draft.trim();
    if (!cur || !body) return;
    this.sending.set(true);
    const payload = cur.type === 'group'
      ? { type: 'group', group_id: cur.id, body }
      : { type: 'dm', peer_id: cur.id, body };
    this.api.post('chat/messages', payload).subscribe({
      next: () => {
        this.draft = '';
        this.sending.set(false);
        this.loadMessages(true);
      },
      error: e => { this.sending.set(false); this.toast.error(e); },
    });
  }

  toggleMember(id: number) {
    const cur = this.selectedMembers();
    this.selectedMembers.set(cur.includes(id) ? cur.filter(x => x !== id) : [...cur, id]);
  }

  createGroup() {
    const name = this.groupName.trim();
    if (!name) return;
    this.busyGroup.set(true);
    this.api.post('chat/groups', { name, member_ids: this.selectedMembers() }).subscribe({
      next: () => {
        this.busyGroup.set(false);
        this.groupName = '';
        this.selectedMembers.set([]);
        this.showGroupModal.set(false);
        this.toast.ok('گروه چت ساخته شد.');
        this.loadPeers(true);
      },
      error: e => { this.busyGroup.set(false); this.toast.error(e); },
    });
  }

  deleteGroup(id: number, name: string) {
    this.confirmDeleteGroup.set({ id, name });
  }

  performDeleteGroup(id: number) {
    this.confirmDeleteGroup.set(null);
    this.api.delete(`chat/groups/${id}`).subscribe({
      next: () => {
        this.active.set(null);
        this.messages.set([]);
        this.toast.ok('گروه حذف شد.');
        this.loadPeers(true);
      },
      error: e => this.toast.error(e),
    });
  }

  openGroupMembers(id: number) {
    this.addMemberId = 0;
    this.memberSearch = '';
    this.showMembersModal.set(true);
    this.api.get(`chat/groups/${id}/members`).subscribe({
      next: (r: any) => this.groupMembers.set(r.results || []),
      error: e => this.toast.error(e),
    });
  }

  availableToAddAll() {
    const ids = new Set(this.groupMembers().map(m => m.id));
    return this.users().filter(u => !ids.has(u.id));
  }

  availableToAdd() {
    const q = this.memberSearch.trim().toLowerCase();
    return this.availableToAddAll().filter(u => !q || `${u.name} ${u.role_label} ${u.unit || ''}`.toLowerCase().includes(q));
  }

  addMemberById(groupId: number, userId: number) {
    this.addMemberId = userId;
    this.addMemberToGroup(groupId);
  }

  addMemberToGroup(groupId: number) {
    const uid = +this.addMemberId;
    if (!uid) return;
    this.api.post(`chat/groups/${groupId}/members`, { user_id: uid }).subscribe({
      next: () => {
        this.addMemberId = 0;
        this.toast.ok('عضو اضافه شد.');
        this.openGroupMembers(groupId);
        this.loadPeers(true);
      },
      error: e => this.toast.error(e),
    });
  }

  removeMemberFromGroup(groupId: number, userId: number) {
    this.api.delete(`chat/groups/${groupId}/members/${userId}`).subscribe({
      next: () => {
        this.toast.ok('عضو حذف شد.');
        this.openGroupMembers(groupId);
        this.loadPeers(true);
      },
      error: e => this.toast.error(e),
    });
  }

  startEditMessage(m: any) {
    this.openMsgMenuId.set(null);
    this.editingMsgId.set(m.id);
    this.editingBody = m.body || '';
  }

  deleteMessage(id: number) {
    this.openMsgMenuId.set(null);
    this.api.delete(`chat/messages/${id}`).subscribe({
      next: () => {
        this.loadMessages(true);
      },
      error: e => this.toast.error(e),
    });
  }

  saveEditMessage(id: number) {
    const body = this.editingBody.trim();
    if (!body) return;
    this.api.patch(`chat/messages/${id}`, { body }).subscribe({
      next: () => {
        this.editingMsgId.set(null);
        this.editingBody = '';
        this.loadMessages(true);
      },
      error: e => this.toast.error(e),
    });
  }
}
