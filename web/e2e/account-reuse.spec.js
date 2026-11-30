import { test, expect, shoot } from './fixtures'
import { uniqueEmail, registerUser, activateLatestUser, loginUser } from './helpers/user'

test('deleting an account does not leave a session that opens a new account with the same email', async ({ page }, testInfo) => {
  const email = uniqueEmail('reuse')
  const password = 'password123'

  await registerUser(page, email, password)
  await activateLatestUser(page)
  await loginUser(page, email, password)

  await page.goto('/account')
  await expect(page.getByTestId('account-title')).toBeVisible()
  await page.getByTestId('account-delete').click()
  await expect(page.getByTestId('dialog-confirm')).toBeVisible()
  await shoot(page, testInfo, 'account-delete-dialog')
  await page.getByTestId('dialog-confirm').click()
  await expect(page.getByTestId('login-form')).toBeVisible()

  await registerUser(page, email, password)
  await activateLatestUser(page)

  await page.goto('/')
  await expect(page.getByTestId('home-intro')).toBeVisible()
  await expect(page.getByTestId('no-devices')).toHaveCount(0)
})
