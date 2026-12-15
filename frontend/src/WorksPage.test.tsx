import { beforeEach, test, expect, vi } from 'vitest';
import { render, waitFor } from '@testing-library/react';
import { getWorks } from './api/works';
import { getTimelineSettings } from './api/timelineSettings';
import { isoMonthsAgo } from './utils/timeline';
import WorksPage from './WorksPage';
import { DateFormatProvider } from './DateFormatProvider';
import './i18n/config';

vi.mock('./api/works', () => ({
  getWorks: vi.fn(async () => ({ works: [], total: 0 })),
  createWork: vi.fn(),
  exportWorksXLSX: vi.fn(),
}));

vi.mock('./api/timelineSettings', () => ({
  getTimelineSettings: vi.fn(),
}));

vi.mock('./hooks/useNoteBillingConfig', () => ({
  useNoteBillingConfig: () => ({
    config: {
      pending: { label: 'Pendiente', color: '#f2c94c' },
      not_invoiced: { label: 'No se factura', color: '#9e9e9e' },
      invoiced: { label: 'Facturado', color: '#27ae60' },
    },
  }),
}));

const mockedGetWorks = vi.mocked(getWorks);
const mockedSettings = vi.mocked(getTimelineSettings);

beforeEach(() => {
  mockedGetWorks.mockReset().mockResolvedValue({ works: [], total: 0 });
  mockedSettings.mockReset();
});

test('uses the product default months when the admin setting cannot be read', async () => {
  mockedSettings.mockRejectedValue(new Error('offline'));
  render(<DateFormatProvider><WorksPage /></DateFormatProvider>);

  await waitFor(() => {
    expect(mockedGetWorks).toHaveBeenCalledWith(
      expect.objectContaining({ fromDate: isoMonthsAgo(2) }),
    );
  });
});

test('uses the admin-configurable months for the initial date filter', async () => {
  mockedSettings.mockResolvedValue({ months: 4 });
  render(<DateFormatProvider><WorksPage /></DateFormatProvider>);

  await waitFor(() => {
    expect(mockedGetWorks).toHaveBeenCalledWith(
      expect.objectContaining({ fromDate: isoMonthsAgo(4) }),
    );
  });
});
