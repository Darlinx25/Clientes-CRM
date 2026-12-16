// Global default date range: readable by every user, editable by admins.
import { apiFetch, API_BASE_URL, getAuthHeaders, parseErrorResponse } from './client';

export interface TimelineSettings {
  months: number;
}

export async function getTimelineSettings(): Promise<TimelineSettings> {
  const response = await apiFetch(`${API_BASE_URL}/timeline-settings`, {
    headers: getAuthHeaders(),
  });
  if (!response.ok) throw await parseErrorResponse(response);
  return response.json();
}

export async function updateTimelineSettings(settings: TimelineSettings): Promise<TimelineSettings> {
  const response = await apiFetch(`${API_BASE_URL}/admin/timeline-settings`, {
    method: 'PUT',
    headers: getAuthHeaders(),
    body: JSON.stringify(settings),
  });
  if (!response.ok) throw await parseErrorResponse(response);
  return response.json();
}
