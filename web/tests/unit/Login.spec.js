import { mount, RouterLinkStub } from '@vue/test-utils'
import axios from 'axios'
import MockAdapter from 'axios-mock-adapter'
import flushPromises from 'flush-promises'
import Login from '../../src/views/Login.vue'
import { track } from '../../src/track'

jest.mock('../../src/track', () => ({
  ...jest.requireActual('../../src/track'),
  track: jest.fn()
}))

beforeEach(() => track.mockClear())

test('Login success', async () => {
  const mockRouter = { push: jest.fn() }

  let email
  let password

  const mock = new MockAdapter(axios)
  mock.onPost('/api/user/login').reply(function (config) {
    const request = JSON.parse(config.data)
    email = request.email
    password = request.password
    return [200, {
      data: {
        success: true
      }
    }]
  })

  const wrapper = mount(Login,
    {
      attachTo: document.body,
      props: {
        checkUserSession: jest.fn()
      },
      global: {
        components: {
          RouterLink: RouterLinkStub
        },
        mocks: {
          $route: { path: '/login', query: {} },
          $router: mockRouter
        }
      }
    }
  )

  await flushPromises()

  await wrapper.find('#email').setValue('username@example.com')
  await wrapper.find('#password').setValue('password')
  await wrapper.find('#submit').trigger('click')

  await flushPromises()

  expect(wrapper.find('#error').text()).toBe('')
  expect(email).toBe('username@example.com')
  expect(password).toBe('password')
  expect(mockRouter.push).toHaveBeenCalledWith('/')

  wrapper.unmount()
})

test('Login failed', async () => {
  const mockRouter = { push: jest.fn() }

  let email
  let password

  const mock = new MockAdapter(axios)
  mock.onPost('/api/user/login').reply(function (config) {
    const request = JSON.parse(config.data)
    email = request.email
    password = request.password
    return [400, { message: 'login failed' }]
  })

  const wrapper = mount(Login,
    {
      attachTo: document.body,
      props: {
        checkUserSession: jest.fn()
      },
      global: {
        components: {
          RouterLink: RouterLinkStub
        },
        mocks: {
          $route: { path: '/login', query: {} },
          $router: mockRouter
        }
      }
    }
  )

  await flushPromises()

  await wrapper.find('#email').setValue('username@example.com')
  await wrapper.find('#password').setValue('password')
  await wrapper.find('#submit').trigger('click')

  await flushPromises()

  expect(wrapper.find('#error').text()).toBe('login failed')
  expect(email).toBe('username@example.com')
  expect(password).toBe('password')
  expect(mockRouter.push).toHaveBeenCalledTimes(0)

  wrapper.unmount()
})

function mountLogin () {
  return mount(Login, {
    props: { checkUserSession: jest.fn() },
    global: {
      components: { RouterLink: RouterLinkStub },
      mocks: { $route: { path: '/login', query: {} }, $router: { push: jest.fn() } }
    }
  })
}

test('the fields are typed so a phone offers the right keyboard and a manager fills them', () => {
  const wrapper = mountLogin()
  const email = wrapper.find('[data-testid="login-email"]')
  const password = wrapper.find('[data-testid="login-password"]')

  expect(email.attributes('type')).toBe('email')
  expect(email.attributes('autocomplete')).toBe('email')
  expect(email.attributes('autocapitalize')).toBe('off')
  expect(password.attributes('autocomplete')).toBe('current-password')
  wrapper.unmount()
})

test('the log in page is counted, so the account route can be told from the signup route', () => {
  const wrapper = mountLogin()

  expect(track.mock.calls.map(call => call[0])).toEqual(['login.view'])
  wrapper.unmount()
})
