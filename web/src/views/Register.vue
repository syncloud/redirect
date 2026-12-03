<template>
  <div class="sc-auth">
    <div class="sc-auth-wordmark">SYNCLOUD</div>
    <form class="sc-auth-card" data-testid="register-form" @submit="register">
      <img class="sc-auth-logo" src="/logo.svg" alt="Syncloud">
      <h2 class="sc-auth-title" data-testid="register-heading">{{ $t('register.heading') }}</h2>
      <p class="sc-auth-sub" data-testid="register-subtitle">{{ $t('register.subtitle') }}</p>

      <div id="errors_placeholder">
        <div class="sc-alert" :class="{ invisible: !isError }">{{ error }}</div>
      </div>

      <div id="group-email" class="sc-field sc-field-float">
        <input
          id="register_email"
          v-model="email"
          data-testid="register-email"
          name="email"
          type="email"
          autocomplete="email"
          inputmode="email"
          autocapitalize="off"
          spellcheck="false"
          autofocus
          placeholder=" "
          required=""
        >
        <label for="register_email">{{ $t('register.email') }}</label>
        <span id="help-email" class="sc-help">{{ emailError }}</span>
      </div>

      <div id="group-password" class="sc-field sc-field-float">
        <input
          id="register_password"
          v-model="password"
          data-testid="register-password"
          name="password"
          type="password"
          autocomplete="new-password"
          placeholder=" "
          required=""
        >
        <label for="register_password">{{ $t('register.password') }}</label>
        <span v-if="isPasswordError" id="help-password" class="sc-help">{{ passwordError }}</span>
        <span
          v-else
          class="sc-help sc-help-hint"
          data-testid="register-password-hint"
        >{{ $t('register.passwordHint') }}</span>
      </div>

      <button id="btnregister" data-testid="register-submit" name="btnregister" class="sc-btn">{{ $t('register.submit') }}</button>

      <p class="sc-auth-note" data-testid="register-next-steps">
        {{ $t('register.nextSteps') }}
        <a href="https://syncloud.org/setup" data-testid="register-setup-link">{{ $t('register.setupLink') }}</a>
      </p>

      <p class="sc-auth-note" data-testid="register-plan">{{ $t('register.plan', { price: monthlyPrice }) }}</p>

      <div class="sc-auth-links">
        <router-link to="/login" data-testid="register-login">{{ $t('register.login') }}</router-link>
        <router-link to="/privacy" data-testid="register-privacy">{{ $t('register.privacy') }}</router-link>
      </div>
    </form>
  </div>
</template>

<script>
import axios from 'axios'
import { storedGclid } from '../attribution'
import { proMonthlyAmount } from '../data/pricing'
import { track, REGISTER_VIEW, REGISTER_SUBMIT, REGISTER_FAILED } from '../track'

function showError (component, error) {
  if ('parameters_messages' in error) {
    for (let i = 0; i < error.parameters_messages.length; i++) {
      const pm = error.parameters_messages[i]
      switch (pm.parameter) {
        case 'email':
          component.emailError = pm.messages.join('\n')
          component.isEmailError = true
          break
        case 'password':
          component.passwordError = pm.messages.join('\n')
          component.isPasswordError = true
          break
      }
    }
  } else {
    component.isError = true
    component.error = error.message
  }
}

export default {
  name: 'Register',
  data () {
    return {
      email: '',
      isEmailError: false,
      emailError: '',
      password: '',
      isPasswordError: false,
      passwordError: '',
      error: '',
      isError: false
    }
  },
  computed: {
    monthlyPrice: function () {
      return proMonthlyAmount()
    }
  },
  mounted () {
    track(REGISTER_VIEW)
  },
  methods: {
    register: function (event) {
      this.isError = false
      track(REGISTER_SUBMIT)
      const request = { email: this.email, password: this.password }
      const gclid = this.$route.query.gclid || storedGclid()
      if (gclid) {
        request.gclid = gclid
      }
      axios.post('/api/user/create', request)
        .then(_ => {
          this.$router.push('/check-email')
        })
        .catch(err => {
          track(REGISTER_FAILED)
          if ('data' in err.response) {
            showError(this, err.response.data)
          } else {
            this.$router.push('/error')
          }
        })
      event.preventDefault()
    }
  }
}
</script>
<style>
@import '../style/form-center.css';
.invisible {
  display: none;
}
</style>
