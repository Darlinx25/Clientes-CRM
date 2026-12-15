import { Fragment, useState, MouseEvent } from 'react';
import { useNavigate } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { Box, Button, Collapse, IconButton, Paper, Table, TableBody, TableCell, TableContainer, TableHead, TableRow, Tooltip, Typography } from '@mui/material';
import KeyboardArrowDownIcon from '@mui/icons-material/KeyboardArrowDown';
import KeyboardArrowUpIcon from '@mui/icons-material/KeyboardArrowUp';
import DeleteIcon from '@mui/icons-material/Delete';
import EditIcon from '@mui/icons-material/Edit';
import type { WorkItem } from '../api/works';
import type { NoteBillingConfig } from '../api/noteBilling';
import { useDateFormat } from '../DateFormatProvider';
import NoteBillingChip from './NoteBillingChip';
import NoteEditedInfo from './NoteEditedInfo';
import { updateWorkBillingStatus } from '../api/works';

interface Props {
  works: WorkItem[];
  billingConfig: NoteBillingConfig;
  onBillingChanged: (work: WorkItem) => void;
  onEdit?: (work: WorkItem) => void;
  onDelete?: (work: WorkItem) => void;
  showClient?: boolean;
}

export default function WorksTable({ works, billingConfig, onBillingChanged, onEdit, onDelete, showClient = true }: Props) {
  const { t } = useTranslation();
  const { formatDate } = useDateFormat();
  const navigate = useNavigate();
  const [openId, setOpenId] = useState<number | null>(null);
  const toggle = (id: number) => setOpenId(prev => (prev === id ? null : id));

  const contactName = (w: WorkItem) => {
    const c = w.contact;
    if (!c) return null;
    return `${c.firstname} ${c.lastname || ''}`.trim();
  };

  const cols = showClient ? 7 : 6;

  return (
    <TableContainer component={Paper} variant="outlined">
      <Table size="small" sx={{ tableLayout: 'fixed' }}>
        <TableHead>
          <TableRow>
            <TableCell sx={{ width: 44, p: 0.5 }} />
            <TableCell sx={{ width: 130 }}>{t('timelinePage.date', 'Fecha')}</TableCell>
            {showClient && <TableCell sx={{ width: '20%' }}>{t('timelinePage.client', 'Cliente')}</TableCell>}
            <TableCell>{t('works.work', 'Trabajo')}</TableCell>
            <TableCell sx={{ width: 160 }}>{t('works.registeredBy', 'Registrado por')}</TableCell>
            <TableCell sx={{ width: 190 }}>{t('noteBilling.title', 'Estado')}</TableCell>
            {(onEdit || onDelete) && <TableCell sx={{ width: 90 }} />}
          </TableRow>
        </TableHead>
        <TableBody>
          {works.map(w => {
            const name = contactName(w);
            const open = openId === w.ID;
            const openContact = (e: MouseEvent<HTMLElement>) => { e.preventDefault(); if (w.contact) navigate(`/contacts/${w.contact.ID}`); };
            return (
              <Fragment key={w.ID}>
                <TableRow hover sx={{ '& > *': { borderBottom: open ? 'unset' : undefined } }}>
                  <TableCell sx={{ p: 0.5 }}>
                    <Tooltip title={open ? t('timelinePage.hideDetail') : t('timelinePage.detail')}>
                      <IconButton size="small" onClick={() => toggle(w.ID)}>
                        {open ? <KeyboardArrowUpIcon fontSize="small" /> : <KeyboardArrowDownIcon fontSize="small" />}
                      </IconButton>
                    </Tooltip>
                  </TableCell>
                  <TableCell sx={{ whiteSpace: 'nowrap' }}>{formatDate(w.date) || '—'}</TableCell>
                  {showClient && (
                    <TableCell sx={{ overflow: 'hidden', textOverflow: 'ellipsis' }}>
                      {name && w.contact ? (
                        <Button variant="text" size="small" onClick={openContact} sx={{ p: 0, minWidth: 0, textTransform: 'none', justifyContent: 'flex-start' }}>{name}</Button>
                      ) : <Typography variant="body2" color="text.secondary">—</Typography>}
                    </TableCell>
                  )}
                  <TableCell sx={{ overflow: 'hidden', textOverflow: 'ellipsis' }}>
                    <Typography variant="body2" noWrap sx={{ fontWeight: 500 }}>{w.title || t('timelinePage.noTitle')}</Typography>
                  </TableCell>
                  <TableCell sx={{ overflow: 'hidden', textOverflow: 'ellipsis' }}>
                    <Typography variant="body2" noWrap color="text.secondary">{w.author_name || '—'}</Typography>
                  </TableCell>
                  <TableCell>
                    <NoteBillingChip id={w.ID} billingStatus={w.billing_status} config={billingConfig} align="left"
                      onSaveStatus={async (id, status) => { await updateWorkBillingStatus(id, status); }}
                      onChanged={(status) => onBillingChanged({ ...w, billing_status: status })} />
                  </TableCell>
                  {(onEdit || onDelete) && (
                    <TableCell sx={{ whiteSpace: 'nowrap' }}>
                      {onEdit && <IconButton size="small" onClick={() => onEdit(w)}><EditIcon fontSize="small" /></IconButton>}
                      {onDelete && <IconButton size="small" onClick={() => onDelete(w)}><DeleteIcon fontSize="small" /></IconButton>}
                    </TableCell>
                  )}
                </TableRow>
                <TableRow>
                  <TableCell colSpan={cols} sx={{ py: 0, borderBottom: open ? undefined : 'none' }}>
                    <Collapse in={open} timeout="auto" unmountOnExit>
                      <Box sx={{ py: 1.5, px: 1 }}>
                        {w.content && <Typography variant="body2" sx={{ whiteSpace: 'pre-wrap', overflowWrap: 'anywhere', mb: 1 }}>{w.content}</Typography>}
                        <NoteEditedInfo note={w as any} />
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
