const { test, expect } = require('@playwright/test');
const { randomUUID } = require('node:crypto');
test.use({
  baseURL: process.env.TASKIFY_URL || 'http://localhost:8081',
  channel: process.env.CHROME_CHANNEL || undefined,
});

test('register, manage tasks, reload and sign out', async ({ page }) => {
  const username = 'test-' + randomUUID();
  const password = randomUUID();
  const button = (name) => page.getByRole('button', { name, exact: true });
  const field = (label) => page.getByLabel(label, { exact: true });
  await page.goto('/');
  await page.getByRole('link', { name: 'Create account' }).click();
  await expect(field('Email')).toBeVisible();
  await field('Username').fill(username);
  await field('Email').fill(username + '@example.org');
  await field('Password').fill(password);
  await button('Create account').click();
  await expect(page.getByRole('status')).toContainText('ready');
  await field('Username').fill(username);
  await field('Password').fill(password);
  await button('Sign in').click();
  await expect(page.getByText('No tasks yet')).toBeVisible();
  for (const title of [
    'Alpha',
    'Beta',
    'Charlie',
    'Delta',
    'Echo',
    'Foxtrot',
  ]) {
    await button('New task').click();
    await field('Title').fill(title);
    await field('Due date').fill('2030-03-12');
    await button('Create task').click();
    await expect(button('Edit ' + title)).toBeVisible();
  }
  await page.getByLabel('Sort by').selectOption('title');
  await page.getByRole('button', { name: /Descending/ }).click();
  await expect(page.getByRole('article').first()).toContainText('Alpha');
  await page.getByLabel('Per page').selectOption('5');
  await button('Next page').click();
  await expect(page.getByRole('article')).toHaveCount(1);
  await expect(page.getByRole('article')).toContainText('Foxtrot');
  await button('Previous page').click();
  await button('Edit Alpha').click();
  await field('Title').fill('Reviewed');
  await field('Due date').fill('');
  await button('Save changes').click();
  await page.getByLabel('Per page').selectOption('10');
  await field('Complete Reviewed').click();
  await expect(field('Complete Reviewed')).toBeChecked();
  await page.reload();
  await expect(field('Complete Reviewed')).toBeChecked();
  await expect(button('Delete Reviewed')).toHaveCount(0);
  await page.setViewportSize({ width: 375, height: 810 });
  await expect(page.getByRole('article').first()).toBeVisible();
  expect(
    await page.evaluate(() => document.documentElement.scrollWidth),
  ).toBeLessThanOrEqual(375);
  await page.getByRole('link', { name: 'Profile' }).click();
  await expect(page.getByText(username, { exact: true })).toBeVisible();
  await button('Sign out').click();
  await expect(button('Sign in')).toBeVisible();
});

test('administrator creates and deletes a task', async ({ page }) => {
  test.skip(
    !process.env.TASKIFY_ADMIN_PASSWORD,
    'Provide a test administrator password',
  );
  await page.goto('/');
  await page.getByLabel('Username').fill('admin');
  await page.getByLabel('Password').fill(process.env.TASKIFY_ADMIN_PASSWORD);
  await page.getByRole('button', { name: 'Sign in' }).click();
  const title = 'Admin ' + randomUUID();
  await page.getByRole('button', { name: 'New task' }).click();
  await page.getByLabel('Title', { exact: true }).fill(title);
  await page.getByRole('button', { name: 'Create task' }).click();
  page.on('dialog', (dialog) => dialog.accept());
  await page.getByRole('button', { name: 'Delete ' + title }).click();
  await expect(page.getByRole('region', { name: 'Task list' })).toHaveAttribute(
    'aria-busy',
    'false',
  );
  await expect(page.getByText(title)).toHaveCount(0);
  await page.getByRole('link', { name: 'People' }).click();
  await expect(page.getByText('admin', { exact: true })).toBeVisible();
});
