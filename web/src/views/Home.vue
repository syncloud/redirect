<template>
  <Devices
    v-if="loggedIn"
    :check-user-session="checkUserSession"
  />

  <div
    v-else-if="loggedIn === false"
    class="sc-page"
    data-testid="home-intro"
  >
    <section class="home-hero">
      <h1 class="sc-h1">{{ $t('home.accountTitle') }}</h1>
      <p class="sc-lead">
        {{ $t('home.accountLead') }}
      </p>
      <div class="home-actions">
        <router-link
          class="sc-btn sc-btn-inline"
          to="/register"
          data-testid="home-register"
          @click="onRegister"
        >
          {{ $t('home.register') }}
        </router-link>
        <router-link
          class="sc-btn sc-btn-secondary sc-btn-inline"
          to="/login"
          data-testid="home-login"
        >
          {{ $t('home.login') }}
        </router-link>
      </div>
    </section>

    <div class="home-tiles">
      <div class="sc-card home-tile">
        <h2 class="home-tile-title">{{ $t('home.setupTitle') }}</h2>
        <p class="home-tile-text">{{ $t('home.setupText') }}</p>
        <a
          class="home-tile-link"
          href="https://syncloud.org/setup"
          data-testid="home-build"
        >{{ $t('home.build') }}</a>
      </div>

      <div class="sc-card home-tile">
        <h2 class="home-tile-title">{{ $t('home.noDeviceTitle') }}</h2>
        <p class="home-tile-text">{{ $t('home.noDeviceText') }}</p>
        <router-link
          class="home-tile-link"
          to="/shop"
          data-testid="home-shop"
        >{{ $t('home.shop') }}</router-link>
      </div>
    </div>
  </div>
</template>

<script>
import Devices from './Devices.vue'
import { track, HOME_SIGNED_OUT, HOME_REGISTER } from '../track'

export default {
  name: 'HomeView',
  components: { Devices },
  props: {
    checkUserSession: Function,
    loggedIn: Boolean
  },
  watch: {
    loggedIn (value) {
      if (value === false) {
        track(HOME_SIGNED_OUT)
      }
    }
  },
  mounted () {
    if (this.loggedIn === false) {
      track(HOME_SIGNED_OUT)
    }
  },
  methods: {
    onRegister () {
      track(HOME_REGISTER)
    }
  }
}
</script>

<style scoped>
.home-hero {
  padding: 4px 0 30px;
}

.home-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
}

.home-tiles {
  display: grid;
  gap: 18px;
  grid-template-columns: 1fr;
}

@media (min-width: 768px) {
  .home-tiles {
    grid-template-columns: 1fr 1fr;
  }
}

.home-tile {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 10px;
}

.home-tile-title {
  margin: 0;
  font-size: 1.05rem;
  font-weight: 700;
  color: var(--sc-ink);
}

.home-tile-text {
  margin: 0;
  color: var(--sc-muted);
  font-size: 0.95rem;
  line-height: 1.55;
}

.home-tile-link {
  margin-top: auto;
  color: var(--sc-primary);
  font-weight: 600;
  text-decoration: none;
}

.home-tile-link:hover {
  text-decoration: underline;
}
</style>
