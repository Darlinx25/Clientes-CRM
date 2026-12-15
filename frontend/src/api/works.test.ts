import { beforeEach, describe, expect, test, vi } from 'vitest';

vi.mock('./client', () => ({
  API_BASE_URL: '/api/v1',
  apiFetch: vi.fn(),
  getAuthHeaders: () => ({ 'Content-Type': 'application/json' }),
  parseErrorResponse: async () => new Error('request failed'),
}));

import { apiFetch } from './client';
import {
  createWork,
  exportContactWorksXLSX,
  getContactWorks,
  getDeletedContactWorks,
  getWorks,
  updateWorkBillingStatus,
} from './works';

const mockedFetch = vi.mocked(apiFetch);

describe('works API', () => {
  beforeEach(() => {
    mockedFetch.mockReset();
    mockedFetch.mockResolvedValue(new Response(JSON.stringify({ works: [], total: 0 }), { status: 200 }));
  });

  test('lists works with search and date filters', async () => {
    await getWorks({ page: 2, limit: 15, search: 'balance', fromDate: '2026-01-01', toDate: '2026-01-31' });
    expect(mockedFetch).toHaveBeenCalledWith(
      '/api/v1/works?page=2&limit=15&search=balance&fromDate=2026-01-01&toDate=2026-01-31',
      { headers: { 'Content-Type': 'application/json' } },
    );
  });

  test('lists works for one client', async () => {
    await getContactWorks(8, { page: 1, limit: 10 });
    expect(mockedFetch).toHaveBeenCalledWith('/api/v1/contacts/8/works?page=1&limit=10', {
      headers: { 'Content-Type': 'application/json' },
    });
  });

  test('lists archived works for one client', async () => {
    await getDeletedContactWorks(8);
    expect(mockedFetch).toHaveBeenCalledWith('/api/v1/contacts/8/works?deleted=true', {
      headers: { 'Content-Type': 'application/json' },
    });
  });

  test('creates a work and changes billing status through dedicated endpoints', async () => {
    mockedFetch.mockResolvedValueOnce(new Response(JSON.stringify({ work: { ID: 4 } }), { status: 201 }));
    expect(await createWork({ title: 'Balance', content: 'Balance anual', date: '2026-01-01T00:00:00Z', contact_id: 8 })).toEqual({ ID: 4 });
    expect(mockedFetch).toHaveBeenCalledWith('/api/v1/works', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ title: 'Balance', content: 'Balance anual', date: '2026-01-01T00:00:00Z', contact_id: 8 }),
    });

    await updateWorkBillingStatus(4, 'invoiced');
    expect(mockedFetch).toHaveBeenCalledWith('/api/v1/works/4/billing-status', {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ status: 'invoiced' }),
    });
  });

  test('exports one client works respecting filters', async () => {
    const blob = new Blob(['xlsx'], { type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet' });
    mockedFetch.mockResolvedValueOnce(new Response(blob, {
      status: 200,
      headers: { 'Content-Disposition': 'attachment; filename="trabajos-cliente.xlsx"' },
    }));
    const click = vi.fn();
    const originalCreateElement = document.createElement.bind(document);
    const createElement = vi.spyOn(document, 'createElement').mockImplementation((tag: string) => {
      const el = originalCreateElement(tag);
      if (tag === 'a') {
        (el as HTMLAnchorElement).click = click;
      }
      return el;
    });
    Object.defineProperty(URL, 'createObjectURL', { configurable: true, value: vi.fn(() => 'blob:test') });
    Object.defineProperty(URL, 'revokeObjectURL', { configurable: true, value: vi.fn() });

    await exportContactWorksXLSX(8, { search: 'despido', fromDate: '2026-01-01' });

    expect(mockedFetch).toHaveBeenCalledWith(
      expect.stringContaining('/api/v1/contacts/8/works/export?search=despido&fromDate=2026-01-01'),
      { method: 'GET', headers: { 'Content-Type': 'application/json' } },
    );
    expect(click).toHaveBeenCalled();
    createElement.mockRestore();
  });
});
