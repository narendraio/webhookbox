export interface User {
  id: string;
  email: string;
  name: string;
  created_at: string;
  updated_at: string;
}

export interface Project {
  id: string;
  owner_id: string;
  name: string;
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
  received_at: string;
}

export interface EventDetail extends Omit<EventSummary, "endpoint_name"> {
  endpoint_name: string;
  query: Record<string, string[]>;
  headers: Record<string, string[]>;
  body_base64: string;
  body_text: string | null;
  signature_valid: boolean | null;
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
