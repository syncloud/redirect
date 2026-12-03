import { mount } from '@vue/test-utils'
import CheckEmail from '../../src/views/CheckEmail.vue'
import { track } from '../../src/track'

jest.mock('../../src/track', () => ({
  ...jest.requireActual('../../src/track'),
  track: jest.fn()
}))

beforeEach(() => track.mockClear())

const RouterLinkStub = { props: ['to'], template: '<a :href="to"><slot /></a>' }

function mountCheckEmail () {
  return mount(CheckEmail, {
    global: {
      components: { RouterLink: RouterLinkStub }
    }
  })
}

test('an account that was asked for is counted, so the email step can be measured', () => {
  const wrapper = mountCheckEmail()

  expect(track.mock.calls.map(call => call[0])).toEqual(['register.sent'])
  wrapper.unmount()
})

test('someone who never got the email is offered the way back', () => {
  const wrapper = mountCheckEmail()

  expect(wrapper.find('[data-testid="check-email-register"]').attributes('href')).toBe('/register')
  wrapper.unmount()
})
