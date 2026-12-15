import { expect, test } from '@playwright/test'
import { resetDb } from './db.js'

const cards = (page) => page.locator('li.movie .title')
const categories = (page) => page.locator('section.category h2')
const search = (page) => page.getByLabel('Search')

test.beforeEach(async () => {
  await resetDb()
})

test('shelf search filters titles anywhere, case-insensitive, and hides empty categories', async ({ page }) => {
  await page.goto('/#rent')
  await expect(cards(page)).toHaveCount(4)

  await search(page).fill('ALI')
  await expect(cards(page)).toHaveText(['Aliens'])
  await expect(categories(page)).toHaveText(['Sci-Fi'])

  await search(page).fill('the f')
  await expect(cards(page)).toHaveText(['Back to the Future'])

  await search(page).fill('zzz')
  await expect(cards(page)).toHaveCount(0)
  await expect(page.getByText('No movies match')).toBeVisible()

  await search(page).press('Escape')
  await expect(search(page)).toHaveValue('')
  await expect(cards(page)).toHaveCount(4)
})

test('in stock only hides movies with every copy out', async ({ page }) => {
  await page.goto('/#rent')
  await page.getByLabel('In stock only').check()
  await expect(cards(page)).toHaveText(['Die Hard', 'Aliens', 'Back to the Future'])
  await expect(categories(page)).toHaveText(['Action', 'Sci-Fi'])

  await search(page).fill('ghost')
  await expect(page.getByText('No movies match')).toBeVisible()
})

test('slash focuses the search, but not while typing in another field', async ({ page }) => {
  await page.goto('/#rent')
  await page.locator('body').press('/')
  await expect(search(page)).toBeFocused()
  await expect(search(page)).toHaveValue('')

  await page.getByRole('link', { name: 'Admin' }).click()
  await page.getByLabel('Title').fill('')
  await page.getByLabel('Title').pressSequentially('AC/DC')
  await expect(page.getByLabel('Title')).toHaveValue('AC/DC')
  await expect(search(page)).not.toBeFocused()
})

test('admin catalogue search', async ({ page }) => {
  const rows = page.locator('table.catalogue tbody tr td.title')
  await page.goto('/#admin')
  await expect(rows).toHaveCount(4)

  await search(page).fill('back')
  await expect(rows).toHaveText(['Back to the Future'])

  await search(page).fill('nothing here')
  await expect(rows).toHaveCount(0)
  await expect(page.getByText('No movies match')).toBeVisible()
})
