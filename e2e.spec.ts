import { test, expect } from '@playwright/test';

test('ユーザーフロー確認', async ({ page }) => {
  await page.goto('https://example.com/login');
  await page.fill('input[name="email"]', 'user@example.com');
  await page.fill('input[name="password"]', 'password');
  await page.click('button[type="submit"]');
  await expect(page).toHaveURL('https://example.com/dashboard');
  await page.click('a[href="/novels/new"]');
  await page.fill('textarea[name="body"]', 'テスト投稿');
  await page.click('button[type="submit"]');
  await expect(page.locator('text=テスト投稿')).toBeVisible();
});
