import { beforeEach, describe, expect, test, vi } from 'vitest';

vi.mock('./client', () => ({
  API_BASE_URL: '/api/v1',
  apiFetch: vi.fn(),
  getAuthHeaders: () => ({ 'Content-Type': 'application/json' }),
  parseErrorResponse: async () => new Error('request failed'),
}));

import { apiFetch } from './client';
import { getTimelineSettings, updateTimelineSettings } from './timelineSettings';

const mockedFetch = vi.mocked(apiFetch);

describe('timeline settings API', () => {
  beforeEach(() => {
    mockedFetch.mockReset();
    mockedFetch.mockResolvedValue(new Response(JSON.stringify({ months: 6 }), { status: 200 }));
  });

  test('reads the global setting with any authenticated session', async () => {
    expect(await getTimelineSettings()).toEqual({ months: 6 });
    expect(mockedFetch).toHaveBeenCalledWith('/api/v1/timeline-settings', {
      headers: { 'Content-Type': 'application/json' },
    });
  });

  test('saves the months value', async () => {
    expect(await updateTimelineSettings({ months: 0 })).toEqual({ months: 6 });
    expect(mockedFetch).toHaveBeenCalledWith('/api/v1/admin/timeline-settings', {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ months: 0 }),
    });
  });
});
