import { render, screen } from '@testing-library/svelte';
import Dashboard from './Dashboard.svelte';
import { test, expect, vi } from 'vitest';

test('統計カードが表示される', async () => {
  global.fetch = vi.fn().mockResolvedValue({
    ok: true,
    json: async () => ({ users: 5, novels: 10 })
  });
  render(Dashboard);
  expect(await screen.findByText('5')).not.toBeNull();
  expect(await screen.findByText('10')).not.toBeNull();
});
