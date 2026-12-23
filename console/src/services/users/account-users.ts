import type { HttpClient } from '@/services/core/httpClient';

export type AssignedProject = {
  project_id: string;
  project_name: string;
  project_logo_url?: string | null;
  role_id: string;
  role_name: string;
  external_user_id?: string | null;
  is_active: boolean;
};

export type AccountUser = {
  id: string;
  created_at: string;
  updated_at: string;
  display_name: string;
  email?: string | null;
  avatar_url?: string | null;
  is_active: boolean;
  is_email_verified: boolean;
  projects: AssignedProject[];
};

export type AccountUserInput = {
  display_name: string;
  email: string;
  password?: string;
  avatar_url?: string;
  is_active: boolean;
  projects: Array<{ project_id: string; role_id: string; external_user_id?: string }>;
};

export type AccountUserPagination = {
  page_num: number;
  page_size: number;
  total_data: number;
};

type Result<T> = {
  success: boolean;
  data: T;
  pagination?: AccountUserPagination;
  error?: { message?: string };
};

export type AccountUserListParams = {
  search?: string;
  project_id?: string;
  is_active?: boolean;
  is_verified?: boolean;
  sort_by?: string;
  sort_dir?: string;
  page_num?: number;
  page_size?: number;
};

const endpoint = (base: string) => `${base.replace(/\/$/, '')}/api/v1/users`;

async function request<T>(promise: Promise<{ data: Result<T> }>, fallback: string): Promise<Result<T>> {
  try {
    const response = await promise;
    if (!response.data?.success) throw new Error(response.data?.error?.message || fallback);
    return response.data;
  } catch (error: unknown) {
    const e = error as { response?: { data?: { error?: { message?: string } } }; message?: string };
    throw new Error(e.response?.data?.error?.message || e.message || fallback);
  }
}

export async function fetchAccountUsers(client: HttpClient, base: string, params: AccountUserListParams = {}) {
  const r = await request(
    client.instanceRef.get<Result<AccountUser[]>>(endpoint(base), { params }),
    'Failed to load users',
  );
  return { data: r.data ?? [], pagination: r.pagination };
}

export async function fetchAccountUser(client: HttpClient, base: string, id: string) {
  return (await request(client.instanceRef.get<Result<AccountUser>>(`${endpoint(base)}/${id}`), 'Failed to load user')).data;
}

export async function createAccountUser(client: HttpClient, base: string, body: AccountUserInput) {
  return (await request(client.instanceRef.post<Result<AccountUser>>(endpoint(base), body), 'Failed to add user')).data;
}

export async function updateAccountUser(client: HttpClient, base: string, id: string, body: AccountUserInput) {
  return (await request(client.instanceRef.put<Result<AccountUser>>(`${endpoint(base)}/${id}`, body), 'Failed to save user')).data;
}

export async function removeAccountUser(client: HttpClient, base: string, id: string) {
  await request(client.instanceRef.delete<Result<null>>(`${endpoint(base)}/${id}`), 'Failed to remove user');
}
