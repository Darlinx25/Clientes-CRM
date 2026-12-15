import { test, expect, vi } from 'vitest';
import { render } from '@testing-library/react';
import '../i18n/config';

vi.mock('../api/contacts', () => ({
  getContacts: vi.fn(async () => ({ contacts: [] })),
}));

import AddNoteDialog from './AddNoteDialog';

test('asks for the client before the note title', () => {
  render(<AddNoteDialog open onClose={() => {}} onSave={async () => {}} contactRequired />);

  const inputs = Array.from(document.querySelectorAll('input'));
  expect(inputs[0].getAttribute('placeholder')).toContain('Buscá por nombre del cliente');
  expect(inputs[0]).toHaveFocus();

  const labels = Array.from(document.querySelectorAll('label')).map((label) => label.textContent || '');
  expect(labels[0]).toContain('Cliente');
  expect(labels.some((label) => label.includes('Título'))).toBe(true);
});
