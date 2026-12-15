import { useCallback, useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import {
  NoteBillingConfig,
  getNoteBillingConfig,
} from '../api/noteBilling';

// Labels/colors are fetched from the DB so non-admin users also see the
// admin's current configuration. The translated defaults cover a failed fetch.
export function useNoteBillingConfig() {
  const { t } = useTranslation();
  const defaults: NoteBillingConfig = {
    pending: { label: t('noteBilling.pending'), color: '#f2c94c' },
    not_invoiced: { label: t('noteBilling.notInvoiced'), color: '#9e9e9e' },
    invoiced: { label: t('noteBilling.invoiced'), color: '#27ae60' },
  };
  const [config, setConfig] = useState<NoteBillingConfig>(defaults);

  const refresh = useCallback(() => {
    getNoteBillingConfig().then(setConfig).catch(() => setConfig(defaults));
  // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  useEffect(() => {
    refresh();
  }, [refresh]);

  return { config, setConfig, refresh };
}
