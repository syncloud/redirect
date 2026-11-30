import { mount, RouterLinkStub } from '@vue/test-utils'
import axios from 'axios'
import MockAdapter from 'axios-mock-adapter'
import flushPromises from 'flush-promises'
import Account from '../../src/views/Account.vue'
import { ElButton, ElRadioGroup, ElRadioButton, ElRow, ElCol, ElImage, ElInput, ElIcon, ElSwitch, ElCard, ElTag } from 'element-plus'

test('Notifications disable', async () => {
  let notificationsEnabled

  const mock = new MockAdapter(axios)
  mock.onGet('/api/user').reply(200,
    {
      data: {
        active: true,
        email: 'test@example.com',
        notification_enabled: true,
        update_token: '0a'
      }
    }
  )

  mock.onPost('/api/notification/disable').reply(function (_) {
    notificationsEnabled = false
    return [200, { success: true }]
  })

  mock.onGet('/api/user/email').reply(200, { data: { email: 'test@example.com', pending_email: null } })
  mock.onGet('/api/plan').reply(200, { data: { plan_id: '1', client_id: '2' } })

  const wrapper = mount(Account,
    {
      attachTo: document.body,
      global: {
        components: {
          RouterLink: RouterLinkStub
        },
        stubs: {
          CustomDialog: {
            template: '<button :id="id" />',
            props: { id: String },
            methods: {
              show () {
              }
            }
          },
          'el-col': ElCol,
          'el-row': ElRow,
          'el-radio-button': ElRadioButton,
          'el-radio-group': ElRadioGroup,
          'el-button': ElButton,
          'el-image': ElImage,
          'el-input': ElInput,
          'el-icon': ElIcon,
          'el-switch': ElSwitch,
          'el-card': ElCard,
          'el-tag': ElTag
        }
      }

    }
  )

  await flushPromises()

  await wrapper.find('#chk_email').trigger('click')
  await wrapper.find('#save').trigger('click')

  await flushPromises()

  expect(notificationsEnabled).toBe(false)
  wrapper.unmount()
})

test('Notifications subscribe', async () => {
  let subscribed

  const mock = new MockAdapter(axios)
  mock.onGet('/api/user').reply(200,
    {
      data: {
        active: true,
        email: 'test@example.com',
        notification_enabled: false,
        update_token: '0a'
      }
    }
  )

  mock.onPost('/api/notification/enable').reply(function (_) {
    subscribed = true
    return [200, { success: true }]
  })

  mock.onGet('/api/user/email').reply(200, { data: { email: 'test@example.com', pending_email: null } })
  mock.onGet('/api/plan').reply(200, { data: { plan_id: '1', client_id: '2' } })

  const wrapper = mount(Account,
    {
      attachTo: document.body,
      global: {
        components: {
          RouterLink: RouterLinkStub
        },
        stubs: {
          CustomDialog: {
            template: '<button :id="id" />',
            props: { id: String },
            methods: {
              show () {
              }
            }
          },
          'el-col': ElCol,
          'el-row': ElRow,
          'el-radio-button': ElRadioButton,
          'el-radio-group': ElRadioGroup,
          'el-button': ElButton,
          'el-image': ElImage,
          'el-input': ElInput,
          'el-icon': ElIcon,
          'el-switch': ElSwitch,
          'el-card': ElCard,
          'el-tag': ElTag
        }
      }

    }
  )

  await flushPromises()

  await wrapper.find('#chk_email').trigger('click')
  await wrapper.find('#save').trigger('click')

  await flushPromises()

  expect(subscribed).toBe(true)
  wrapper.unmount()
})

test('Delete', async () => {
  let deleted

  const mock = new MockAdapter(axios)
  mock.onGet('/api/user').reply(200,
    {
      data: {
        active: true,
        email: 'test@example.com',
        notification_enabled: true,
        update_token: '0a'
      }
    }
  )

  mock.onDelete('/api/user').reply(function (_) {
    deleted = true
    return [200, { success: true }]
  })

  mock.onPost('/api/logout').reply(function (_) {
    return [200, { success: true }]
  })
  mock.onGet('/api/user/email').reply(200, { data: { email: 'test@example.com', pending_email: null } })
  mock.onGet('/api/plan').reply(200, { data: { plan_id: '1', client_id: '2' } })

  const wrapper = mount(Account,
    {
      attachTo: document.body,
      props: {
        checkUserSession: jest.fn()
      },
      global: {
        components: {
          RouterLink: RouterLinkStub
        },
        stubs: {
          CustomDialog: {
            template: '<button :id="id" />',
            props: { id: String },
            methods: {
              show () {
              }
            }
          },
          'el-col': ElCol,
          'el-row': ElRow,
          'el-radio-button': ElRadioButton,
          'el-radio-group': ElRadioGroup,
          'el-button': ElButton,
          'el-image': ElImage,
          'el-input': ElInput,
          'el-icon': ElIcon,
          'el-switch': ElSwitch,
          'el-card': ElCard,
          'el-tag': ElTag
        }
      }

    }
  )

  await flushPromises()

  await wrapper.find('#delete').trigger('click')
  await wrapper.find('#delete_confirmation').trigger('confirm')

  await flushPromises()

  expect(deleted).toBe(true)
  wrapper.unmount()
})

test('Crypto Subscribe', async () => {
  const mock = new MockAdapter(axios)
  mock.onGet('/api/user').reply(200,
    {
      data: {
        active: true,
        email: 'test@example.com',
        notification_enabled: true,
        update_token: '0a'
      }
    }
  )

  let subscriptionId
  mock.onPost('api/plan/subscribe/crypto').reply(function (config) {
    subscriptionId = JSON.parse(config.data).subscription_id
    return [200, { success: true }]
  })

  mock.onPost('/api/logout').reply(function (_) {
    return [200, { success: true }]
  })
  mock.onGet('/api/user/email').reply(200, { data: { email: 'test@example.com', pending_email: null } })
  mock.onGet('/api/plan').reply(200, { data: { plan_id: '1', client_id: '2' } })

  const wrapper = mount(Account,
    {
      attachTo: document.body,
      props: {
        checkUserSession: jest.fn()
      },
      global: {
        components: {
          RouterLink: RouterLinkStub
        },
        stubs: {
          CustomDialog: true,
          'el-col': ElCol,
          'el-row': ElRow,
          'el-radio-button': ElRadioButton,
          'el-radio-group': ElRadioGroup,
          'el-button': ElButton,
          'el-image': ElImage,
          'el-input': ElInput,
          'el-icon': ElIcon,
          'el-switch': ElSwitch,
          'el-card': ElCard,
          'el-tag': ElTag
        }
      }

    }
  )

  await flushPromises()

  await wrapper.find('#crypto_year').trigger('click')
  await flushPromises()
  expect(wrapper.find('#crypto_subscribe_btn').attributes('disabled')).toBe('')
  await wrapper.find('#crypto_transaction_id').setValue('12345678901')
  await wrapper.find('#crypto_subscribe_btn').trigger('click')

  await flushPromises()

  expect(subscriptionId).toBe('12345678901')
  wrapper.unmount()
})

function mountSubscribed (planData) {
  const mock = new MockAdapter(axios)
  mock.onGet('/api/user').reply(200, {
    data: {
      active: true,
      email: 'test@example.com',
      notification_enabled: true,
      update_token: '0a',
      subscription_id: 'I-SUB'
    }
  })
  mock.onGet('/api/user/email').reply(200, { data: { email: 'test@example.com', pending_email: null } })
  mock.onGet('/api/plan').reply(200, { data: Object.assign({ client_id: '2' }, planData) })
  return { mock }
}

const mountOptions = {
  attachTo: document.body,
  props: { checkUserSession: jest.fn() },
  global: {
    components: { RouterLink: RouterLinkStub },
    stubs: {
      CustomDialog: { template: '<button :id="id" />', props: { id: String } },
      'el-col': ElCol,
      'el-row': ElRow,
      'el-radio-button': ElRadioButton,
      'el-radio-group': ElRadioGroup,
      'el-button': ElButton,
      'el-image': ElImage,
      'el-input': ElInput,
      'el-icon': ElIcon,
      'el-switch': ElSwitch,
      'el-card': ElCard,
      'el-tag': ElTag
    }
  }
}

test('Max monthly subscriber sees max price and switch option', async () => {
  mountSubscribed({ current_period: 'month', current_tier: 'max' })
  const wrapper = mount(Account, mountOptions)
  await flushPromises()
  expect(wrapper.find('[data-testid="billing-current"]').text()).toBe('£15 / month')
  expect(wrapper.find('[data-testid="switch-annual"]').exists()).toBe(true)
  wrapper.unmount()
})

test('Max annual subscriber sees max annual price and no switch option', async () => {
  mountSubscribed({ current_period: 'year', current_tier: 'max' })
  const wrapper = mount(Account, mountOptions)
  await flushPromises()
  expect(wrapper.find('[data-testid="billing-current"]').text()).toBe('£180 / year')
  expect(wrapper.find('[data-testid="switch-annual"]').exists()).toBe(false)
  wrapper.unmount()
})

test('Switch to annual redirects to the approval url', async () => {
  const { mock } = mountSubscribed({ current_period: 'month', current_tier: 'pro' })
  let switched = false
  mock.onPost('/api/plan/switch').reply(function (_) {
    switched = true
    return [200, { data: { url: 'https://paypal.test/approve' } }]
  })
  const originalLocation = window.location
  Object.defineProperty(window, 'location', { configurable: true, writable: true, value: { href: '' } })

  const wrapper = mount(Account, mountOptions)
  await flushPromises()
  await wrapper.find('#switch_annual').trigger('click')
  await wrapper.find('#switch_confirmation').trigger('confirm')
  await flushPromises()

  expect(switched).toBe(true)
  expect(window.location.href).toBe('https://paypal.test/approve')

  Object.defineProperty(window, 'location', { configurable: true, writable: true, value: originalLocation })
  wrapper.unmount()
})

test('Switch to annual shows the provider message on failure', async () => {
  const { mock } = mountSubscribed({ current_period: 'month', current_tier: 'pro' })
  mock.onPost('/api/plan/switch').reply(422, { message: 'Payment for the subscription is in progress.' })

  const wrapper = mount(Account, mountOptions)
  await flushPromises()
  await wrapper.find('#switch_annual').trigger('click')
  await wrapper.find('#switch_confirmation').trigger('confirm')
  await flushPromises()

  expect(wrapper.find('[data-testid="switch-error"]').text()).toBe('Payment for the subscription is in progress.')
  wrapper.unmount()
})

function mountUnsubscribed () {
  const mock = new MockAdapter(axios)
  mock.onGet('/api/user').reply(200, {
    data: {
      active: true,
      email: 'test@example.com',
      notification_enabled: true,
      update_token: '0a'
    }
  })
  mock.onGet('/api/user/email').reply(200, { data: { email: 'test@example.com', pending_email: null } })
  mock.onGet('/api/plan').reply(200, { data: { plan_id: '1', client_id: '2' } })
  return { mock }
}

function atDate (iso) {
  jest.spyOn(Date, 'now').mockReturnValue(new Date(iso).getTime())
}

afterEach(() => {
  jest.restoreAllMocks()
})

test('Price change notice is shown before the change date', async () => {
  atDate('2026-10-14T23:00:00Z')
  mountUnsubscribed()
  const wrapper = mount(Account, mountOptions)
  await flushPromises()

  const notice = wrapper.find('[data-testid="price-change-notice"]')
  expect(notice.exists()).toBe(true)
  expect(notice.text()).toContain('£7 / month')
  expect(notice.text()).toContain('£70 / year')
  expect(notice.text()).toContain('15 October 2026')
  wrapper.unmount()
})

test('Price change notice is gone on the change date', async () => {
  atDate('2026-10-15T00:00:00Z')
  mountUnsubscribed()
  const wrapper = mount(Account, mountOptions)
  await flushPromises()

  expect(wrapper.find('[data-testid="price-change-notice"]').exists()).toBe(false)
  wrapper.unmount()
})

test('Price change notice is not shown to an active subscriber', async () => {
  atDate('2026-10-01T00:00:00Z')
  mountSubscribed({ current_period: 'month', current_tier: 'pro' })
  const wrapper = mount(Account, mountOptions)
  await flushPromises()

  expect(wrapper.find('[data-testid="billing-current"]').text()).toBe('£5 / month')
  expect(wrapper.find('[data-testid="price-change-notice"]').exists()).toBe(false)
  wrapper.unmount()
})

test('Stripe Checkout', async () => {
  const mock = new MockAdapter(axios)
  mock.onGet('/api/user').reply(200,
    {
      data: {
        active: true,
        email: 'test@example.com',
        notification_enabled: true,
        update_token: '0a'
      }
    }
  )

  let checkoutPlan
  mock.onPost('/api/plan/subscribe/stripe/checkout').reply(function (config) {
    checkoutPlan = JSON.parse(config.data).plan
    return [200, { data: { url: 'https://checkout.stripe.test/session' } }]
  })

  mock.onGet('/api/user/email').reply(200, { data: { email: 'test@example.com', pending_email: null } })
  mock.onGet('/api/plan').reply(200, { data: { plan_id: '1', client_id: '2' } })

  const originalLocation = window.location
  Object.defineProperty(window, 'location', { configurable: true, writable: true, value: { href: '' } })

  const wrapper = mount(Account,
    {
      attachTo: document.body,
      props: {
        checkUserSession: jest.fn()
      },
      global: {
        components: {
          RouterLink: RouterLinkStub
        },
        stubs: {
          CustomDialog: true,
          'el-col': ElCol,
          'el-row': ElRow,
          'el-radio-button': ElRadioButton,
          'el-radio-group': ElRadioGroup,
          'el-button': ElButton,
          'el-image': ElImage,
          'el-input': ElInput,
          'el-icon': ElIcon,
          'el-switch': ElSwitch,
          'el-card': ElCard,
          'el-tag': ElTag
        }
      }

    }
  )

  await flushPromises()

  await wrapper.find('#stripe_subscribe_btn').trigger('click')

  await flushPromises()

  expect(checkoutPlan).toBe('monthly')
  expect(window.location.href).toBe('https://checkout.stripe.test/session')

  Object.defineProperty(window, 'location', { configurable: true, writable: true, value: originalLocation })
  wrapper.unmount()
})

test('Change password', async () => {
  let request

  const mock = new MockAdapter(axios)
  mock.onGet('/api/user').reply(200, { data: { active: true, email: 'test@example.com', notification_enabled: true } })
  mock.onGet('/api/user/email').reply(200, { data: { email: 'test@example.com', pending_email: null } })
  mock.onGet('/api/plan').reply(200, { data: { plan_id: '1', client_id: '2' } })
  mock.onPost('/api/user/password').reply(function (config) {
    request = JSON.parse(config.data)
    return [200, { success: true, data: 'Password was changed' }]
  })

  const wrapper = mount(Account, {
    attachTo: document.body,
    global: {
      components: { RouterLink: RouterLinkStub },
      stubs: {
        CustomDialog: true,
        'el-col': ElCol,
        'el-row': ElRow,
        'el-radio-button': ElRadioButton,
        'el-radio-group': ElRadioGroup,
        'el-button': ElButton,
        'el-image': ElImage,
        'el-input': ElInput,
        'el-icon': ElIcon,
        'el-switch': ElSwitch,
        'el-card': ElCard,
        'el-tag': ElTag
      }
    }
  })
  await flushPromises()

  await wrapper.find('[data-testid="password-current"]').setValue('password1')
  await wrapper.find('[data-testid="password-new"]').setValue('password2')
  await wrapper.find('[data-testid="password-submit"]').trigger('click')
  await flushPromises()

  expect(request).toEqual({ current_password: 'password1', password: 'password2' })
  expect(wrapper.find('[data-testid="password-changed"]').exists()).toBe(true)
  expect(wrapper.find('[data-testid="password-current"]').element.value).toBe('')
  wrapper.unmount()
})

test('Change password shows the wrong password error', async () => {
  const mock = new MockAdapter(axios)
  mock.onGet('/api/user').reply(200, { data: { active: true, email: 'test@example.com', notification_enabled: true } })
  mock.onGet('/api/user/email').reply(200, { data: { email: 'test@example.com', pending_email: null } })
  mock.onGet('/api/plan').reply(200, { data: { plan_id: '1', client_id: '2' } })
  mock.onPost('/api/user/password').reply(400, {
    success: false,
    message: "There's an error in parameters",
    parameters_messages: [{ parameter: 'current_password', messages: ['Wrong password'] }]
  })

  const wrapper = mount(Account, {
    attachTo: document.body,
    global: {
      components: { RouterLink: RouterLinkStub },
      stubs: {
        CustomDialog: true,
        'el-col': ElCol,
        'el-row': ElRow,
        'el-radio-button': ElRadioButton,
        'el-radio-group': ElRadioGroup,
        'el-button': ElButton,
        'el-image': ElImage,
        'el-input': ElInput,
        'el-icon': ElIcon,
        'el-switch': ElSwitch,
        'el-card': ElCard,
        'el-tag': ElTag
      }
    }
  })
  await flushPromises()

  await wrapper.find('[data-testid="password-current"]').setValue('wrong')
  await wrapper.find('[data-testid="password-new"]').setValue('password2')
  await wrapper.find('[data-testid="password-submit"]').trigger('click')
  await flushPromises()

  expect(wrapper.find('[data-testid="password-error"]').text()).toBe('Wrong password')
  expect(wrapper.find('[data-testid="password-changed"]').exists()).toBe(false)
  wrapper.unmount()
})

function mountAccount () {
  return mount(Account, {
    attachTo: document.body,
    global: {
      components: { RouterLink: RouterLinkStub },
      stubs: {
        CustomDialog: true,
        'el-col': ElCol,
        'el-row': ElRow,
        'el-radio-button': ElRadioButton,
        'el-radio-group': ElRadioGroup,
        'el-button': ElButton,
        'el-image': ElImage,
        'el-input': ElInput,
        'el-icon': ElIcon,
        'el-switch': ElSwitch,
        'el-card': ElCard,
        'el-tag': ElTag
      }
    }
  })
}

test('Change email shows the pending change', async () => {
  let request
  let pending = null

  const mock = new MockAdapter(axios)
  mock.onGet('/api/user').reply(200, { data: { active: true, email: 'test@example.com', notification_enabled: true } })
  mock.onGet('/api/user/email').reply(function (_) {
    return [200, { data: { email: 'test@example.com', pending_email: pending } }]
  })
  mock.onGet('/api/plan').reply(200, { data: { plan_id: '1', client_id: '2' } })
  mock.onPost('/api/user/email').reply(function (config) {
    request = JSON.parse(config.data)
    pending = request.email
    return [200, { success: true, data: 'Confirmation link was sent to the new email' }]
  })

  const wrapper = mountAccount()
  await flushPromises()

  expect(wrapper.find('[data-testid="email-pending"]').exists()).toBe(false)

  await wrapper.find('[data-testid="email-new"]').setValue('new@example.com')
  await wrapper.find('[data-testid="email-password"]').setValue('password1')
  await wrapper.find('[data-testid="email-submit"]').trigger('click')
  await flushPromises()

  expect(request).toEqual({ current_password: 'password1', email: 'new@example.com' })
  expect(wrapper.find('[data-testid="email-pending"]').text()).toContain('new@example.com')
  expect(wrapper.find('[data-testid="email-new"]').element.value).toBe('')
  wrapper.unmount()
})

test('Change email shows the error', async () => {
  const mock = new MockAdapter(axios)
  mock.onGet('/api/user').reply(200, { data: { active: true, email: 'test@example.com', notification_enabled: true } })
  mock.onGet('/api/user/email').reply(200, { data: { email: 'test@example.com', pending_email: null } })
  mock.onGet('/api/plan').reply(200, { data: { plan_id: '1', client_id: '2' } })
  mock.onPost('/api/user/email').reply(400, {
    success: false,
    message: "There's an error in parameters",
    parameters_messages: [{ parameter: 'email', messages: ['Email is already registered'] }]
  })

  const wrapper = mountAccount()
  await flushPromises()

  await wrapper.find('[data-testid="email-new"]').setValue('taken@example.com')
  await wrapper.find('[data-testid="email-password"]').setValue('password1')
  await wrapper.find('[data-testid="email-submit"]').trigger('click')
  await flushPromises()

  expect(wrapper.find('[data-testid="email-error"]').text()).toBe('Email is already registered')
  expect(wrapper.find('[data-testid="email-pending"]').exists()).toBe(false)
  wrapper.unmount()
})

test('Change email can be cancelled', async () => {
  let pending = 'new@example.com'

  const mock = new MockAdapter(axios)
  mock.onGet('/api/user').reply(200, { data: { active: true, email: 'test@example.com', notification_enabled: true } })
  mock.onGet('/api/user/email').reply(function (_) {
    return [200, { data: { email: 'test@example.com', pending_email: pending } }]
  })
  mock.onGet('/api/plan').reply(200, { data: { plan_id: '1', client_id: '2' } })
  mock.onDelete('/api/user/email').reply(function (_) {
    pending = null
    return [200, { success: true, data: 'Email change was cancelled' }]
  })

  const wrapper = mountAccount()
  await flushPromises()

  expect(wrapper.find('[data-testid="email-pending"]').exists()).toBe(true)
  await wrapper.find('[data-testid="email-cancel"]').trigger('click')
  await flushPromises()

  expect(wrapper.find('[data-testid="email-pending"]').exists()).toBe(false)
  wrapper.unmount()
})
