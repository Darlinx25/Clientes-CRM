import { apiFetch, API_BASE_URL, getAuthHeaders, parseErrorResponse } from './client';

export interface WorkItem {
  ID: number;
  title: string;
  content: string;
  date: string;
  billing_status?: 'pending' | 'not_invoiced' | 'invoiced';
  contact_id: number;
  CreatedAt: string;
  UpdatedAt: string;
  DeletedAt?: string | null;
  deleted_at?: string | null;
  original_title?: string;
  original_content?: string;
  author_name?: string;
  edited_by_name?: string;
  contact?: { ID: number; firstname: string; lastname: string; nickname?: string };
}

export interface WorksResponse {
  works: WorkItem[];
  total?: number;
  page?: number;
  limit?: number;
}

export interface GetWorksParams {
  page?: number;
  limit?: number;
  search?: string;
  fromDate?: string;
  toDate?: string;
}

function buildParams(params: GetWorksParams = {}) {
  const qp = new URLSearchParams({ page: String(params.page || 1), limit: String(params.limit || 25) });
  const search = params.search?.trim();
  if (search) qp.append('search', search);
  if (params.fromDate) qp.append('fromDate', params.fromDate);
  if (params.toDate) qp.append('toDate', params.toDate);
  return qp.toString();
}

export async function getWorks(params: GetWorksParams = {}): Promise<WorksResponse> {
  const response = await apiFetch(`${API_BASE_URL}/works?${buildParams(params)}`, { headers: getAuthHeaders() });
  if (!response.ok) throw await parseErrorResponse(response);
  return response.json();
}

export async function getContactWorks(contactId: string | number, params: GetWorksParams = {}): Promise<WorksResponse> {
  const response = await apiFetch(`${API_BASE_URL}/contacts/${contactId}/works?${buildParams(params)}`, { headers: getAuthHeaders() });
  if (!response.ok) throw await parseErrorResponse(response);
  return response.json();
}

// Archived (soft-deleted) works for one client, shown only in a discreet view.
export async function getDeletedContactWorks(contactId: string | number): Promise<WorksResponse> {
  const response = await apiFetch(`${API_BASE_URL}/contacts/${contactId}/works?deleted=true`, { headers: getAuthHeaders() });
  if (!response.ok) throw await parseErrorResponse(response);
  return response.json();
}

export async function createWork(data: { title: string; content: string; date: string; contact_id: number }): Promise<WorkItem> {
  const response = await apiFetch(`${API_BASE_URL}/works`, { method: 'POST', headers: getAuthHeaders(), body: JSON.stringify(data) });
  if (!response.ok) throw await parseErrorResponse(response);
  return (await response.json()).work;
}

export async function updateWork(id: number, data: { title: string; content: string; date: string; contact_id: number }): Promise<WorkItem> {
  const response = await apiFetch(`${API_BASE_URL}/works/${id}`, { method: 'PUT', headers: getAuthHeaders(), body: JSON.stringify(data) });
  if (!response.ok) throw await parseErrorResponse(response);
  return (await response.json()).work;
}

export async function deleteWork(id: number): Promise<void> {
  const response = await apiFetch(`${API_BASE_URL}/works/${id}`, { method: 'DELETE', headers: getAuthHeaders() });
  if (!response.ok) throw await parseErrorResponse(response);
}

export async function updateWorkBillingStatus(id: number, status: 'pending' | 'not_invoiced' | 'invoiced'): Promise<void> {
  const response = await apiFetch(`${API_BASE_URL}/works/${id}/billing-status`, {
    method: 'PATCH', headers: getAuthHeaders(), body: JSON.stringify({ status }),
  });
  if (!response.ok) throw await parseErrorResponse(response);
}

async function downloadXlsx(response: Response, fallback: string) {
  if (!response.ok) throw await parseErrorResponse(response);
  const blob = await response.blob();
  const disposition = response.headers.get('Content-Disposition') || '';
  const match = disposition.match(/filename="([^"]+)"/);
  const filename = match?.[1] || fallback;
  const href = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = href; a.download = filename; document.body.appendChild(a); a.click(); a.remove(); URL.revokeObjectURL(href);
}

export async function exportWorksXLSX(params: GetWorksParams = {}): Promise<void> {
  const url = new URL(`${API_BASE_URL}/works/export`, window.location.origin);
  const search = params.search?.trim();
  if (search) url.searchParams.set('search', search);
  if (params.fromDate) url.searchParams.set('fromDate', params.fromDate);
  if (params.toDate) url.searchParams.set('toDate', params.toDate);
  const response = await apiFetch(url.toString(), { method: 'GET', headers: getAuthHeaders() });
  await downloadXlsx(response, `trabajos-${new Date().toISOString().slice(0, 10)}.xlsx`);
}

export async function exportContactWorksXLSX(contactId: string | number, params: GetWorksParams = {}): Promise<void> {
  const url = new URL(`${API_BASE_URL}/contacts/${contactId}/works/export`, window.location.origin);
  const search = params.search?.trim();
  if (search) url.searchParams.set('search', search);
  if (params.fromDate) url.searchParams.set('fromDate', params.fromDate);
  if (params.toDate) url.searchParams.set('toDate', params.toDate);
  const response = await apiFetch(url.toString(), { method: 'GET', headers: getAuthHeaders() });
  await downloadXlsx(response, `trabajos-cliente-${new Date().toISOString().slice(0, 10)}.xlsx`);
}
