import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Box, Chip, Menu, MenuItem } from '@mui/material';
import type { Note } from '../api/notes';
import {
  NoteBillingConfig,
  NoteBillingStatus,
  updateNoteBillingStatus,
} from '../api/noteBilling';
import { isAdmin, decodeToken } from '../auth';

const STATUSES: NoteBillingStatus[] = ['pending', 'not_invoiced', 'invoiced'];

interface NoteBillingChipProps {
  note: Note;
  config: NoteBillingConfig;
  onChanged: (note: Note) => void;
}

// Right-aligned label below the note date. Only users with the billing
// permission (or admins) can open the menu to change it.
export default function NoteBillingChip({ note, config, onChanged }: NoteBillingChipProps) {
  const { t } = useTranslation();
  const [anchorEl, setAnchorEl] = useState<HTMLElement | null>(null);
  const [saving, setSaving] = useState(false);
  const status = (note.billing_status || 'pending') as NoteBillingStatus;
  const option = config[status] || config.pending;
  const canEdit = isAdmin() || (decodeToken()?.can_manage_note_billing ?? false);

  if (!canEdit) {
    return (
      <Box sx={{ display: 'flex', justifyContent: 'flex-end' }}>
        <Chip
          size="small"
          label={option.label}
          sx={{ bgcolor: option.color, color: '#000', fontSize: '0.72rem', height: 20 }}
        />
      </Box>
    );
  }

  const handleSelect = async (next: NoteBillingStatus) => {
    setAnchorEl(null);
    if (next === status || saving) return;
    setSaving(true);
    try {
      await updateNoteBillingStatus(note.ID, next);
      onChanged({ ...note, billing_status: next });
    } finally {
      setSaving(false);
    }
  };

  return (
    <Box sx={{ display: 'flex', justifyContent: 'flex-end' }}>
      <Chip
        size="small"
        label={option.label}
        onClick={(e) => setAnchorEl(e.currentTarget)}
        disabled={saving}
        title={t('noteBilling.change')}
        sx={{ bgcolor: option.color, color: '#000', fontSize: '0.72rem', height: 20, cursor: 'pointer' }}
      />
      <Menu anchorEl={anchorEl} open={Boolean(anchorEl)} onClose={() => setAnchorEl(null)}>
        {STATUSES.map((value) => (
          <MenuItem key={value} selected={value === status} onClick={() => handleSelect(value)}>
            {config[value].label}
          </MenuItem>
        ))}
      </Menu>
    </Box>
  );
}
