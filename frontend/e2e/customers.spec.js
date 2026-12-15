import { expect, test } from '@playwright/test'
import { ObjectId } from 'mongodb'
import { ids, resetDb } from './db.js'

const rows = (page) => page.locator('table.catalogue tbody tr')
const row = (page, name) => rows(page).filter({ hasText: name })
const pickerOptions = (page) => page.getByLabel('Customer').locator('option')

async function openRent(page) {
  await page.getByRole('link', { name: 'Rent' }).click()
}

test.beforeEach(async ({ page }) => {
  await resetDb()
  await page.goto('/#customers')
})

test('adding a customer gives the next member number and adds them to the Rent picker', async ({ page }) => {
  await page.getByLabel('Name').fill('  Doc Brown ')
  await page.getByLabel('Email').fill('doc@hillvalley.example')
  await page.getByRole('button', { name: 'Add' }).click()

  await expect(row(page, 'Doc Brown').locator('td.member')).toHaveText('1005')
  await expect(page.getByLabel('Name')).toHaveValue('')

  await openRent(page)
  await expect(pickerOptions(page).filter({ hasText: 'Doc Brown (#1005)' })).toHaveCount(1)
})

test('editing a name updates it on current rentals', async ({ page }) => {
  await row(page, 'Marty McFly').getByRole('button', { name: 'Edit' }).click()
  const editing = page.locator('tr.editing')
  await editing.getByRole('textbox').first().fill('Martin McFly')
  await editing.getByRole('button', { name: 'Save' }).click()

  await expect(page.locator('tr.editing')).toHaveCount(0)
  await expect(row(page, 'Martin McFly')).toHaveCount(1)

  await openRent(page)
  await page.locator('li.movie', { hasText: 'Aliens' }).locator('.title').click()
  await expect(page.getByRole('dialog')).toContainText('Martin McFly')
  await expect(page.getByRole('dialog')).not.toContainText('Marty McFly')
})

test('search matches name, email, phone and member number', async ({ page }) => {
  const search = page.getByPlaceholder('Name, email, phone or member #')
  const cases = [
    ['ripley', 'Ellen Ripley'],
    ['shermer.example', 'Ferris Bueller'],
    ['555-0185', 'Marty McFly'],
    ['1002', 'Ellen Ripley'],
  ]
  for (const [query, name] of cases) {
    await search.fill(query)
    await expect(rows(page)).toHaveCount(1)
    await expect(rows(page).first()).toContainText(name)
  }

  await search.fill('nobody')
  await expect(rows(page)).toHaveCount(0)
  await expect(page.getByText('No customers match')).toBeVisible()
})

test('deactivating is blocked with tapes out and hides the customer', async ({ page }) => {
  await expect(row(page, 'Marty McFly').getByRole('button', { name: 'Customer still has tapes out' })).toBeDisabled()

  page.once('dialog', (d) => d.accept())
  await row(page, 'Ferris Bueller').getByRole('button', { name: 'Deactivate' }).click()
  await expect(row(page, 'Ferris Bueller')).toHaveCount(0)

  await page.getByLabel('Show deactivated').check()
  await expect(row(page, 'Ferris Bueller')).toContainText('Deactivated')

  await openRent(page)
  await expect(pickerOptions(page)).toHaveText(['Marty McFly (#1001)', 'Ellen Ripley (#1002)'])
})

test('reactivating brings a customer back to the Rent picker', async ({ page }) => {
  await expect(row(page, 'Sarah Connor')).toHaveCount(0)
  await page.getByLabel('Show deactivated').check()
  await row(page, 'Sarah Connor').getByRole('button', { name: 'Reactivate' }).click()
  await expect(row(page, 'Sarah Connor')).not.toContainText('Deactivated')

  await openRent(page)
  await expect(pickerOptions(page).filter({ hasText: 'Sarah Connor (#1004)' })).toHaveCount(1)
})

test('Rent button switches to the Rent tab with the customer selected', async ({ page }) => {
  await row(page, 'Ellen Ripley').getByRole('button', { name: 'Rent for this customer' }).click()

  await expect(page).toHaveURL(/#rent$/)
  await expect(page.getByLabel('Customer')).toHaveValue(ids.ripley.toString())
  await expect(page.locator('section.counter:not(.history) .customer-rentals li')).toHaveCount(2)
})

test('reactivating when nobody was active selects that customer for renting', async ({ page }) => {
  await resetDb({
    customers: [{ _id: ids.sarah, memberNumber: 1004, name: 'Sarah Connor', email: '', phone: '', deactivatedAt: new Date() }],
    movies: [{ _id: new ObjectId(), title: 'The Terminator', year: 1984, category: 'Sci-Fi', copies: [{ _id: new ObjectId(), rental: null }] }],
  })
  await page.reload()
  await page.getByLabel('Show deactivated').check()
  await row(page, 'Sarah Connor').getByRole('button', { name: 'Reactivate' }).click()
  await expect(row(page, 'Sarah Connor')).not.toContainText('Deactivated')

  await openRent(page)
  await expect(page.getByLabel('Customer')).toHaveValue(ids.sarah.toString())
  await page.locator('li.movie', { hasText: 'The Terminator' }).getByRole('button', { name: 'Rent' }).click()
  await expect(page.locator('li.movie .stock')).toHaveText('0/1')
})

test('a saved edit closes even if reloading the movies fails', async ({ page }) => {
  await expect(rows(page)).toHaveCount(3)
  await page.route('**/api/movies', (route) => route.abort())

  await row(page, 'Ferris Bueller').getByRole('button', { name: 'Edit' }).click()
  await page.locator('tr.editing').getByRole('textbox').first().fill('Ferris B.')
  await page.locator('tr.editing').getByRole('button', { name: 'Save' }).click()

  await expect(page.locator('tr.editing')).toHaveCount(0)
  await expect(row(page, 'Ferris B.')).toHaveCount(1)
})
