import { mount, RouterLinkStub } from '@vue/test-utils'
import axios from 'axios'
import MockAdapter from 'axios-mock-adapter'
import flushPromises from 'flush-promises'
import Register from '../../src/views/Register.vue'
import { track } from '../../src/track'

jest.mock('../../src/track', () => ({
  ...jest.requireActual('../../src/track'),
  track: jest.fn()
}))

const names = () => track.mock.calls.map(call => call[0])

async function register (query) {
  let posted
  const mock = new MockAdapter(axios)
  mock.onPost('/api/user/create').reply(function (config) {
    posted = JSON.parse(config.data)
    return [200, { data: { success: true } }]
  })

  const wrapper = mount(Register, {
    attachTo: document.body,
    global: {
      components: { RouterLink: RouterLinkStub },
      mocks: {
        $route: { path: '/register', query },
        $router: { push: jest.fn() }
      }
    }
  })

  await flushPromises()
  await wrapper.find('#register_email').setValue('user@example.com')
  await wrapper.find('#register_password').setValue('password123')
  await wrapper.find('#btnregister').trigger('click')
  await flushPromises()

  mock.restore()
  wrapper.unmount()
  return posted
}

function mountRegister () {
  return mount(Register, {
    global: {
      components: { RouterLink: RouterLinkStub },
      mocks: { $route: { path: '/register', query: {} }, $router: { push: jest.fn() } }
    }
  })
}

function atDate (iso) {
  jest.spyOn(Date, 'now').mockReturnValue(new Date(iso).getTime())
}

beforeEach(() => track.mockClear())

afterEach(() => {
  jest.restoreAllMocks()
})

test('quotes the current monthly price before the price change date', () => {
  atDate('2026-10-14T23:00:00Z')
  const wrapper = mountRegister()
  expect(wrapper.find('[data-testid="register-plan"]').text())
    .toBe('First month free, then £5 a month. Cancel anytime.')
  wrapper.unmount()
})

test('quotes the new monthly price from the price change date', () => {
  atDate('2026-10-15T00:00:00Z')
  const wrapper = mountRegister()
  expect(wrapper.find('[data-testid="register-plan"]').text())
    .toBe('First month free, then £7 a month. Cancel anytime.')
  wrapper.unmount()
})

test('the form says the account is free before it mentions a price', () => {
  const wrapper = mountRegister()
  const subtitle = wrapper.find('[data-testid="register-subtitle"]')

  expect(subtitle.text()).toBe('Free to create.')
  expect(subtitle.text()).not.toContain('£')
  wrapper.unmount()
})

test('the password rule is on the form, not waiting behind a rejection', () => {
  const wrapper = mountRegister()
  const hint = wrapper.find('[data-testid="register-password-hint"]')

  expect(hint.text()).toBe('7 characters or more.')
  expect(hint.classes()).toContain('sc-help-hint')
  wrapper.unmount()
})

test('a rule nobody has broken yet does not read as a rejection', async () => {
  const wrapper = mountRegister()
  await wrapper.setData({ isPasswordError: true, passwordError: 'Should be 7 or more characters' })

  expect(wrapper.find('[data-testid="register-password-hint"]').exists()).toBe(false)
  expect(wrapper.find('#help-password').text()).toBe('Should be 7 or more characters')
  wrapper.unmount()
})

test('the fields are typed so a phone offers the right keyboard and a manager fills them', () => {
  const wrapper = mountRegister()
  const email = wrapper.find('[data-testid="register-email"]')
  const password = wrapper.find('[data-testid="register-password"]')

  expect(email.attributes('type')).toBe('email')
  expect(email.attributes('autocomplete')).toBe('email')
  expect(email.attributes('autocapitalize')).toBe('off')
  expect(password.attributes('autocomplete')).toBe('new-password')
  wrapper.unmount()
})

test('the form view and the attempt are counted separately', async () => {
  const mock = new MockAdapter(axios)
  mock.onPost('/api/user/create').reply(200, { data: { success: true } })

  const wrapper = mountRegister()
  expect(names()).toEqual(['register.view'])

  await wrapper.find('[data-testid="register-email"]').setValue('user@example.com')
  await wrapper.find('[data-testid="register-password"]').setValue('password123')
  await wrapper.find('[data-testid="register-form"]').trigger('submit')
  await flushPromises()

  expect(names()).toEqual(['register.view', 'register.submit'])
  mock.restore()
  wrapper.unmount()
})

test('a rejected attempt is counted as a failure, not as a registration', async () => {
  const mock = new MockAdapter(axios)
  mock.onPost('/api/user/create').reply(400, {
    parameters_messages: [{ parameter: 'email', messages: ['Email is already registered'] }]
  })

  const wrapper = mountRegister()
  await wrapper.find('[data-testid="register-email"]').setValue('taken@example.com')
  await wrapper.find('[data-testid="register-password"]').setValue('password123')
  await wrapper.find('[data-testid="register-form"]').trigger('submit')
  await flushPromises()

  expect(names()).toEqual(['register.view', 'register.submit', 'register.failed'])
  expect(wrapper.find('#help-email').text()).toBe('Email is already registered')
  mock.restore()
  wrapper.unmount()
})

test('tells the user they will need their own hardware next', async () => {
  const wrapper = mount(Register, {
    global: {
      components: { RouterLink: RouterLinkStub },
      mocks: { $route: { path: '/register', query: {} }, $router: { push: jest.fn() } }
    }
  })
  const note = wrapper.find('[data-testid="register-next-steps"]')
  expect(note.exists()).toBe(true)
  expect(note.text()).toContain('your own hardware')
  expect(wrapper.find('[data-testid="register-setup-link"]').attributes('href'))
    .toBe('https://syncloud.org/setup')
  wrapper.unmount()
})

test('forwards gclid from the query string', async () => {
  const posted = await register({ gclid: 'Cj0KCQjw-abc_123' })
  expect(posted.email).toBe('user@example.com')
  expect(posted.gclid).toBe('Cj0KCQjw-abc_123')
})

test('omits gclid when the query string has none', async () => {
  const posted = await register({})
  expect(posted.email).toBe('user@example.com')
  expect(posted.gclid).toBeUndefined()
})

test('does not treat other query parameters as gclid', async () => {
  const posted = await register({ utm_source: 'newsletter' })
  expect(posted.gclid).toBeUndefined()
})

test('omits an empty gclid', async () => {
  const posted = await register({ gclid: '' })
  expect(posted.gclid).toBeUndefined()
})
