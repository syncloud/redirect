<template>
  <div class="sc-auth">
    <div class="sc-auth-wordmark">SYNCLOUD</div>
    <div class="sc-auth-card">
      <img class="sc-auth-logo" src="/logo.svg" alt="Syncloud">
      <h2 class="sc-auth-title">{{ $t('confirmEmail.title') }}</h2>
      <p class="sc-auth-message" data-testid="confirm-email-message">
        {{ message }}
      </p>
      <p class="sc-auth-note">
        <router-link to="/account" data-testid="confirm-email-account">{{ $t('confirmEmail.account') }}</router-link>
      </p>
    </div>
  </div>
</template>

<script>
import axios from 'axios'

export default {
  name: 'ConfirmEmail',
  data () {
    return {
      message: ''
    }
  },
  mounted () {
    const token = this.$route.query.token
    if (token === undefined) {
      this.message = this.$t('confirmEmail.unknownToken')
    } else {
      this.confirm(token)
    }
  },
  methods: {
    confirm: function (token) {
      axios.post('/api/user/email/confirm', { token: token })
        .then(response => {
          this.message = response.data.data
        })
        .catch(err => {
          if (err.response !== undefined && err.response.status === 400 && err.response.data.message) {
            this.message = err.response.data.message
            return
          }
          this.$router.push('/error')
        })
    }
  }
}
</script>
