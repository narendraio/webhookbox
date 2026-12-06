export interface User {
  id: string;
  email: string;
  name: string;
  created_at: string;
  updated_at: string;
}

export type ProjectRole = "owner" | "editor" | "viewer";

export interface Project {
  id: string;
  owner_id: string;
  name: string;
  role?: ProjectRole;
  created_at: string;
  updated_at: string;
}

export interface ProjectSettings {
  project_id: string;
  retention_days: number;
  updated_at: string;
}

export interface ApiKey {
  id: string;
  project_id: string;
  created_by: string | null;
  name: string;
  prefix: string;
  last_used_at: string | null;
  expires_at: string | null;
  revoked_at: string | null;
  created_at: string;
  updated_at: string;
}

export interface CreatedApiKey extends ApiKey {
  key: string;
}

export interface MeResponse {
  user: User;
  projects: Project[];
}

export interface ListResponse<T> {
  data: T[];
}

export interface Endpoint {
  id: string;
  project_id: string;
  name: string;
  token: string;
  url: string;
  enabled: boolean;
  response_status: number;
  response_headers: Record<string, string>;
  response_body: string;
  response_delay_ms: number;
  signature_scheme: string | null;
  signing_secret?: string | null;
  json_schema: unknown | null;
  created_at: string;
  updated_at: string;
}

export interface EndpointWithStats extends Endpoint {
  event_count: number;
  last_event_at: string | null;
}

export interface EventSummary {
  id: string;
  endpoint_id: string;
  project_id: string;
  endpoint_name: string;
  method: string;
  path: string;
  body_size: number;
  content_type: string;
  source_ip: string;
  response_status: number;
  duration_us: number;
  matched_rule_name: string | null;
  schema_valid: boolean | null;
  received_at: string;
}

export interface EventDetail extends Omit<EventSummary, "endpoint_name"> {
  endpoint_name: string;
  query: Record<string, string[]>;
  headers: Record<string, string[]>;
  body_base64: string;
  body_text: string | null;
  signature_valid: boolean | null;
  schema_errors: SchemaIssue[] | null;
}

export interface SchemaIssue {
  path: string;
  keyword: string;
  message: string;
}

export interface Paginated<T> {
  data: T[];
  page: number;
  per_page: number;
  total: number;
}

export interface ProjectStats {
  endpoints: number;
  enabled_endpoints: number;
  events_24h: number;
  success_24h: number;
  events_total: number;
  hourly: number[];
}

export type RuleField = "method" | "path" | "header" | "query" | "body" | "json";
export type RuleOp =
  | "equals"
  | "not_equals"
  | "contains"
  | "not_contains"
  | "starts_with"
  | "regex"
  | "exists"
  | "not_exists";

export interface RuleCondition {
  field: RuleField;
  key?: string;
  op: RuleOp;
  value?: string;
}

export interface ResponseRule {
  id?: string;
  name: string;
  enabled: boolean;
  match_mode: "all" | "any";
  conditions: RuleCondition[];
  every_nth: number | null;
  probability: number | null;
  response_status: number;
  response_headers: Record<string, string>;
  response_body: string;
  response_delay_ms: number;
}

export type AlertTrigger = "event" | "status_class" | "silence";
export type AlertChannel = "slack" | "discord" | "webhook" | "email";

export interface AlertRule {
  id: string;
  project_id: string;
  endpoint_id: string | null;
  name: string;
  enabled: boolean;
  trigger: AlertTrigger;
  status_class: 4 | 5 | null;
  silence_minutes: number | null;
  channel: AlertChannel;
  target: string;
  cooldown_minutes: number;
  silence_notified: boolean;
  last_triggered_at: string | null;
  last_error: string | null;
  email_available: boolean;
  created_at: string;
}

export interface AlertDelivery {
  id: string;
  success: boolean;
  message: string;
  error: string | null;
  is_test: boolean;
  created_at: string;
}

export interface Member {
  user_id: string;
  email: string;
  name: string;
  role: ProjectRole;
  created_at: string;
}

export interface Invitation {
  id: string;
  project_id: string;
  project_name?: string;
  email: string;
  role: "editor" | "viewer";
  expires_at: string;
  created_at: string;
}

export interface Share {
  id: string;
  event_id: string;
  redact_sensitive: boolean;
  expires_at: string;
  created_at: string;
}
