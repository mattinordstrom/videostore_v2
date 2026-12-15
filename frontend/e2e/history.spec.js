import { expect, test } from '@playwright/test'
import { resetDb } from './db.js'

const past = (page) => page.locator('section.history .customer-rentals li')

test.beforeEach(async ({ page }) => {
  await resetDb()
  await page.goto('/#rent')
})

test('past rentals are listed newest first and late returns are marked', async ({ page }) => {
  await expect(past(page)).toHaveCount(2)
  await expect(past(page).locator('.title')).toHaveText(['Die Hard', 'Ghostbusters'])
  await expect(past(page).first()).toHaveClass(/late/)
  await expect(past(page).first()).toContainText('Late')
  await expect(past(page).nth(1)).not.toContainText('Late')
})

test('returning a tape moves it to past rentals', async ({ page }) => {
  await page
    .locator('section.counter:not(.history) .customer-rentals li', { hasText: 'Back to the Future' })
    .getByRole('button', { name: 'Return' })
    .click()

  await expect(past(page)).toHaveCount(3)
  await expect(past(page).first()).toContainText('Back to the Future')
  await expect(past(page).first()).toHaveClass(/late/)
})

test('a customer without past rentals has no history section', async ({ page }) => {
  await page.getByLabel('Customer').selectOption({ label: 'Ferris Bueller (#1003)' })
  await expect(page.getByRole('heading', { name: 'Past rentals' })).toHaveCount(0)
})

test('long histories are cut short until Show all', async ({ page }) => {
  await page.getByLabel('Customer').selectOption({ label: 'Ellen Ripley (#1002)' })
  await expect(past(page)).toHaveCount(5)
  await page.getByRole('button', { name: 'Show all 6' }).click()
  await expect(past(page)).toHaveCount(6)
  await page.getByRole('button', { name: 'Show fewer' }).click()
  await expect(past(page)).toHaveCount(5)
})

test('movie modal shows who rented the movie before', async ({ page }) => {
  await page.locator('li.movie', { hasText: 'Die Hard' }).locator('.title').click()
  const history = page.getByRole('dialog').locator('.history li')
  await expect(history).toHaveCount(7)
  await expect(history.first()).toContainText('Marty McFly')
  await expect(history.first()).toContainText('Late')

  await page.getByRole('dialog').getByRole('button', { name: 'Rent' }).click()
  await page.getByRole('dialog').getByRole('button', { name: 'Return' }).click()
  await expect(history).toHaveCount(8)
  await expect(history.first()).not.toContainText('Late')
})

test('Show all collapses again for the next customer', async ({ page }) => {
  await page.getByLabel('Customer').selectOption({ label: 'Ellen Ripley (#1002)' })
  await page.getByRole('button', { name: 'Show all 6' }).click()
  await expect(past(page)).toHaveCount(6)

  await page.getByLabel('Customer').selectOption({ label: 'Marty McFly (#1001)' })
  await expect(past(page)).toHaveCount(2)
  await page.getByLabel('Customer').selectOption({ label: 'Ellen Ripley (#1002)' })
  await expect(past(page)).toHaveCount(5)
})
