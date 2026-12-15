import { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import {
  Alert,
  Box,
  Button,
  Card,
  CardContent,
  Divider,
  TextField,
  Typography,
} from '@mui/material';
import TimelineIcon from '@mui/icons-material/Timeline';
import {
  TimelineSettings,
  getTimelineSettings,
  updateTimelineSettings,
} from '../api/timelineSettings';

export default function TimelineSettingsSection() {
  const { t } = useTranslation();
  const [months, setMonths] = useState(2);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');
  const [success, setSuccess] = useState('');

  useEffect(() => {
    getTimelineSettings()
      .then(settings => setMonths(settings.months))
      .catch(() => setError(t('timelineSettings.loadError')));
  }, [t]);

  const handleSave = async () => {
    setSaving(true);
    setError('');
    setSuccess('');
    try {
      const saved: TimelineSettings = await updateTimelineSettings({ months });
      setMonths(saved.months);
      setSuccess(t('timelineSettings.saved'));
    } catch (err) {
      setError(err instanceof Error ? err.message : t('timelineSettings.saveError'));
    } finally {
      setSaving(false);
    }
  };

  const invalid = !Number.isInteger(months) || months < 0 || months > 60;

  return (
    <Card sx={{ mb: 2 }}>
      <CardContent sx={{ py: 1.5, '&:last-child': { pb: 1.5 } }}>
        <Box sx={{ display: 'flex', alignItems: 'center', mb: 1 }}>
          <TimelineIcon sx={{ mr: 1, color: 'text.secondary', fontSize: 20 }} />
          <Typography variant="subtitle1" sx={{ fontWeight: 500 }}>
            {t('timelineSettings.title')}
          </Typography>
        </Box>
        <Divider sx={{ mb: 1.5 }} />
        <Typography variant="body2" color="text.secondary" sx={{ mb: 1.5 }}>
          {t('timelineSettings.description')}
        </Typography>
        {error && <Alert severity="error" sx={{ py: 0, mb: 1 }}>{error}</Alert>}
        {success && <Alert severity="success" sx={{ py: 0, mb: 1 }}>{success}</Alert>}
        <Box sx={{ display: 'flex', alignItems: 'center', gap: 1.5, flexWrap: 'wrap' }}>
          <TextField
            label={t('timelineSettings.label')}
            type="number"
            value={months}
            onChange={e => setMonths(Number(e.target.value))}
            inputProps={{ min: 0, max: 60, step: 1 }}
            size="small"
            error={invalid}
            helperText={invalid ? t('timelineSettings.invalid') : t('timelineSettings.help')}
          />
          <Button variant="contained" size="small" onClick={handleSave} disabled={saving || invalid}>
            {saving ? t('timelineSettings.saving') : t('timelineSettings.save')}
          </Button>
        </Box>
      </CardContent>
    </Card>
  );
}
