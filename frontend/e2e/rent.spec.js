import { expect, test } from '@playwright/test'
import { ids, resetDb } from './db.js'

const card = (page, title) => page.locator('li.movie', { hasText: title })
const rentals = (page) => page.locator('section.counter:not(.history) .customer-rentals li')

test.beforeEach(async ({ page }) => {
  await resetDb()
  await page.goto('/#rent')
})

test('first active customer is preselected with tapes out and overdue count', async ({ page }) => {
  const picker = page.getByLabel('Customer')
  await expect(picker).toHaveValue(ids.marty.toString())
  await expect(picker.locator('option')).toHaveText([
    'Marty McFly (#1001)',
    'Ellen Ripley (#1002)',
    'Ferris Bueller (#1003)',
  ])
  await expect(page.locator('.chip')).toHaveText(['2 out', '1 overdue'])
})

test('renting decreases stock and adds the tape to the customer', async ({ page }) => {
  await page.getByLabel('Customer').selectOption({ label: 'Ferris Bueller (#1003)' })
  await expect(page.getByText('No tapes out')).toBeVisible()
  await expect(card(page, 'Die Hard').locator('.stock')).toHaveText('4/4')

  await card(page, 'Die Hard').getByRole('button', { name: 'Rent' }).click()

  await expect(card(page, 'Die Hard').locator('.stock')).toHaveText('3/4')
  await expect(rentals(page)).toHaveCount(1)
  await expect(rentals(page).first()).toContainText('Die Hard')
  await expect(page.locator('.chip')).toHaveText(['1 out'])
})

test('rent button shows Out and is disabled when no copies are free', async ({ page }) => {
  const button = card(page, 'Ghostbusters').getByRole('button')
  await expect(button).toHaveText('Out')
  await expect(button).toBeDisabled()
  await expect(card(page, 'Ghostbusters').locator('.stock')).toHaveText('0/1')
})

test('overdue rentals are listed first and marked red', async ({ page }) => {
  await expect(rentals(page)).toHaveCount(2)
  const first = rentals(page).first()
  await expect(first).toContainText('Back to the Future')
  await expect(first).toContainText('Overdue')
  await expect(first).toHaveClass(/overdue/)
  await expect(first.locator('.dates')).toHaveCSS('color', 'rgb(255, 42, 109)')
  await expect(rentals(page).nth(1)).not.toHaveClass(/overdue/)
  await expect(rentals(page).nth(1).locator('.dates')).not.toHaveCSS('color', 'rgb(255, 42, 109)')
})

test('returning from the rented tapes list', async ({ page }) => {
  await rentals(page).filter({ hasText: 'Back to the Future' }).getByRole('button', { name: 'Return' }).click()

  await expect(rentals(page)).toHaveCount(1)
  await expect(rentals(page).first()).toContainText('Aliens')
  await expect(card(page, 'Back to the Future').locator('.stock')).toHaveText('2/2')
  await expect(page.locator('.chip')).toHaveText(['1 out'])
})

test('returning from the movie modal', async ({ page }) => {
  await card(page, 'Aliens').locator('.title').click()
  const modal = page.getByRole('dialog')
  await expect(modal).toContainText('1/3 in stock')

  await modal.locator('.copies li', { hasText: 'Ellen Ripley' }).getByRole('button', { name: 'Return' }).click()

  await expect(modal).toContainText('2/3 in stock')
  await expect(modal.locator('.copies li', { hasText: 'Ellen Ripley' })).toHaveCount(0)
  await expect(modal.getByText('In stock', { exact: true })).toHaveCount(2)
})

test('movie modal closes with Esc, the close button and a backdrop click', async ({ page }) => {
  const modal = page.getByRole('dialog')
  const open = async () => {
    await card(page, 'Die Hard').locator('.title').click()
    await expect(modal).toBeVisible()
    await expect(modal).toContainText('Die Hard')
  }

  await open()
  await page.keyboard.press('Escape')
  await expect(modal).toHaveCount(0)

  await open()
  await modal.getByRole('button', { name: 'Close' }).click()
  await expect(modal).toHaveCount(0)

  await open()
  await page.mouse.click(5, 5)
  await expect(modal).toHaveCount(0)
})
