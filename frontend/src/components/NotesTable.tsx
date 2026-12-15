import { Fragment, useState, MouseEvent } from 'react';
import { useNavigate } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import {
  Box,
  Button,
  Collapse,
  IconButton,
  Paper,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  Tooltip,
  Typography,
} from '@mui/material';
import KeyboardArrowDownIcon from '@mui/icons-material/KeyboardArrowDown';
import KeyboardArrowUpIcon from '@mui/icons-material/KeyboardArrowUp';
import type { Note } from '../api/notes';
import type { NoteBillingConfig } from '../api/noteBilling';
import { useDateFormat } from '../DateFormatProvider';
import NoteBillingChip from './NoteBillingChip';
import NoteEditedInfo from './NoteEditedInfo';

interface NotesTableProps {
  notes: Note[];
  billingConfig: NoteBillingConfig;
  onBillingChanged: (note: Note) => void;
}

export default function NotesTable({ notes, billingConfig, onBillingChanged }: NotesTableProps) {
  const { t } = useTranslation();
  const { formatDate } = useDateFormat();
  const navigate = useNavigate();
  const [openId, setOpenId] = useState<number | null>(null);

  const toggle = (id: number) => setOpenId(prev => (prev === id ? null : id));

  const contactName = (note: Note) => {
    const c = note.contact;
    if (!c) return null;
    return `${c.firstname} ${c.lastname || ''}`.trim();
  };

  return (
    <TableContainer component={Paper} variant="outlined">
      <Table size="small" sx={{ tableLayout: 'fixed' }}>
        <TableHead>
          <TableRow>
            <TableCell sx={{ width: 44, p: 0.5 }} />
            <TableCell sx={{ width: 140 }}>{t('timelinePage.date', 'Fecha')}</TableCell>
            <TableCell sx={{ width: '26%' }}>{t('timelinePage.client', 'Cliente')}</TableCell>
            <TableCell>{t('contactDetail.note', 'Nota')}</TableCell>
            <TableCell sx={{ width: 210 }}>{t('noteBilling.title', 'Estado')}</TableCell>
          </TableRow>
        </TableHead>
        <TableBody>
          {notes.map(note => {
            const name = contactName(note);
            const open = openId === note.ID;
            const openContact = (e: MouseEvent<HTMLElement>) => {
              e.preventDefault();
              if (note.contact) navigate(`/contacts/${note.contact.ID}`);
            };
            return (
              <Fragment key={note.ID}>
                <TableRow hover sx={{ '& > *': { borderBottom: open ? 'unset' : undefined } }}>
                  <TableCell sx={{ p: 0.5 }}>
                    <Tooltip title={open ? t('timelinePage.hideDetail') : t('timelinePage.detail')}>
                      <IconButton
                        size="small"
                        aria-label={open ? t('timelinePage.hideDetail') : t('timelinePage.detail')}
                        onClick={() => toggle(note.ID)}
                      >
                        {open ? <KeyboardArrowUpIcon fontSize="small" /> : <KeyboardArrowDownIcon fontSize="small" />}
                      </IconButton>
                    </Tooltip>
                  </TableCell>
                  <TableCell sx={{ whiteSpace: 'nowrap' }}>
                    {formatDate(note.date) || '—'}
                  </TableCell>
                  <TableCell sx={{ overflow: 'hidden', textOverflow: 'ellipsis' }}>
                    {name && note.contact ? (
                      <Button
                        variant="text"
                        size="small"
                        onClick={openContact}
                        sx={{ p: 0, minWidth: 0, textTransform: 'none', justifyContent: 'flex-start' }}
                      >
                        {name}
                      </Button>
                    ) : (
                      <Typography variant="body2" color="text.secondary">—</Typography>
                    )}
                  </TableCell>
                  <TableCell sx={{ overflow: 'hidden', textOverflow: 'ellipsis' }}>
                    <Typography variant="body2" noWrap sx={{ fontWeight: 500 }}>
                      {note.title || t('timelinePage.noTitle')}
                    </Typography>
                  </TableCell>
                  <TableCell>
                    <NoteBillingChip
                      id={note.ID}
                      billingStatus={note.billing_status}
                      config={billingConfig}
                      onChanged={(status) => onBillingChanged({ ...note, billing_status: status })}
                      align="left"
                    />
                  </TableCell>
                </TableRow>
                <TableRow>
                  <TableCell colSpan={5} sx={{ py: 0, borderBottom: open ? undefined : 'none' }}>
                    <Collapse in={open} timeout="auto" unmountOnExit>
                      <Box sx={{ py: 1.5, px: 1 }}>
                        {note.content && (
                          <Typography
                            variant="body2"
                            sx={{ whiteSpace: 'pre-wrap', overflowWrap: 'anywhere', mb: 1 }}
                          >
                            {note.content}
                          </Typography>
                        )}
                        <NoteEditedInfo note={note} />
                      </Box>
                    </Collapse>
                  </TableCell>
                </TableRow>
              </Fragment>
            );
          })}
        </TableBody>
      </Table>
    </TableContainer>
  );
}
