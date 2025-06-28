import { test, expect } from '@playwright/test';

test.describe('User Onboarding', () => {
  const email = `user-${Date.now()}@example.com`;
  const password = 'password123';

  test('should allow a new user to register and log in', async ({ page }) => {
    // Go to the registration page
    await page.goto('/');
    await page.click('a[href="/register"]'); // Assuming there is a link to register

    // Fill out the registration form
    await page.locator('input[name="email"]').fill(email);
    await page.locator('input[name="password"]').fill(password);
    await page.locator('button[type="submit"]').click();

    // Expect to be redirected to the login page
    await expect(page).toHaveURL('/login');

    // Fill out the login form
    await page.locator('input[name="email"]').fill(email);
    await page.locator('input[name="password"]').fill(password);
    await page.locator('button[type="submit"]').click();

    // Expect to be redirected to the profile page
    await expect(page).toHaveURL('/profile');
    await expect(page.locator('h1')).toContainText('Profile');
  });

  test('should prevent access to protected routes', async ({ page }) => {
    await page.goto('/profile');
    await expect(page).not.toHaveURL('/profile');
    await expect(page).toHaveURL('/login'); // Or wherever you redirect unauthenticated users
  });
});