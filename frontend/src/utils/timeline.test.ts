import { describe, expect, test } from 'vitest';
import { isoMonthsAgo, timelineFromDate } from './timeline';

describe('timelineFromDate', () => {
  test('zero means no date filter', () => {
    expect(timelineFromDate(0)).toBe('');
  });

  test('positive months produce an ISO date in the past', () => {
    const from = timelineFromDate(2);
    expect(from).toMatch(/^\d{4}-\d{2}-\d{2}$/);
    expect(from).toBe(isoMonthsAgo(2));
    expect(from <= new Date().toISOString().slice(0, 10)).toBe(true);
  });
});
