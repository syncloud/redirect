import { test, expect, shoot } from './fixtures'
import { uniqueEmail, registerUser, activateLatestUser, loginUser } from './helpers/user'
import { clearEmails } from './helpers/mailhog'

test('user can register, activate, and log in', async ({ page }, testInfo) => {
  const email = uniqueEmail('auth')
  const password = 'password123'

  await registerUser(page, email, password)
  await activateLatestUser(page)
  await loginUser(page, email, password)

  await expect(page.getByTestId('no-devices')).toBeVisible()
  await expect(page.getByTestId('no-devices-steps')).toContainText('install Syncloud on your own hardware')
  await expect(page.getByTestId('no-devices-setup')).toHaveAttribute('href', 'https://syncloud.org/setup')
  await shoot(page, testInfo, 'devices-empty')
})

test('invalid email shows login validation error', async ({ page }, testInfo) => {
  await page.goto('/login')
  await page.getByTestId('login-email').fill('wrong_user@wrong')
  await page.getByTestId('login-password').fill('wrong_password')
  await page.getByTestId('login-submit').click()

  await expect(page.locator('#help-email')).toContainText('Not valid email')
  await shoot(page, testInfo, 'login-invalid-email')
})

test('a malformed address never reaches the server', async ({ page }) => {
  await page.goto('/login')
  await page.getByTestId('login-email').fill('wrong_user')
  await page.getByTestId('login-password').fill('wrong_password')
  await page.getByTestId('login-submit').click()

  await expect(page.getByTestId('login-form')).toBeVisible()
  await expect(page.locator('#error')).toHaveText('')
})

test('wrong password shows authentication error', async ({ page }, testInfo) => {
  await page.goto('/login')
  await page.getByTestId('login-email').fill('wrong_user@example.com')
  await page.getByTestId('login-password').fill('wrong_password')
  await page.getByTestId('login-submit').click()

  await expect(page.locator('#error')).toContainText('authentication failed')
  await shoot(page, testInfo, 'login-failed')
})

test('a visitor reaches the signup form from the front page without going through log in', async ({ page }, testInfo) => {
  await page.goto('/')

  await expect(page.getByTestId('home-register')).toBeVisible()
  await shoot(page, testInfo, 'home-register-card')
  await page.getByTestId('home-register').click()

  await expect(page.getByTestId('register-form')).toBeVisible()
  await expect(page.getByTestId('register-subtitle')).not.toContainText('£')
  await expect(page.getByTestId('register-password-hint')).toBeVisible()
})

test('an account created from the front page can be activated and used', async ({ page }) => {
  const email = uniqueEmail('home-signup')
  const password = 'password123'

  await clearEmails()
  await page.goto('/')
  await page.getByTestId('home-register').click()
  await page.getByTestId('register-email').fill(email)
  await page.getByTestId('register-password').fill(password)
  await page.getByTestId('register-submit').click()

  await expect(page.getByTestId('check-email-complete')).toBeVisible()
  await activateLatestUser(page)
  await loginUser(page, email, password)

  await expect(page.getByTestId('no-devices')).toBeVisible()
})

test('a password the server will refuse is spelled out on the form first', async ({ page }) => {
  await page.goto('/')
  await page.getByTestId('home-register').click()

  await expect(page.getByTestId('register-password-hint')).toContainText('7 characters or more')
})
