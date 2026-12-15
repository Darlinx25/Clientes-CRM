import { beforeEach, test, expect } from 'vitest';
import { render } from '@testing-library/react';
import App from './App';
import { DateFormatProvider } from './DateFormatProvider';
import { SnackbarProvider } from './context/SnackbarContext';

beforeEach(() => {
  window.history.pushState({}, '', '/');
  localStorage.setItem('user_info', JSON.stringify({
    user_id: 1,
    username: 'tester',
    is_admin: false,
    can_manage_note_billing: false,
  }));
});

test('renders app component and lands on the timeline', () => {
  const { container } = render(
    <DateFormatProvider>
      <SnackbarProvider>
        <App />
      </SnackbarProvider>
    </DateFormatProvider>
  );
  expect(container).toBeTruthy();
  expect(window.location.pathname).toBe('/timeline');
});
