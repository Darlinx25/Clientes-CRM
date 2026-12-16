import { ChangeEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import {
  Typography,
  Paper,
  IconButton,
  Box,
  Pagination,
  Button,
  Collapse,
  Tooltip,
} from '@mui/material';
import AddIcon from '@mui/icons-material/Add';
import EditIcon from '@mui/icons-material/Edit';
import KeyboardArrowDownIcon from '@mui/icons-material/KeyboardArrowDown';
import KeyboardArrowUpIcon from '@mui/icons-material/KeyboardArrowUp';
import NotesFilterBar from './NotesFilterBar';
import { Note } from '../api/notes';
import { useDateFormat } from '../DateFormatProvider';
import NoteEditedInfo from './NoteEditedInfo';
import NoteBillingChip from './NoteBillingChip';
import type { NoteBillingConfig } from '../api/noteBilling';

interface ContactTimelineProps {
  notes: Note[];
  onEditNote: (note: Note) => void;
  search: string;
  onSearchChange: (value: string) => void;
  fromDate: string;
  toDate: string;
  onFromDateChange: (value: string) => void;
  onToDateChange: (value: string) => void;
  hasFilters: boolean;
  page: number;
  totalPages: number;
  onPageChange: (_: ChangeEvent<unknown>, value: number) => void;
  onAddNote?: () => void;
  onViewDeleted?: () => void;
  billingConfig?: NoteBillingConfig;
  onBillingChanged?: (note: Note) => void;
}

// Compact notes for one client, matching the works list in the same tab. The
// global timeline keeps its own timeline/table views.
export default function ContactTimeline({
  notes,
  onEditNote,
  search,
  onSearchChange,
  fromDate,
  toDate,
  onFromDateChange,
  onToDateChange,
  hasFilters,
  page,
  totalPages,
  onPageChange,
  onAddNote,
  onViewDeleted,
  billingConfig,
  onBillingChanged,
}: ContactTimelineProps) {
  const { t } = useTranslation();
  const { formatDate } = useDateFormat();
  const [openId, setOpenId] = useState<number | null>(null);

  return (
    <>
      <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, mb: 1 }}>
        {onAddNote && (
          <IconButton
            color="primary"
            size="small"
            onClick={onAddNote}
            title={t('contactDetail.addNote')}
            className="contact-add-note-btn"
            sx={{
              width: 27,
              height: 27,
              flexShrink: 0,
              bgcolor: 'primary.main',
              color: 'white',
              '&:hover': { bgcolor: 'primary.dark' },
              '& .MuiSvgIcon-root': { fontSize: '1.2rem' },
            }}
          >
            <AddIcon />
          </IconButton>
        )}
        <NotesFilterBar
          compact
          search={search}
          onSearchChange={onSearchChange}
          fromDate={fromDate}
          toDate={toDate}
          onFromDateChange={onFromDateChange}
          onToDateChange={onToDateChange}
          sx={{ flex: 1, mb: 0, minWidth: 0 }}
        />
      </Box>

      {notes.length === 0 ? (
        <Typography variant="body2" color="text.secondary">
          {hasFilters ? t('notes.noResults') : t('contactDetail.noActivity')}
        </Typography>
      ) : (
        <Box sx={{ display: 'flex', flexDirection: 'column', gap: 0.5 }}>
          {notes.map((note) => {
            const open = openId === note.ID;
            const itemDate = new Date(note.date);
            const isValidDate = !isNaN(itemDate.getTime());
            const toggle = () => setOpenId((prev) => (prev === note.ID ? null : note.ID));

            return (
              <Paper key={note.ID} variant="outlined" sx={{ p: 1, '&:hover .note-action': { opacity: 1 } }}>
                <Box sx={{ display: 'flex', alignItems: 'flex-start', gap: 0.5 }}>
                  <Tooltip title={open ? t('timelinePage.hideDetail') : t('timelinePage.detail')}>
                    <IconButton
                      size="small"
                      aria-label={open ? t('timelinePage.hideDetail') : t('timelinePage.detail')}
                      onClick={toggle}
                      sx={{ p: 0.5 }}
                    >
                      {open ? <KeyboardArrowUpIcon fontSize="small" /> : <KeyboardArrowDownIcon fontSize="small" />}
                    </IconButton>
                  </Tooltip>
                  <Box sx={{ flex: 1, minWidth: 0 }}>
                    <Typography variant="body2" sx={{ fontWeight: 600, overflowWrap: 'anywhere' }}>
                      {note.title || t('contactDetail.note')}
                    </Typography>
                    {note.author_name && (
                      <Typography variant="caption" color="text.disabled" sx={{ display: 'block' }}>
                        {t('works.registeredBy')}: {note.author_name}
                      </Typography>
                    )}
                  </Box>
                  <Box sx={{ display: 'flex', flexDirection: 'column', alignItems: 'flex-end', flexShrink: 0, gap: 0.25 }}>
                    <Box sx={{ display: 'flex', alignItems: 'center', gap: 0.25 }}>
                      <Typography variant="caption" color="text.secondary" sx={{ whiteSpace: 'nowrap' }}>
                        {isValidDate ? formatDate(note.date) : (note.date || 'N/A')}
                      </Typography>
                      <IconButton
                        className="note-action"
                        size="small"
                        aria-label={t('common.edit')}
                        onClick={() => onEditNote(note)}
                        sx={{ p: 0.5, opacity: 0.6, transition: 'opacity 0.2s' }}
                      >
                        <EditIcon fontSize="small" />
                      </IconButton>
                    </Box>
                    {billingConfig && onBillingChanged && (
                      <NoteBillingChip
                        id={note.ID}
                        billingStatus={note.billing_status}
                        config={billingConfig}
                        align="right"
                        onChanged={(status) => onBillingChanged({ ...note, billing_status: status })}
                      />
                    )}
                  </Box>
                </Box>
                <Collapse in={open} timeout="auto" unmountOnExit>
                  <Box sx={{ pt: 1, pl: 4 }}>
                    <Typography variant="body2" sx={{ whiteSpace: 'pre-wrap', overflowWrap: 'anywhere', wordBreak: 'break-word' }}>
                      {note.content}
                    </Typography>
                    <NoteEditedInfo note={note} showEditorName />
                  </Box>
                </Collapse>
              </Paper>
            );
          })}
        </Box>
      )}

      {notes.length > 0 && totalPages > 1 && (
        <Box display="flex" justifyContent="center" mt={2}>
          <Pagination
            color="primary"
            count={totalPages}
            page={page}
            onChange={onPageChange}
            showFirstButton
            showLastButton
          />
        </Box>
      )}

      <Box sx={{ display: 'flex', alignItems: 'center', justifyContent: 'flex-end', mt: 1 }}>
        {onViewDeleted && (
          <Button
            size="small"
            onClick={onViewDeleted}
            sx={{
              minWidth: 0,
              p: '4px 6px',
              color: 'text.disabled',
              textTransform: 'none',
              fontSize: '0.75rem',
              whiteSpace: 'nowrap',
            }}
          >
            {t('contactDetail.viewDeletedNotes')}
          </Button>
        )}
      </Box>
    </>
  );
}
