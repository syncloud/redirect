import { test, expect, shoot } from './fixtures'
import { clearEmails, waitForConfirmEmailUrl } from './helpers/mailhog'
import { registerActivateAndLogin, loginUser, uniqueEmail } from './helpers/user'

async function openMenu (page) {
  const burger = page.getByTestId('menu-burger')
  if (await burger.isVisible()) {
    await burger.click()
  }
}

test('user can change email from the account page and log in with it', async ({ page }, testInfo) => {
  const { password } = await registerActivateAndLogin(page, 'change-email', 'password123')
  const newEmail = uniqueEmail('change-email-new')

  await openMenu(page)
  await page.getByTestId('nav-account').click()
  await expect(page.getByTestId('account-title')).toBeVisible()

  await page.getByTestId('email-new').fill(newEmail)
  await page.getByTestId('email-password').fill('wrong-password')
  await page.getByTestId('email-submit').click()
  await expect(page.getByTestId('email-error')).toBeVisible()
  await expect(page.getByTestId('email-pending')).toHaveCount(0)
  await shoot(page, testInfo, 'email-wrong-password')

  await clearEmails()
  await page.getByTestId('email-password').fill(password)
  await page.getByTestId('email-submit').click()
  await expect(page.getByTestId('email-pending')).toContainText(newEmail)
  await expect(page.getByTestId('email-error')).toHaveCount(0)
  await shoot(page, testInfo, 'email-pending')

  const confirmUrl = await waitForConfirmEmailUrl()
  await page.goto(confirmUrl)
  await expect(page.getByTestId('confirm-email-message')).toContainText('Email was changed')
  await shoot(page, testInfo, 'email-confirmed')

  await page.getByTestId('confirm-email-account').click()
  await expect(page.getByTestId('account-email')).toHaveText(newEmail)
  await expect(page.getByTestId('email-pending')).toHaveCount(0)
  await shoot(page, testInfo, 'email-changed')

  await openMenu(page)
  await page.getByTestId('nav-logout').click()
  await expect(page).toHaveURL(/\/login/)

  await loginUser(page, newEmail, password)
})
