// Single menu definition used by the sidebar, the dashboard quick-nav and permissions.
export interface NavItem {
  label: string;
  icon: string;
  link: string;
  perm?: string;
  query?: any;
  count?: 'inbox' | 'mail' | 'chat' | 'notifications' | 'letters' | 'followups';
}
export interface NavSection { title: string; items: NavItem[]; }

export const MENU: NavSection[] = [
  { title: 'کارتابل', items: [
    { label: 'داشبورد', icon: 'speedometer2', link: '/dashboard' },
    { label: 'کارتابل تسک‌های من', icon: 'inbox', link: '/tasks', query: { mine: 'inbox' }, count: 'inbox' },
    { label: 'پیام‌ها و ایمیل', icon: 'envelope', link: '/mail', perm: 'mail', count: 'mail' },
    { label: 'چت باکس', icon: 'chat-dots', link: '/chat', count: 'chat' },
    { label: 'اعلان‌ها', icon: 'bell', link: '/notifications', count: 'notifications' },
    { label: 'سطل زباله', icon: 'trash3', link: '/trash' },
  ] },
  { title: 'کار و پروژه', items: [
    { label: 'جستجوی پیشرفته تسک‌ها', icon: 'search', link: '/tasks' },
    { label: 'انبار تسک (ارجاع و امتیاز)', icon: 'boxes', link: '/task-store', perm: 'task_store' },
    { label: 'تعریف تسک / درخواست', icon: 'plus-square', link: '/tasks/new', perm: 'tasks_create' },
    { label: 'پروژه‌ها و بردها', icon: 'kanban', link: '/projects', perm: 'projects' },
    { label: 'تیکت‌های پشتیبانی', icon: 'headset', link: '/tickets', perm: 'tickets' },
    { label: 'ایجنت راهکار', icon: 'robot', link: '/agent' },
  ] },
  { title: 'نظارت', items: [
    { label: 'دفتر نامه‌ها', icon: 'file-earmark-text', link: '/letters', perm: 'letters', count: 'letters' },
    { label: 'بررسی سورس‌ها', icon: 'code-square', link: '/reviews', perm: 'code_reviews' },
    { label: 'اطلاع‌رسانی و پیگیری', icon: 'flag', link: '/followups', perm: 'followups', count: 'followups' },
  ] },
  { title: 'مدیریت', items: [
    { label: 'کاربران و نقش‌ها', icon: 'people', link: '/admin/users', perm: 'users' },
    { label: 'واحدها و ظرفیت', icon: 'building', link: '/admin/units', perm: 'units' },
  ] },
  { title: 'گزارش‌ها', items: [
    { label: 'گزارش عملکرد و روندها', icon: 'bar-chart-line', link: '/reports', perm: 'reports' },
    { label: 'گزارش امتیازها و عملکرد', icon: 'award', link: '/points', perm: 'my_score' },
    { label: 'گزارش رضایت مشتریان', icon: 'emoji-smile', link: '/satisfaction', perm: 'satisfaction' },
    { label: 'گزارش واریزی‌ها', icon: 'cash-coin', link: '/payments', perm: 'payments' },
    { label: 'گزارش فعالیت‌ها (لاگ ممیزی)', icon: 'shield-check', link: '/admin/audit', perm: 'audit' },
  ] },
  { title: 'پلتفرم', items: [
    { label: 'سازمان‌ها', icon: 'buildings', link: '/admin/orgs', perm: 'orgs' },
    { label: 'API و پایش سلامت', icon: 'plug', link: '/admin/api', perm: 'api_explorer' },
    { label: 'کنسول و دانش ایجنت', icon: 'cpu', link: '/admin/agent', perm: 'agent_console' },
  ] },
];

export function allowedSections(perms: Record<string, boolean>): NavSection[] {
  return MENU.map(s => ({ ...s, items: s.items.filter(i => !i.perm || perms[i.perm]) })).filter(s => s.items.length);
}
