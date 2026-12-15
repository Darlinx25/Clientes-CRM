import { beforeEach, describe, expect, test, vi } from 'vitest';

vi.mock('./client', () => ({
  API_BASE_URL: '/api/v1',
  apiFetch: vi.fn(),
  getAuthHeaders: () => ({ 'Content-Type': 'application/json' }),
  parseErrorResponse: async () => new Error('request failed'),
}));

import { apiFetch } from './client';
import {
  getNoteBillingConfig,
  updateNoteBillingConfig,
  updateNoteBillingStatus,
} from './noteBilling';

const mockedFetch = vi.mocked(apiFetch);
const config = {
  pending: { label: 'Pendiente de facturar', color: '#f2c94c' },
  not_invoiced: { label: 'No se factura', color: '#9e9e9e' },
  invoiced: { label: 'Facturado', color: '#27ae60' },
};

describe('note billing API', () => {
  beforeEach(() => {
    mockedFetch.mockReset();
    mockedFetch.mockResolvedValue(new Response(JSON.stringify(config), { status: 200 }));
  });

  test('reads labels from the authenticated endpoint', async () => {
    expect(await getNoteBillingConfig()).toEqual(config);
    expect(mockedFetch).toHaveBeenCalledWith('/api/v1/note-billing-config', { headers: { 'Content-Type': 'application/json' } });
  });

  test('sends status changes to the dedicated permission-protected endpoint', async () => {
    await updateNoteBillingStatus(7, 'invoiced');
    expect(mockedFetch).toHaveBeenCalledWith('/api/v1/notes/7/billing-status', {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ status: 'invoiced' }),
    });
  });

  test('saves all label options in one request', async () => {
    const changed = { ...config, invoiced: { label: 'Cobrado', color: '#27ae60' } };
    mockedFetch.mockResolvedValueOnce(new Response(JSON.stringify(changed), { status: 200 }));
    expect(await updateNoteBillingConfig(changed)).toEqual(changed);
    expect(mockedFetch).toHaveBeenCalledWith('/api/v1/admin/note-billing-config', {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(changed),
    });
  });
});
