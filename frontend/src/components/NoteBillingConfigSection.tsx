import { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import {
  Alert,
  Box,
  Button,
  Card,
  CardContent,
  Chip,
  Divider,
  Stack,
  TextField,
  Typography,
} from '@mui/material';
import LabelIcon from '@mui/icons-material/Label';
import {
  NoteBillingConfig,
  NoteBillingStatus,
  getNoteBillingConfig,
  updateNoteBillingConfig,
} from '../api/noteBilling';

const STATUS_KEYS: NoteBillingStatus[] = ['pending', 'not_invoiced', 'invoiced'];

export default function NoteBillingConfigSection() {
  const { t } = useTranslation();
  const [config, setConfig] = useState<NoteBillingConfig | null>(null);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');
  const [success, setSuccess] = useState('');

  useEffect(() => {
    getNoteBillingConfig()
      .then(setConfig)
      .catch(() => setError(t('noteBilling.loadError')));
  }, [t]);

  const handleSave = async () => {
    if (!config) return;
    setSaving(true);
    setError('');
    setSuccess('');
    try {
      setConfig(await updateNoteBillingConfig(config));
      setSuccess(t('noteBilling.saved'));
    } catch (err) {
      setError(err instanceof Error ? err.message : t('noteBilling.saveError'));
    } finally {
      setSaving(false);
    }
  };

  const updateOption = (status: NoteBillingStatus, field: 'label' | 'color', value: string) => {
    setConfig(prev => prev ? { ...prev, [status]: { ...prev[status], [field]: value } } : prev);
  };

  return (
    <Card sx={{ mb: 2 }}>
      <CardContent sx={{ py: 1.5, '&:last-child': { pb: 1.5 } }}>
        <Box sx={{ display: 'flex', alignItems: 'center', mb: 1 }}>
          <LabelIcon sx={{ mr: 1, color: 'text.secondary', fontSize: 20 }} />
          <Typography variant="subtitle1" sx={{ fontWeight: 500 }}>
            {t('noteBilling.title')}
          </Typography>
        </Box>
        <Divider sx={{ mb: 1.5 }} />
        <Typography variant="body2" color="text.secondary" sx={{ mb: 1.5 }}>
          {t('noteBilling.description')}
        </Typography>
        {error && <Alert severity="error" sx={{ py: 0, mb: 1 }}>{error}</Alert>}
        {success && <Alert severity="success" sx={{ py: 0, mb: 1 }}>{success}</Alert>}
        {config && (
          <Stack spacing={1.5}>
            {STATUS_KEYS.map(status => (
              <Box key={status} sx={{ display: 'flex', alignItems: 'center', gap: 1.5, flexWrap: 'wrap' }}>
                <TextField
                  label={t(`noteBilling.${status}`)}
                  value={config[status].label}
                  onChange={e => updateOption(status, 'label', e.target.value)}
                  size="small"
                  sx={{ minWidth: 220 }}
                />
                <input
                  type="color"
                  aria-label={t('noteBilling.colorLabel')}
                  value={/^#[0-9A-Fa-f]{6}$/.test(config[status].color) ? config[status].color : '#9e9e9e'}
                  onChange={e => updateOption(status, 'color', e.target.value)}
                />
                <Chip
                  size="small"
                  label={config[status].label || t(`noteBilling.${status}`)}
                  sx={{ bgcolor: config[status].color, color: '#000' }}
                />
              </Box>
            ))}
            <Box>
              <Button variant="contained" size="small" onClick={handleSave} disabled={saving}>
                {saving ? t('noteBilling.saving') : t('noteBilling.save')}
              </Button>
            </Box>
          </Stack>
        )}
      </CardContent>
    </Card>
  );
}
