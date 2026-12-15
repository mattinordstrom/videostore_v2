import { expect, test } from '@playwright/test'
import { resetDb } from './db.js'

test('the tab is kept in the URL hash across reloads', async ({ page }) => {
  await resetDb()
  await page.goto('/')
  await expect(page.getByRole('link', { name: 'Rent' })).toHaveClass('active')

  await page.getByRole('link', { name: 'Customers' }).click()
  await expect(page).toHaveURL(/#customers$/)
  await page.reload()
  await expect(page.getByRole('link', { name: 'Customers' })).toHaveClass('active')
  await expect(page.getByRole('heading', { name: 'New customer' })).toBeVisible()

  await page.getByRole('link', { name: 'Admin' }).click()
  await page.reload()
  await expect(page.getByRole('heading', { name: 'Add movie' })).toBeVisible()
})

test('an empty database shows an empty shelf', async ({ page }) => {
  await resetDb({ customers: [], movies: [] })
  await page.goto('/')
  await expect(page.getByText('No tapes on the shelf yet')).toBeVisible()
  await expect(page.getByText('No tapes out')).toBeVisible()
})
