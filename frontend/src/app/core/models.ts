export interface Choice { value: string; label: string; }
export type Perms = Record<string, boolean>;
export interface Me {
  id: number; username: string; name: string; email: string; phone: string; role: string; role_label: string;
  job_title: string; company: string; org_id: number | null; org: string | null; unit_id: number | null; unit: string | null;
  perms: Perms;
}
export interface Page<T = any> { count: number; page: number; pages: number; page_size: number; results: T[]; [k: string]: any; }
export interface Meta {
  company: string; today: string; roles: Choice[]; task_statuses: Choice[]; priorities: Choice[]; task_types: Choice[];
  ticket_statuses: Choice[]; unit_kinds: Choice[]; letter_statuses: Choice[]; letter_kinds: Choice[]; review_statuses: Choice[];
  followup_statuses: Choice[]; severities: Choice[]; payment_statuses: Choice[]; payment_methods: Choice[]; project_statuses: Choice[];
  audit_categories: Choice[]; worker_moves: Record<string, string[]>; agent_llm: boolean;
}
