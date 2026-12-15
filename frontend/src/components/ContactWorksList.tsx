import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Box, Collapse, IconButton, Paper, Tooltip, Typography } from '@mui/material';
import KeyboardArrowDownIcon from '@mui/icons-material/KeyboardArrowDown';
import KeyboardArrowUpIcon from '@mui/icons-material/KeyboardArrowUp';
import EditIcon from '@mui/icons-material/Edit';
import type { WorkItem } from '../api/works';
import { updateWorkBillingStatus } from '../api/works';
import type { Note } from '../api/notes';
import type { NoteBillingConfig } from '../api/noteBilling';
import { useDateFormat } from '../DateFormatProvider';
import NoteBillingChip from './NoteBillingChip';
import NoteEditedInfo from './NoteEditedInfo';

interface Props {
  works: WorkItem[];
  billingConfig: NoteBillingConfig;
  onBillingChanged: (work: WorkItem) => void;
  onEdit: (work: WorkItem) => void;
}

// Client-detail variant: no table headers or wide columns, so the narrow
// column stays compact. Editing and deleting happen only from here, like notes.
export default function ContactWorksList({ works, billingConfig, onBillingChanged, onEdit }: Props) {
  const { t } = useTranslation();
  const { formatDate } = useDateFormat();
  const [openId, setOpenId] = useState<number | null>(null);

  return (
    <Box sx={{ display: 'flex', flexDirection: 'column', gap: 0.5 }}>
      {works.map((work) => {
        const open = openId === work.ID;
        return (
          <Paper key={work.ID} variant="outlined" sx={{ p: 1, '&:hover .work-action': { opacity: 1 } }}>
            <Box sx={{ display: 'flex', alignItems: 'flex-start', gap: 0.5 }}>
              <Tooltip title={open ? t('timelinePage.hideDetail') : t('timelinePage.detail')}>
                <IconButton
                  size="small"
                  aria-label={open ? t('timelinePage.hideDetail') : t('timelinePage.detail')}
                  onClick={() => setOpenId((prev) => (prev === work.ID ? null : work.ID))}
                  sx={{ p: 0.5 }}
                >
                  {open ? <KeyboardArrowUpIcon fontSize="small" /> : <KeyboardArrowDownIcon fontSize="small" />}
                </IconButton>
              </Tooltip>
              <Box sx={{ flex: 1, minWidth: 0 }}>
                <Typography variant="body2" sx={{ fontWeight: 600, overflowWrap: 'anywhere' }}>
                  {work.title || t('timelinePage.noTitle')}
                </Typography>
                {work.author_name && (
                  <Typography variant="caption" color="text.disabled" sx={{ display: 'block' }}>
                    {t('works.registeredBy')}: {work.author_name}
                  </Typography>
                )}
              </Box>
              <Box sx={{ display: 'flex', flexDirection: 'column', alignItems: 'flex-end', flexShrink: 0, gap: 0.25 }}>
                <Box sx={{ display: 'flex', alignItems: 'center', gap: 0.25 }}>
                  <Typography variant="caption" color="text.secondary" sx={{ whiteSpace: 'nowrap' }}>
                    {formatDate(work.date) || '—'}
                  </Typography>
                  <IconButton
                    className="work-action"
                    size="small"
                    aria-label={t('common.edit')}
                    onClick={() => onEdit(work)}
                    sx={{ p: 0.5, opacity: 0.6, transition: 'opacity 0.2s' }}
                  >
                    <EditIcon fontSize="small" />
                  </IconButton>
                </Box>
                <NoteBillingChip
                  id={work.ID}
                  billingStatus={work.billing_status}
                  config={billingConfig}
                  align="right"
                  onSaveStatus={async (id, status) => { await updateWorkBillingStatus(id, status); }}
                  onChanged={(status) => onBillingChanged({ ...work, billing_status: status })}
                />
              </Box>
            </Box>
            <Collapse in={open} timeout="auto" unmountOnExit>
              <Box sx={{ pt: 1, pl: 4 }}>
                <Typography variant="body2" sx={{ whiteSpace: 'pre-wrap', overflowWrap: 'anywhere' }}>
                  {work.content}
                </Typography>
                <NoteEditedInfo note={work as unknown as Note} />
              </Box>
            </Collapse>
          </Paper>
        );
      })}
    </Box>
  );
}
