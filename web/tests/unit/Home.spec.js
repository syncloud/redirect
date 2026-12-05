import { mount } from '@vue/test-utils'
import Home from '../../src/views/Home.vue'
import { track } from '../../src/track'

jest.mock('../../src/track', () => ({
  ...jest.requireActual('../../src/track'),
  track: jest.fn()
}))

beforeEach(() => track.mockClear())

const names = () => track.mock.calls.map(call => call[0])

const RouterLinkStub = { props: ['to'], template: '<a :href="to"><slot /></a>' }

function mountHome (loggedIn) {
  return mount(Home, {
    props: { loggedIn, checkUserSession: jest.fn() },
    global: {
      components: { RouterLink: RouterLinkStub },
      stubs: { Devices: true }
    }
  })
}

test('a visitor with no account is told what this is and where to go', () => {
  const wrapper = mountHome(false)

  expect(wrapper.find('[data-testid="home-intro"]').exists()).toBe(true)
  expect(wrapper.find('[data-testid="home-login"]').attributes('href')).toBe('/login')
  expect(wrapper.find('[data-testid="home-shop"]').attributes('href')).toBe('/shop')
  expect(wrapper.find('[data-testid="home-build"]').attributes('href'))
    .toBe('https://syncloud.org/setup')
})

test('someone setting up a device can create an account without going through log in', () => {
  const wrapper = mountHome(false)

  expect(wrapper.find('[data-testid="home-register"]').attributes('href')).toBe('/register')
})

test('the way in is the loudest thing on the page', () => {
  const wrapper = mountHome(false)
  const register = wrapper.find('[data-testid="home-register"]')
  const login = wrapper.find('[data-testid="home-login"]')

  expect(register.classes()).toContain('sc-btn')
  expect(register.classes()).not.toContain('sc-btn-secondary')
  expect(login.classes()).toContain('sc-btn-secondary')
})

test('a signed in visitor is not offered a second account', () => {
  const wrapper = mountHome(true)

  expect(wrapper.find('[data-testid="home-register"]').exists()).toBe(false)
})

test('a signed out visitor is counted once, and again only when they click through', async () => {
  const wrapper = mountHome(false)

  expect(names()).toEqual(['home.signedout'])

  await wrapper.find('[data-testid="home-register"]').trigger('click')

  expect(names()).toEqual(['home.signedout', 'home.register'])
})

test('nobody is counted before the session answers', async () => {
  const wrapper = mountHome(undefined)

  expect(names()).toEqual([])

  await wrapper.setProps({ loggedIn: false })

  expect(names()).toEqual(['home.signedout'])
})

test('a signed in visitor gets their devices, not the introduction', () => {
  const wrapper = mountHome(true)

  expect(wrapper.find('[data-testid="home-intro"]').exists()).toBe(false)
  expect(wrapper.findComponent({ name: 'Devices' }).exists()).toBe(true)
})

test('nothing is claimed before the session answers', () => {
  const wrapper = mountHome(undefined)

  expect(wrapper.find('[data-testid="home-intro"]').exists()).toBe(false)
  expect(wrapper.findComponent({ name: 'Devices' }).exists()).toBe(false)
})
