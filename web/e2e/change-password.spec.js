import { test, expect, shoot } from './fixtures'
import { registerActivateAndLogin, loginUser } from './helpers/user'

async function openMenu (page) {
  const burger = page.getByTestId('menu-burger')
  if (await burger.isVisible()) {
    await burger.click()
  }
}

test('user can change password from the account page and log in with it', async ({ page }, testInfo) => {
  const { email } = await registerActivateAndLogin(page, 'change-password', 'password123')

  await openMenu(page)
  await page.getByTestId('nav-account').click()
  await expect(page.getByTestId('account-title')).toBeVisible()

  await page.getByTestId('password-current').fill('wrong-password')
  await page.getByTestId('password-new').fill('password456')
  await page.getByTestId('password-submit').click()
  await expect(page.getByTestId('password-error')).toBeVisible()
  await expect(page.getByTestId('password-changed')).toHaveCount(0)
  await shoot(page, testInfo, 'password-wrong')

  await page.getByTestId('password-current').fill('password123')
  await page.getByTestId('password-new').fill('password456')
  await page.getByTestId('password-submit').click()
  await expect(page.getByTestId('password-changed')).toBeVisible()
  await expect(page.getByTestId('password-error')).toHaveCount(0)
  await shoot(page, testInfo, 'password-changed')

  await openMenu(page)
  await page.getByTestId('nav-logout').click()
  await expect(page).toHaveURL(/\/login/)

  await loginUser(page, email, 'password456')
})
