import { test, expect, vi } from 'vitest';
import { fireEvent, render } from '@testing-library/react';
import '../i18n/config';
import EditTimelineItemDialog from './EditTimelineItemDialog';

test('asks for confirmation before deleting a work', () => {
  const onDelete = vi.fn();
  const confirm = vi.spyOn(window, 'confirm').mockReturnValue(false);
  render(
    <EditTimelineItemDialog
      open
      onClose={() => {}}
      onSave={() => {}}
      onDelete={onDelete}
      type="work"
      values={{ noteTitle: 'Balance', noteContent: 'Detalle' }}
      onChange={() => {}}
      allContacts={[]}
    />,
  );

  fireEvent.click(document.querySelector('button[title="Eliminar"]') as HTMLButtonElement);
  expect(confirm).toHaveBeenCalled();
  expect(onDelete).not.toHaveBeenCalled();
  confirm.mockRestore();
});
