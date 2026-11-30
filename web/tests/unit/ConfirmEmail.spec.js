import { mount, RouterLinkStub } from '@vue/test-utils'
import axios from 'axios'
import MockAdapter from 'axios-mock-adapter'
import flushPromises from 'flush-promises'
import ConfirmEmail from '../../src/views/ConfirmEmail.vue'

function mountConfirm (query) {
  return mount(ConfirmEmail, {
    attachTo: document.body,
    global: {
      components: { RouterLink: RouterLinkStub },
      mocks: {
        $route: { query: query }
      }
    }
  })
}

test('Confirm email success', async () => {
  let token

  const mock = new MockAdapter(axios)
  mock.onPost('/api/user/email/confirm').reply(function (config) {
    token = JSON.parse(config.data).token
    return [200, { data: 'Email was changed' }]
  })

  const wrapper = mountConfirm({ token: '123' })
  await flushPromises()

  expect(token).toBe('123')
  expect(wrapper.get('[data-testid="confirm-email-message"]').text()).toBe('Email was changed')
  wrapper.unmount()
})

test('Confirm email no token', async () => {
  const wrapper = mountConfirm({})
  await flushPromises()

  expect(wrapper.get('[data-testid="confirm-email-message"]').text()).toBe('Unknown token')
  wrapper.unmount()
})

test('Confirm email expired', async () => {
  const mock = new MockAdapter(axios)
  mock.onPost('/api/user/email/confirm').reply(400, { message: 'email confirmation link has expired, please request the change again' })

  const wrapper = mountConfirm({ token: '123' })
  await flushPromises()

  expect(wrapper.get('[data-testid="confirm-email-message"]').text()).toContain('expired')
  wrapper.unmount()
})
