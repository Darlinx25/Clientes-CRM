import { beforeEach, test, expect, vi } from 'vitest';
import { render } from '@testing-library/react';
import App from './App';
import { DateFormatProvider } from './DateFormatProvider';
import { SnackbarProvider } from './context/SnackbarContext';
import './i18n/config';

vi.mock('./api/notes', async (importOriginal) => {
  const actual = await importOriginal<typeof import('./api/notes')>();
  return { ...actual, getAllNotes: vi.fn(async () => ({ notes: [], total: 0 })) };
});

vi.mock('./api/timelineSettings', () => ({
  getTimelineSettings: vi.fn(async () => ({ months: 2 })),
  updateTimelineSettings: vi.fn(),
}));

vi.mock('./api/noteBilling', async (importOriginal) => {
  const actual = await importOriginal<typeof import('./api/noteBilling')>();
  return {
    ...actual,
    getNoteBillingConfig: vi.fn(async () => ({
      pending: { label: 'Pendiente', color: '#f2c94c' },
      not_invoiced: { label: 'No se factura', color: '#9e9e9e' },
      invoiced: { label: 'Facturado', color: '#27ae60' },
    })),
  };
});

beforeEach(() => {
  window.history.pushState({}, '', '/');
  localStorage.setItem('user_info', JSON.stringify({
    user_id: 1,
    username: 'tester',
    is_admin: false,
    can_manage_note_billing: false,
  }));
});

test('renders app component and lands on the timeline', () => {
  const { container } = render(
    <DateFormatProvider>
      <SnackbarProvider>
        <App />
      </SnackbarProvider>
    </DateFormatProvider>
  );
  expect(container).toBeTruthy();
  expect(window.location.pathname).toBe('/timeline');
});
