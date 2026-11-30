import { test, expect, shoot } from './fixtures'
import { registerActivateAndLogin } from './helpers/user'

test('user can toggle notifications, subscribe with crypto, and cancel subscription', async ({ page }, testInfo) => {
  const { email } = await registerActivateAndLogin(page, 'account')
  await page.goto('/account')

  await expect(page.getByTestId('account-title')).toBeVisible()
  await expect(page.getByTestId('account-email'),
    'the page must say which account is signed in').toHaveText(email)
  await shoot(page, testInfo, 'account')

  const checkbox = page.locator('#chk_email')
  const initialValue = await checkbox.isChecked()
  await page.getByTestId('notification-toggle').click()
  await page.locator('#save').click()
  await expect(checkbox).toBeChecked({ checked: !initialValue })

  await page.locator('#crypto_year').click()
  await page.locator('#crypto_transaction_id').fill('12345678901')
  await page.locator('#crypto_subscribe_btn').click()
  await expect(page.getByTestId('billing-current')).toBeVisible()
  await expect(page.getByTestId('price-change-notice'),
    'an active subscriber must not see the price change notice').toHaveCount(0)
  await shoot(page, testInfo, 'account-subscribed')

  await page.locator('#cancel').click()
  await expect(page.getByTestId('dialog-confirm')).toBeVisible()
  await shoot(page, testInfo, 'account-cancel-dialog')
  await page.getByTestId('dialog-confirm').click()
  await expect(page.getByTestId('subscription-inactive')).toBeVisible()
  await shoot(page, testInfo, 'account-cancelled')
})
