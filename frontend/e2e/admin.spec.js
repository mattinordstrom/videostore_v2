import { expect, test } from '@playwright/test'
import { resetDb } from './db.js'

const row = (page, title) => page.locator('table.catalogue tbody tr', { hasText: title })
const rentedCell = (page, title) => row(page, title).locator('td').nth(3)

test.beforeEach(async ({ page }) => {
  await resetDb()
  await page.goto('/#admin')
})

test('adding a movie puts it on the shelf in its category', async ({ page }) => {
  await page.getByLabel('Title').fill('RoboCop')
  await page.getByLabel('Year').fill('1987')
  await page.getByLabel('Category').selectOption('Action')
  await page.getByLabel('Copies').fill('2')
  await page.getByRole('button', { name: 'Add' }).click()

  await expect(rentedCell(page, 'RoboCop')).toHaveText('0/2')
  await expect(page.getByLabel('Title')).toHaveValue('')

  await page.getByRole('link', { name: 'Rent' }).click()
  const action = page.locator('section.category', { has: page.getByRole('heading', { name: 'Action' }) })
  await expect(action.locator('li.movie', { hasText: 'RoboCop' }).locator('.stock')).toHaveText('2/2')
})

test('a duplicate title shows the error bar', async ({ page }) => {
  await page.getByLabel('Title').fill('Aliens')
  await page.getByLabel('Year').fill('1986')
  await page.getByRole('button', { name: 'Add' }).click()

  await expect(page.locator('.error')).toContainText('already exists')
  await expect(row(page, 'Aliens')).toHaveCount(1)
})

test('changing the number of copies', async ({ page }) => {
  await row(page, 'Die Hard').getByRole('spinbutton').fill('6')
  await row(page, 'Die Hard').getByRole('button', { name: 'Save copies' }).click()
  await expect(rentedCell(page, 'Die Hard')).toHaveText('0/6')

  await row(page, 'Die Hard').getByRole('spinbutton').fill('2')
  await row(page, 'Die Hard').getByRole('button', { name: 'Save copies' }).click()
  await expect(rentedCell(page, 'Die Hard')).toHaveText('0/2')
})

test('copies cannot go below the rented count', async ({ page }) => {
  const input = row(page, 'Aliens').getByRole('spinbutton')
  await expect(input).toHaveAttribute('min', '2')

  await input.fill('1')
  await row(page, 'Aliens').getByRole('button', { name: 'Save copies' }).click()
  expect(await input.evaluate((el) => el.validity.rangeUnderflow)).toBe(true)

  await page.reload()
  await expect(rentedCell(page, 'Aliens')).toHaveText('2/3')
})

test('delete is disabled while copies are rented', async ({ page }) => {
  await expect(row(page, 'Aliens').getByRole('button', { name: 'Copies are still rented out' })).toBeDisabled()
})

test('deleting asks for confirmation and removes the movie', async ({ page }) => {
  const remove = row(page, 'Die Hard').getByRole('button', { name: 'Delete movie' })

  page.once('dialog', (d) => d.dismiss())
  await remove.click()
  await expect(row(page, 'Die Hard')).toHaveCount(1)

  page.once('dialog', (d) => {
    expect(d.message()).toContain('Die Hard')
    d.accept()
  })
  await remove.click()
  await expect(row(page, 'Die Hard')).toHaveCount(0)

  await page.reload()
  await expect(row(page, 'Die Hard')).toHaveCount(0)
})
