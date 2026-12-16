import { test, expect, vi } from 'vitest';
import { fireEvent, render, screen } from '@testing-library/react';
import '../i18n/config';
import ContactTimeline from './ContactTimeline';
import { DateFormatProvider } from '../DateFormatProvider';
import type { Note } from '../api/notes';

const note: Note = {
  ID: 7,
  title: 'Balance',
  content: 'Detalle de la nota',
  date: '2026-12-01T10:00:00Z',
  CreatedAt: '2026-12-01T10:00:00Z',
  UpdatedAt: '2026-12-01T10:00:00Z',
  billing_status: 'pending',
  author_name: 'Ana',
};

const config = {
  pending: { label: 'Pendiente', color: '#f2c94c' },
  not_invoiced: { label: 'No se factura', color: '#9e9e9e' },
  invoiced: { label: 'Facturado', color: '#27ae60' },
};

test('shows client notes as a compact list with actions and expandable content', () => {
  localStorage.setItem('user_info', JSON.stringify({
    user_id: 1,
    username: 'tester',
    is_admin: false,
    can_manage_note_billing: false,
  }));
  const { container } = render(
    <DateFormatProvider>
      <ContactTimeline
        notes={[note]}
        onEditNote={vi.fn()}
        search=""
        onSearchChange={vi.fn()}
        fromDate=""
        toDate=""
        onFromDateChange={vi.fn()}
        onToDateChange={vi.fn()}
        hasFilters={false}
        page={1}
        totalPages={1}
        onPageChange={vi.fn()}
        billingConfig={config}
        onBillingChanged={vi.fn()}
      />
    </DateFormatProvider>,
  );

  expect(container.querySelector('.MuiTimeline-root')).toBeNull();
  expect(screen.getByText('Balance')).toBeTruthy();
  expect(screen.getByText('Registrado por: Ana')).toBeTruthy();
  expect(screen.getByText('Pendiente')).toBeTruthy();
  expect(screen.getByLabelText('Editar')).toBeTruthy();
  expect(screen.queryByText('Detalle de la nota')).toBeNull();

  fireEvent.click(screen.getByLabelText('Ver detalle'));
  expect(screen.getByText('Detalle de la nota')).toBeTruthy();
});
