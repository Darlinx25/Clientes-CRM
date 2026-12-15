import { useState, MouseEvent } from 'react';
import { useTranslation } from 'react-i18next';
import { Box, Button, Chip, MenuItem, Popover, Stack } from '@mui/material';
import {
  NoteBillingConfig,
  NoteBillingStatus,
  updateNoteBillingStatus,
} from '../api/noteBilling';
import { isAdmin, decodeToken } from '../auth';

const STATUSES: NoteBillingStatus[] = ['pending', 'not_invoiced', 'invoiced'];

interface NoteBillingChipProps {
  id: number;
  billingStatus?: string;
  config: NoteBillingConfig;
  onChanged: (status: NoteBillingStatus) => void;
  align?: 'left' | 'right';
  onSaveStatus?: (id: number, status: NoteBillingStatus) => Promise<void>;
}

// Compact billing label. Editing uses a small anchored popover: picking an
// option only selects it, and the change is saved with "Guardar" to avoid
// accidental one-click changes.
export default function NoteBillingChip({ id, billingStatus, config, onChanged, align = 'right', onSaveStatus }: NoteBillingChipProps) {
  const { t } = useTranslation();
  const [anchorEl, setAnchorEl] = useState<HTMLElement | null>(null);
  const [pending, setPending] = useState<NoteBillingStatus>('pending');
  const [saving, setSaving] = useState(false);
  const status = (billingStatus || 'pending') as NoteBillingStatus;
  const option = config[status] || config.pending;
  const canEdit = isAdmin() || (decodeToken()?.can_manage_note_billing ?? false);
  const justifyContent = align === 'right' ? 'flex-end' : 'flex-start';

  if (!canEdit) {
    return (
      <Box sx={{ display: 'flex', justifyContent }}>
        <Chip
          size="small"
          label={option.label}
          sx={{ bgcolor: option.color, color: '#000', fontSize: '0.72rem', height: 20 }}
        />
      </Box>
    );
  }

  const open = (e: MouseEvent<HTMLElement>) => {
    setPending(status);
    setAnchorEl(e.currentTarget);
  };

  const close = () => {
    if (!saving) setAnchorEl(null);
  };

  const handleSave = async () => {
    if (pending === status || saving) {
      setAnchorEl(null);
      return;
    }
    setSaving(true);
    try {
      if (onSaveStatus) {
        await onSaveStatus(id, pending);
      } else {
        await updateNoteBillingStatus(id, pending);
      }
      onChanged(pending);
      setAnchorEl(null);
    } finally {
      setSaving(false);
    }
  };

  return (
    <Box sx={{ display: 'flex', justifyContent }}>
      <Chip
        size="small"
        label={option.label}
        onClick={open}
        disabled={saving}
        title={t('noteBilling.change')}
        sx={{ bgcolor: option.color, color: '#000', fontSize: '0.72rem', height: 20, cursor: 'pointer' }}
      />
      <Popover
        open={Boolean(anchorEl)}
        anchorEl={anchorEl}
        onClose={close}
        anchorOrigin={{ vertical: 'bottom', horizontal: 'right' }}
        transformOrigin={{ vertical: 'top', horizontal: 'right' }}
      >
        <Box sx={{ p: 1, minWidth: 220 }}>
          {STATUSES.map((value) => (
            <MenuItem
              key={value}
              selected={value === pending}
              onClick={() => setPending(value)}
              dense
            >
              <Box sx={{ width: 10, height: 10, borderRadius: '50%', bgcolor: config[value].color, mr: 1, flexShrink: 0 }} />
              {config[value].label}
            </MenuItem>
          ))}
          <Stack direction="row" spacing={1} justifyContent="flex-end" sx={{ mt: 1, px: 0.5 }}>
            <Button size="small" onClick={close} disabled={saving} sx={{ textTransform: 'none' }}>
              {t('common.cancel', 'Cancelar')}
            </Button>
            <Button
              size="small"
              variant="contained"
              onClick={handleSave}
              disabled={saving || pending === status}
              sx={{ textTransform: 'none' }}
            >
              {t('common.save', 'Guardar')}
            </Button>
          </Stack>
        </Box>
      </Popover>
    </Box>
  );
}
