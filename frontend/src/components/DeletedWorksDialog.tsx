import { useTranslation } from 'react-i18next';
import { Box, Button, Chip, DialogActions, DialogContent, DialogTitle, Typography } from '@mui/material';
import AppDialog from './AppDialog';
import type { Note } from '../api/notes';
import type { WorkItem } from '../api/works';
import { useDateFormat } from '../DateFormatProvider';
import NoteEditedInfo from './NoteEditedInfo';

interface Props {
  open: boolean;
  works: WorkItem[];
  onClose: () => void;
}

// Discreet, read-only view of archived works for one client.
export default function DeletedWorksDialog({ open, works, onClose }: Props) {
  const { t } = useTranslation();
  const { formatDate } = useDateFormat();

  return (
    <AppDialog open={open} onClose={onClose} maxWidth="sm" fullWidth>
      <DialogTitle>{t('contactDetail.deletedWorks', 'Trabajos eliminados')}</DialogTitle>
      <DialogContent dividers>
        {works.length === 0 ? (
          <Typography variant="body2" color="text.secondary">
            {t('contactDetail.noDeletedWorks', 'No hay trabajos eliminados')}
          </Typography>
        ) : (
          <Box sx={{ display: 'flex', flexDirection: 'column', gap: 1.5 }}>
            {works.map((work) => (
              <Box key={work.ID} sx={{ p: 1.5, border: '1px solid', borderColor: 'divider', borderRadius: 1, opacity: 0.85 }}>
                <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, mb: 0.5 }}>
                  <Typography variant="subtitle2" sx={{ fontWeight: 600, flex: 1, mr: 1 }}>
                    {work.title || t('contactDetail.note')}
                  </Typography>
                  <Chip
                    size="small"
                    variant="outlined"
                    color="error"
                    sx={{ height: 20, fontSize: '0.7rem' }}
                    label={`${t('contactDetail.deletedAt', 'Eliminado')} ${formatDate(work.DeletedAt || work.deleted_at || '')}`}
                  />
                </Box>
                <Typography variant="body2" color="text.secondary" sx={{ whiteSpace: 'pre-wrap' }}>
                  {work.content}
                </Typography>
                <Typography variant="caption" color="text.disabled">
                  {formatDate(work.date)}{work.author_name ? ` · ${work.author_name}` : ''}
                </Typography>
                <NoteEditedInfo note={work as unknown as Note} />
              </Box>
            ))}
          </Box>
        )}
      </DialogContent>
      <DialogActions>
        <Button onClick={onClose}>{t('common.close', 'Cerrar')}</Button>
      </DialogActions>
    </AppDialog>
  );
}
