// The runtime check of one feature of a web app. Copy this file to
// .ralph/local/runtime-check/<feature>.spec.mjs. The tag is the name of the
// feature, which the check passes to in_browser.
import { expect, test } from '@playwright/test';

test('finds an item by its name', { tag: '@search' }, async ({ page }) => {
  await page.goto('/');

  // Find things the way a user does: by their label, their role, or their text.
  await page.getByLabel('Search').fill('tea');
  await page.getByRole('button', { name: 'Search' }).click();

  // An expectation waits until it is true. Never wait for a number of seconds.
  // Its message is the reason the check prints when the feature is broken.
  await expect(page.getByRole('listitem'), 'the search for tea lists one item').toHaveCount(1);
});
