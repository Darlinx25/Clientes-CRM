// Note billing labels/colors and status changes.
import { apiFetch, API_BASE_URL, getAuthHeaders, parseErrorResponse } from './client';

export type NoteBillingStatus = 'pending' | 'not_invoiced' | 'invoiced';

export interface NoteBillingOption {
  label: string;
  color: string;
}

export interface NoteBillingConfig {
  pending: NoteBillingOption;
  not_invoiced: NoteBillingOption;
  invoiced: NoteBillingOption;
}

export async function getNoteBillingConfig(): Promise<NoteBillingConfig> {
  const response = await apiFetch(`${API_BASE_URL}/note-billing-config`, {
    headers: getAuthHeaders(),
  });
  if (!response.ok) throw await parseErrorResponse(response);
  return response.json();
}

export async function updateNoteBillingConfig(config: NoteBillingConfig): Promise<NoteBillingConfig> {
  const response = await apiFetch(`${API_BASE_URL}/admin/note-billing-config`, {
    method: 'PUT',
    headers: getAuthHeaders(),
    body: JSON.stringify(config),
  });
  if (!response.ok) throw await parseErrorResponse(response);
  return response.json();
}

export async function updateNoteBillingStatus(
  id: number,
  status: NoteBillingStatus
): Promise<void> {
  const response = await apiFetch(`${API_BASE_URL}/notes/${id}/billing-status`, {
    method: 'PATCH',
    headers: getAuthHeaders(),
    body: JSON.stringify({ status }),
  });
  if (!response.ok) throw await parseErrorResponse(response);
}
