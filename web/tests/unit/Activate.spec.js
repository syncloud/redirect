import { mount, RouterLinkStub } from '@vue/test-utils'
import axios from 'axios'
import MockAdapter from 'axios-mock-adapter'
import flushPromises from 'flush-promises'
import Activate from '../../src/views/Activate.vue'
import { track } from '../../src/track'

jest.mock('../../src/track', () => ({
  ...jest.requireActual('../../src/track'),
  track: jest.fn()
}))

beforeEach(() => track.mockClear())

test('Activate success', async () => {
  let token

  const mock = new MockAdapter(axios)
  mock.onPost('api/user/activate').reply(function (config) {
    token = JSON.parse(config.data).token
    return [200, { data: 'OK' }]
  })

  const wrapper = mount(Activate,
    {
      attachTo: document.body,
      global: {
        components: { RouterLink: RouterLinkStub },
        mocks: {
          $route: { query: { token: '123' } }
        }
      }

    }
  )

  await flushPromises()

  expect(token).toBe('123')
  expect(wrapper.get('#activated').text()).toBe('OK')
  wrapper.unmount()
})

test('Activate no token', async () => {
  const wrapper = mount(Activate,
    {
      attachTo: document.body,
      global: {
        components: { RouterLink: RouterLinkStub },
        mocks: {
          $route: { query: {} }
        }
      }

    }
  )

  await flushPromises()

  expect(wrapper.get('#activated').text()).toBe('Unknown token')
  wrapper.unmount()
})

test('Activate error', async () => {
  const mock = new MockAdapter(axios)
  mock.onPost('api/user/activate').reply(function (config) {
    return [400, { message: 'error' }]
  })

  const wrapper = mount(Activate,
    {
      attachTo: document.body,
      global: {
        components: { RouterLink: RouterLinkStub },
        mocks: {
          $route: { query: { token: '123' } }
        }
      }

    }
  )

  await flushPromises()

  expect(wrapper.get('#activated').text()).toBe('error')
  wrapper.unmount()
})

test('Activate unknown error', async () => {
  const mockRouter = { push: jest.fn() }
  const mock = new MockAdapter(axios)
  mock.onPost('api/user/activate').reply(function (config) {
    return [400, { }]
  })

  const wrapper = mount(Activate,
    {
      attachTo: document.body,
      global: {
        components: { RouterLink: RouterLinkStub },
        mocks: {
          $route: { query: { token: '123' } },
          $router: mockRouter
        }
      }

    }
  )

  await flushPromises()

  expect(mockRouter.push).toHaveBeenCalledWith('/error')
  wrapper.unmount()
})

function mountActivate (query) {
  return mount(Activate, {
    global: {
      components: { RouterLink: RouterLinkStub },
      mocks: { $route: { query }, $router: { push: jest.fn() } }
    }
  })
}

test('opening the link from the email is counted', async () => {
  const mock = new MockAdapter(axios)
  mock.onPost('api/user/activate').reply(200, { data: 'User was activated' })

  const wrapper = mountActivate({ token: '123' })
  await flushPromises()

  expect(track.mock.calls.map(call => call[0])).toEqual(['activate.opened'])
  mock.restore()
  wrapper.unmount()
})

test('arriving with no token is counted as a failure, not as an activation', async () => {
  const wrapper = mountActivate({})
  await flushPromises()

  expect(track.mock.calls.map(call => call[0])).toEqual(['activate.failed'])
  wrapper.unmount()
})

test('a token the server refuses is counted as a failure', async () => {
  const mock = new MockAdapter(axios)
  mock.onPost('api/user/activate').reply(400, { message: 'Unknown token' })

  const wrapper = mountActivate({ token: 'stale' })
  await flushPromises()

  expect(track.mock.calls.map(call => call[0])).toEqual(['activate.opened', 'activate.failed'])
  expect(wrapper.find('[data-testid="activate-message"]').text()).toBe('Unknown token')
  mock.restore()
  wrapper.unmount()
})
