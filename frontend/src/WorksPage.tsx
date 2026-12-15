import { useState, useMemo, useEffect, useRef } from 'react';
import { useTranslation } from 'react-i18next';
import { Box, Typography, Button, Pagination, Paper } from '@mui/material';
import AddIcon from '@mui/icons-material/Add';
import DownloadIcon from '@mui/icons-material/Download';
import NotesFilterBar from './components/NotesFilterBar';
import WorksTable from './components/WorksTable';
import AddWorkDialog from './components/AddWorkDialog';
import { ListSkeleton } from './components/LoadingSkeletons';
import { useDebouncedValue } from './hooks/useDebounce';
import { useNoteBillingConfig } from './hooks/useNoteBillingConfig';
import { createWork, exportWorksXLSX, getWorks, WorkItem } from './api/works';
import { getTimelineSettings } from './api/timelineSettings';
import { DEFAULT_TIMELINE_MONTHS, isoMonthsAgo, timelineFromDate } from './utils/timeline';
import { handleError, handleFetchError } from './utils/errorHandler';

const PER_PAGE = 15;

export default function WorksPage() {
  const { t } = useTranslation();
  const { config: billingConfig } = useNoteBillingConfig();
  const [searchInput, setSearchInput] = useState('');
  const debouncedSearch = useDebouncedValue(searchInput, 400);
  const [fromDate, setFromDate] = useState(() => isoMonthsAgo(DEFAULT_TIMELINE_MONTHS));
  const [toDate, setToDate] = useState('');
  const fromDateTouched = useRef(false);
  const [page, setPage] = useState(1);
  const [dialogOpen, setDialogOpen] = useState(false);
  const [exporting, setExporting] = useState(false);
  const [works, setWorks] = useState<WorkItem[]>([]);
  const [total, setTotal] = useState(0);
  const [limit, setLimit] = useState(PER_PAGE);
  const [loading, setLoading] = useState(true);
  const [version, setVersion] = useState(0);

  useEffect(() => {
    let cancelled = false;
    getTimelineSettings()
      .then(settings => {
        if (!cancelled && !fromDateTouched.current) setFromDate(timelineFromDate(settings.months));
      })
      .catch(() => {
        // Keep the product default when the setting cannot be read.
      });
    return () => { cancelled = true; };
  }, []);

  const params = useMemo(() => ({ page, limit: PER_PAGE, search: debouncedSearch || undefined, fromDate: fromDate || undefined, toDate: toDate || undefined }), [page, debouncedSearch, fromDate, toDate]);

  useEffect(() => {
    let cancelled = false;
    setLoading(true);
    (async () => {
      try {
        const data = await getWorks(params);
        if (cancelled) return;
        const list = data.works || [];
        setWorks(list);
        setTotal(data.total ?? list.length);
        setLimit(data.limit ?? PER_PAGE);
        if (page > 1 && list.length === 0) setPage(p => Math.max(1, p - 1));
      } catch (err) {
        if (!cancelled) handleFetchError(err, 'loading works');
      } finally {
        if (!cancelled) setLoading(false);
      }
    })();
    return () => { cancelled = true; };
  }, [params, page, version]);

  const totalPages = Math.max(1, Math.ceil(total / limit));
  const hasFilters = searchInput.trim().length > 0 || !!fromDate || !!toDate;

  const handleExport = async () => {
    setExporting(true);
    try {
      await exportWorksXLSX({ search: debouncedSearch || undefined, fromDate: fromDate || undefined, toDate: toDate || undefined });
    } catch (err) {
      handleError(err, { operation: 'exporting works' });
    } finally { setExporting(false); }
  };

  return (
    <Box sx={{ p: 2, maxWidth: 1400, mx: 'auto' }}>
      <Box display="flex" justifyContent="space-between" alignItems="center" mb={2} gap={1} flexWrap="wrap">
        <Typography variant="h5">{t('works.title', 'Trabajos')}</Typography>
        <Box display="flex" gap={1}>
          <Button variant="outlined" startIcon={<DownloadIcon />} onClick={handleExport} disabled={exporting || loading}>
            {exporting ? t('timelinePage.exporting', 'Exportando...') : t('timelinePage.exportExcel', 'Exportar Excel')}
          </Button>
          <Button variant="outlined" startIcon={<AddIcon />} onClick={() => setDialogOpen(true)}>{t('works.add', 'Registrar trabajo')}</Button>
        </Box>
      </Box>

      <NotesFilterBar search={searchInput} onSearchChange={(v) => { setSearchInput(v); setPage(1); }} fromDate={fromDate} toDate={toDate}
        onFromDateChange={(v) => { fromDateTouched.current = true; setFromDate(v); setPage(1); }} onToDateChange={(v) => { setToDate(v); setPage(1); }} />

      {loading && works.length === 0 ? <ListSkeleton count={8} /> : works.length === 0 ? (
        <Paper sx={{ p: 3, textAlign: 'center' }}><Typography color="text.secondary">{hasFilters ? t('works.noResults', 'No hay trabajos que coincidan con los filtros') : t('works.empty', 'No hay trabajos registrados')}</Typography></Paper>
      ) : (
        <WorksTable works={works} billingConfig={billingConfig} onBillingChanged={() => setVersion(v => v + 1)} />
      )}

      {totalPages > 1 && <Box sx={{ display: 'flex', justifyContent: 'center', mt: 2 }}><Pagination count={totalPages} page={page} onChange={(_, v) => setPage(v)} /></Box>}

      <AddWorkDialog open={dialogOpen} onClose={() => setDialogOpen(false)} onSave={async (data) => { await createWork(data); setDialogOpen(false); setVersion(v => v + 1); }} />
    </Box>
  );
}
