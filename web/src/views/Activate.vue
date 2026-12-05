<template>
  <div class="sc-auth">
    <div class="sc-auth-wordmark">SYNCLOUD</div>
    <div class="sc-auth-card">
      <img class="sc-auth-logo" src="/logo.svg" alt="Syncloud">
      <h2 class="sc-auth-title">{{ $t('activate.title') }}</h2>
      <p id="activated" class="sc-auth-message" data-testid="activate-message">
        {{ message }}
      </p>
      <p class="sc-auth-note">
        <router-link to="/login" data-testid="activate-login">{{ $t('activate.login') }}</router-link>
      </p>
    </div>
  </div>
</template>

<script>
import axios from 'axios'
import { track, ACTIVATE_OPENED, ACTIVATE_FAILED } from '../track'

export default {
  name: 'Activate',
  data () {
    return {
      message: ''
    }
  },
  mounted () {
    const token = this.$route.query.token
    if (token === undefined) {
      track(ACTIVATE_FAILED)
      this.message = this.$t('activate.unknownToken')
    } else {
      track(ACTIVATE_OPENED)
      this.activate(token)
    }
  },
  methods: {
    activate: function (token) {
      axios.post('/api/user/activate', { token: token })
        .then(response => {
          if (response.data.data) {
            this.message = response.data.data
          }
        })
        .catch(err => {
          track(ACTIVATE_FAILED)
          if (err.response.status === 400) {
            if (err.response.data.message) {
              this.message = err.response.data.message
              return
            }
          }
          this.$router.push('/error')
        })
    }
  }
}
</script>
<style>
</style>
