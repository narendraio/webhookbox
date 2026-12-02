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
