// Shared helpers for the global timeline's date range.
export const DEFAULT_TIMELINE_MONTHS = 2;

// ISO date (YYYY-MM-DD) a whole number of months back from today, local time.
export function isoMonthsAgo(months: number): string {
  const d = new Date();
  d.setMonth(d.getMonth() - months);
  const mm = `${d.getMonth() + 1}`.padStart(2, '0');
  const dd = `${d.getDate()}`.padStart(2, '0');
  return `${d.getFullYear()}-${mm}-${dd}`;
}

// Admin setting to initial filter value. 0 means "no date filter".
export function timelineFromDate(months: number): string {
  return months > 0 ? isoMonthsAgo(months) : '';
}
