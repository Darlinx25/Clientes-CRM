import { useEffect, useState } from 'react';
import { DialogTitle, DialogContent, DialogActions, TextField, Button, Box, Autocomplete } from '@mui/material';
import AppDialog from './AppDialog';
import { useTranslation } from 'react-i18next';
import { getContacts, Contact } from '../api/contacts';
import { useDebouncedValue } from '../hooks/useDebounce';
import type { WorkItem } from '../api/works';

interface Props {
  open: boolean;
  work: WorkItem | null;
  onClose: () => void;
  onSave: (data: { title: string; content: string; date: string; contact_id: number }) => Promise<void>;
}

export default function EditWorkDialog({ open, work, onClose, onSave }: Props) {
  const { t } = useTranslation();
  const [title, setTitle] = useState('');
  const [content, setContent] = useState('');
  const [selected, setSelected] = useState<Contact | null>(null);
  const [searchInput, setSearchInput] = useState('');
  const debouncedSearch = useDebouncedValue(searchInput, 300);
  const [options, setOptions] = useState<Contact[]>([]);
  const [optionsLoading, setOptionsLoading] = useState(false);
  const [error, setError] = useState('');
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    if (!work) return;
    setTitle(work.title || '');
    setContent(work.content || '');
    setSelected(work.contact ? { ID: work.contact.ID, firstname: work.contact.firstname, lastname: work.contact.lastname } as Contact : null);
    setError('');
  }, [work]);

  useEffect(() => {
    if (!open) return;
    let active = true;
    setOptionsLoading(true);
    getContacts({ search: debouncedSearch.trim(), limit: 25, archived: false })
      .then((res) => { if (active) setOptions(res.contacts); })
      .catch(() => { if (active) setOptions([]); })
      .finally(() => { if (active) setOptionsLoading(false); });
    return () => { active = false; };
  }, [open, debouncedSearch]);

  const fullName = (c: Contact) => `${c.firstname} ${c.lastname || ''}`.trim() || c.nickname || String(c.ID);

  const handleSave = async () => {
    if (!selected) { setError(t('workDialog.clientRequired')); return; }
    if (!content.trim()) { setError(t('workDialog.required')); return; }
    setSaving(true);
    try {
      await onSave({ title: title.trim(), content, date: work?.date || new Date().toISOString(), contact_id: selected.ID });
      onClose();
    } catch {
      setError(t('workDialog.saveError'));
    } finally { setSaving(false); }
  };

  return (
    <AppDialog open={open} onClose={onClose} maxWidth="sm" fullWidth>
      <DialogTitle>{t('workDialog.editTitle', 'Editar trabajo')}</DialogTitle>
      <DialogContent>
        <Box sx={{ pt: 1, display: 'flex', flexDirection: 'column', gap: 2 }}>
          <Autocomplete
            options={options}
            value={selected}
            onChange={(_e, v: Contact | null) => { setSelected(v); setError(''); }}
            onInputChange={(_e, v) => setSearchInput(v)}
            getOptionLabel={(o) => fullName(o)}
            isOptionEqualToValue={(o, v) => o.ID === v.ID}
            loading={optionsLoading}
            renderInput={(params) => <TextField {...params} label={t('workDialog.client')} required error={!selected && !!error && error === t('workDialog.clientRequired')} />}
          />
          <TextField label={t('workDialog.workTitle')} value={title} onChange={(e) => { setTitle(e.target.value); setError(''); }} fullWidth inputProps={{ maxLength: 200 }} />
          <TextField label={t('workDialog.description')} value={content} onChange={(e) => { setContent(e.target.value); setError(''); }} fullWidth multiline rows={5} required error={!!error && error !== t('workDialog.clientRequired')} helperText={error && error !== t('workDialog.clientRequired') ? error : undefined} />
        </Box>
      </DialogContent>
      <DialogActions>
        <Button onClick={onClose} disabled={saving}>{t('common.cancel', 'Cancelar')}</Button>
        <Button onClick={handleSave} variant="contained" disabled={saving}>{saving ? t('workDialog.saving') : t('workDialog.save')}</Button>
      </DialogActions>
    </AppDialog>
  );
}
