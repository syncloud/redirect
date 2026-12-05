<template>
  <div class="sc-auth">
    <div class="sc-auth-wordmark">SYNCLOUD</div>
    <form class="sc-auth-card" data-testid="login-form" @submit="login">
      <img class="sc-auth-logo" src="/logo.svg" alt="Syncloud">
      <h2 class="sc-auth-title" data-testid="login-heading">{{ $t('login.heading') }}</h2>

      <div id="errors_placeholder">
        <div id="error" class="sc-alert" :class="{ invisible: !isError }">{{ error }}</div>
      </div>

      <div id="group-email" class="sc-field sc-field-float">
        <input
          id="email"
          v-model="email"
          data-testid="login-email"
          type="email"
          autocomplete="email"
          inputmode="email"
          autocapitalize="off"
          spellcheck="false"
          autofocus
          placeholder=" "
          required=""
        >
        <label for="email">{{ $t('login.email') }}</label>
        <span id="help-email" class="sc-help">{{ emailError }}</span>
      </div>

      <div id="group-password" class="sc-field sc-field-float">
        <input
          id="password"
          v-model="password"
          data-testid="login-password"
          type="password"
          autocomplete="current-password"
          placeholder=" "
          required=""
        >
        <label for="password">{{ $t('login.password') }}</label>
        <span id="help-password" class="sc-help">{{ passwordError }}</span>
      </div>

      <button id="submit" data-testid="login-submit" class="sc-btn">{{ $t('login.submit') }}</button>

      <div class="sc-auth-links">
        <router-link id="forgot" to="/forgot" data-testid="login-forgot">{{ $t('login.forgot') }}</router-link>
        <router-link id="register" to="/register" data-testid="login-register">{{ $t('login.register') }}</router-link>
      </div>
    </form>
  </div>
</template>

<script>
import axios from 'axios'
import { track, LOGIN_VIEW } from '../track'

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
  name: 'Login',
  props: {
    checkUserSession: Function
  },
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
  mounted () {
    track(LOGIN_VIEW)
  },
  methods: {
    login: function (event) {
      this.isError = false
      axios.post('/api/user/login', { email: this.email, password: this.password })
        .then(_ => {
          this.checkUserSession()
          this.$router.push(this.$route.query.next || '/')
        })
        .catch(err => {
          showError(this, err.response.data)
        })
      event.preventDefault()
    }
  }
}
</script>
<style>
@import '../style/form-center.css';

.visible {
  display: block;
}
.invisible {
  display: none;
}
</style>
