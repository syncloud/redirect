import { test, expect, shoot } from './fixtures'
import { registerActivateAndLogin } from './helpers/user'

test('a paypal monthly subscriber switches to annual billing', async ({ page }, testInfo) => {
  await registerActivateAndLogin(page, 'switch-annual')
  await page.goto('/account')

  await page.getByTestId('billing-month').click()
  await expect(page.getByTestId('paypal-faker-button')).toBeVisible()
  await page.getByTestId('paypal-faker-button').click()

  await expect(page.getByTestId('billing-current')).toHaveText('£7 / month')
  await expect(page.getByTestId('switch-annual')).toBeVisible()
  await shoot(page, testInfo, 'account-monthly')

  await page.getByTestId('switch-annual').click()
  await expect(page.getByTestId('dialog-confirm')).toBeVisible()
  await shoot(page, testInfo, 'account-switch-dialog')
  await page.getByTestId('dialog-confirm').click()

  await expect(page.getByTestId('billing-current')).toHaveText('£70 / year')
  await expect(page.getByTestId('switch-annual')).toHaveCount(0)
  await shoot(page, testInfo, 'account-annual')
})
