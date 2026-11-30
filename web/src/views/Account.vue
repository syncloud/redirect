<template>

  <div class="sc-page">
    <div id="has_domains">
      <h1 class="sc-h1" data-testid="account-title">{{ $t('account.title') }}</h1>
      <p class="sc-lead">
        {{ $t('account.signedInAs') }} <strong data-testid="account-email">{{ email }}</strong>
      </p>
      <el-row :gutter="20">
        <el-col :xs="24" :md="12">
          <el-card class="account-card" shadow="never">
            <template #header>
              <div class="card-header">
                <span>{{ $t('account.subscription') }}</span>
                <el-tag
                  id="subscription_active"
                  type="success"
                  size="large"
                  v-if="userLoaded && subscriptionId !== undefined"
                >{{ $t('account.active') }}</el-tag>
                <span
                  id="subscription_inactive"
                  data-testid="subscription-inactive"
                  class="trial-note"
                  v-if="userLoaded && subscriptionId === undefined"
                >{{ $t('account.trialNote') }}</span>
              </div>
            </template>

            <div v-if="userLoaded && subscriptionId !== undefined">
              {{ $t('account.subscriptionIncludes') }}
              <ul>
                <li>{{ $t('account.domain') }}</li>
                <li>{{ $t('account.autoDns') }}</li>
                <li>{{ $t('account.relay10gb') }}</li>
                <li>{{ $t('account.mailRelay') }}</li>
                <li>{{ $t('account.emailSupport') }}</li>
              </ul>

              <div class="billing-row">
                <span>
                  {{ $t('account.billing') }}
                  <strong v-if="!included" data-testid="billing-current">{{ currentPriceText }}</strong>
                  <strong v-else data-testid="billing-included">{{ $t('account.billingIncluded') }}</strong>
                </span>
                <el-button
                  v-if="!included && subscriptionPeriod === 'month'"
                  type="primary"
                  plain
                  size="small"
                  id="switch_annual"
                  data-testid="switch-annual"
                  :loading="busy === 'switch'"
                  @click="switchToAnnual"
                >{{ $t('account.switchToAnnual') }}</el-button>
              </div>
              <div v-if="switchError" class="switch-error" data-testid="switch-error">{{ switchError }}</div>
            </div>

            <div v-show="userLoaded && subscriptionId === undefined">
              <div
                v-if="priceChangeNoticeVisible"
                class="price-change-notice"
                data-testid="price-change-notice"
              >{{ $t('account.priceChangeNotice', {
                date: priceChangeDate,
                monthly: proPriceFromPriceChangeDate.month,
                annual: proPriceFromPriceChangeDate.year
              }) }}</div>

              <div class="pay-section-label">{{ $t('account.billingLabel') }}</div>
              <el-radio-group v-if="userLoaded" v-model="period" size="large">
                <el-radio-button value="month" data-testid="billing-month">{{ $t('account.monthly') }}</el-radio-button>
                <el-radio-button value="year" data-testid="billing-year">{{ $t('account.annual') }}</el-radio-button>
              </el-radio-group>

              <div class="pay-section-label">{{ $t('account.planLabel') }}</div>
              <div class="plan-grid">
                <div
                  class="plan-card"
                  :class="{ selected: tier === 'pro' }"
                  data-testid="plan-pro"
                  @click="tier = 'pro'"
                >
                  <div class="plan-head">
                    <span class="plan-name">{{ $t('account.proName') }}</span>
                    <span class="plan-price" data-testid="plan-pro-price">{{ proPrice }}</span>
                  </div>
                  <ul class="plan-features">
                    <li>{{ $t('account.relay10gb') }}</li>
                    <li>{{ $t('account.mailRelay') }}</li>
                    <li>{{ $t('account.domain') }}</li>
                    <li>{{ $t('account.autoDns') }}</li>
                    <li>{{ $t('account.emailSupport') }}</li>
                  </ul>
                </div>
                <div
                  v-if="maxEnabled"
                  class="plan-card"
                  :class="{ selected: tier === 'max' }"
                  data-testid="plan-max"
                  @click="tier = 'max'"
                >
                  <div class="plan-head">
                    <span class="plan-name">{{ $t('account.maxName') }}</span>
                    <span class="plan-price">{{ maxPrice }}</span>
                  </div>
                  <ul class="plan-features">
                    <li>{{ $t('account.relay100gb') }}</li>
                    <li>{{ $t('account.mailRelay') }}</li>
                    <li>{{ $t('account.domain') }}</li>
                    <li>{{ $t('account.autoDns') }}</li>
                    <li>{{ $t('account.emailSupport') }}</li>
                  </ul>
                </div>
              </div>

              <div class="pay-section-label">{{ $t('account.payWith') }}</div>
              <div class="pay-methods">
                <el-button
                  type="primary"
                  size="large"
                  class="pay-button"
                  id="stripe_subscribe_btn"
                  data-testid="stripe-subscribe"
                  v-show="tier === 'pro' || stripeMaxEnabled"
                  :icon="CreditCard"
                  :disabled="paying"
                  :loading="busy === 'stripe'"
                  @click="stripeCheckout"
                >{{ $t('account.card') }}</el-button>

                <div class="pay-paypal-wrap">
                  <div id="paypal-buttons" class="pay-paypal" v-show="tier === 'pro' || paypalMaxEnabled"></div>

                  <div v-if="paypalBroken" class="switch-error" data-testid="plan-paypal-failed">{{ $t('account.paypalUnavailable') }}</div>
                  <div v-if="busy === 'paypal'" class="pay-overlay" data-testid="account-pay-busy">
                    <span class="pay-spinner" :aria-label="$t('account.openingPaypal')"/>
                  </div>
                </div>

                <div class="pay-crypto" v-show="tier === 'pro'">
                  <el-button text id="crypto_year" data-testid="crypto-toggle" @click="toggleCrypto">
                    {{ $t('account.payCrypto') }}
                  </el-button>
                  <div v-show="cryptoOpen" class="crypto-details">
                    <el-row class="crypto-row" style="border-top: 1px solid var(--el-border-color); padding-top: 5px">
                      <el-col :span="16" style="border-bottom: 1px solid var(--el-border-color); padding-bottom: 5px">
                        {{ $t('account.cryptoAmount') }}
                      </el-col>
                      <el-col :span="8" style="text-align: right; border-bottom: 4px solid #409EFF; padding-bottom: 5px">
                        {{ $t('account.cryptoEthAmount') }}
                      </el-col>
                    </el-row>
                    <el-row class="crypto-row">
                      <el-col :span="24">{{ $t('account.cryptoSendTo') }}</el-col>
                    </el-row>
                    <el-row class="crypto-row">
                      <el-col :span="24" style="text-align: center">
                        <code class="wallet">{{ wallet }}</code>
                        <el-button text :icon="CopyDocument" size="small" @click="copy" v-show="!copied"></el-button>
                        <el-icon color="green" style="padding: 0 10px 0 10px; vertical-align: middle; height: 24px" :size="34" v-show="copied">
                          <CircleCheck />
                        </el-icon>
                      </el-col>
                    </el-row>
                    <el-row class="crypto-row" style="padding-top: 2px">
                      <el-col :span="24">
                        {{ $t('account.cryptoScanQr') }}
                      </el-col>
                    </el-row>
                    <el-row class="crypto-row">
                      <el-col :span="4"/>
                      <el-col :span="16">
                        <el-image src="/assets/crypto-wallet-qr.png"></el-image>
                      </el-col>
                      <el-col :span="4"/>
                    </el-row>
                    <el-row class="crypto-row">
                      <el-col>
                        {{ $t('account.cryptoEnterTxId') }}
                      </el-col>
                    </el-row>
                    <el-row class="crypto-row">
                      <el-col>
                        <el-input v-model="cryptoTransactionId" id="crypto_transaction_id"></el-input>
                      </el-col>
                    </el-row>
                    <el-row class="crypto-row">
                      <el-col style="text-align:right">
                        <el-button
                          @click="cryptoSubscribe"
                          type="primary"
                          :disabled="cryptoTransactionId.length<10"
                          id="crypto_subscribe_btn"
                        >
                          {{ $t('account.subscribe') }}
                        </el-button>
                      </el-col>
                    </el-row>
                  </div>
                </div>

                <div class="pay-crypto">
                  <el-button text data-testid="redeem-toggle" @click="redeemOpen = !redeemOpen">
                    {{ $t('account.haveCode') }}
                  </el-button>
                  <div v-show="redeemOpen" class="crypto-details">
                    <el-row class="crypto-row">
                      <el-col>{{ $t('account.codeWhere') }}</el-col>
                    </el-row>
                    <el-row class="crypto-row">
                      <el-col>
                        <el-input v-model="redeemCode" data-testid="redeem-code"></el-input>
                      </el-col>
                    </el-row>
                    <el-row v-if="redeemError !== ''" class="crypto-row">
                      <el-col>
                        <div class="switch-error" data-testid="redeem-failed">{{ redeemError }}</div>
                      </el-col>
                    </el-row>
                    <el-row class="crypto-row">
                      <el-col style="text-align:right">
                        <el-button
                          @click="redeem"
                          type="primary"
                          :disabled="redeemCode.trim().length < 14"
                          data-testid="redeem-submit"
                        >
                          {{ $t('account.redeem') }}
                        </el-button>
                      </el-col>
                    </el-row>
                  </div>
                </div>
              </div>
            </div>

            <div v-if="userLoaded && subscriptionId !== undefined">
              <div style="padding-top: 10px">
                {{ $t('account.usingYourDomain') }}
              </div>
              <ol>
                <li>
                  {{ $t('account.copyNameServers') }}
                  <router-link to="/">{{ $t('account.domainLink') }}</router-link>
                </li>
                <li>
                  {{ $t('account.setNameServers') }}
                </li>
              </ol>

              <div style="text-align: right">
                <el-button type="danger" id="cancel" :icon="Close" @click="cancelSubscription">{{ $t('account.cancel') }}</el-button>
              </div>
            </div>
          </el-card>
        </el-col>

        <el-col :xs="24" :md="12">
          <el-card class="account-card" shadow="never">
            <template #header>
              <div class="card-header">
                <span>{{ $t('account.emailNotifications') }}</span>
              </div>
            </template>
            <div class="card-actions">
              <el-switch
                id="chk_email"
                data-testid="notification-toggle"
                v-model="notificationEnabled"
                :active-text="$t('account.sendNotifications')"
              />
              <el-button type="primary" id="save" :icon="Check" @click="notificationSave">{{ $t('account.save') }}</el-button>
            </div>
          </el-card>
        </el-col>

        <el-col :xs="24" :md="12">
          <el-card class="account-card" shadow="never">
            <template #header>
              <div class="card-header">
                <span>{{ $t('account.emailTitle') }}</span>
              </div>
            </template>
            <div class="password-form">
              <div v-if="pendingEmail" class="email-pending" data-testid="email-pending">
                <span>{{ $t('account.emailPending', { email: pendingEmail }) }}</span>
                <el-button :icon="Close" @click="cancelEmailChange" data-testid="email-cancel">{{ $t('account.emailCancel') }}</el-button>
              </div>
              <el-input
                v-model="newEmail"
                :placeholder="$t('account.newEmail')"
                data-testid="email-new"
              />
              <el-input
                v-model="emailPassword"
                type="password"
                show-password
                :placeholder="$t('account.currentPassword')"
                data-testid="email-password"
              />
              <div v-if="emailError !== ''" class="switch-error" data-testid="email-error">{{ emailError }}</div>
              <div class="card-actions">
                <el-button
                  type="primary"
                  :icon="Check"
                  :disabled="newEmail === '' || emailPassword === ''"
                  @click="changeEmail"
                  data-testid="email-submit"
                >{{ $t('account.changeEmail') }}</el-button>
              </div>
            </div>
          </el-card>
        </el-col>

        <el-col :xs="24" :md="12">
          <el-card class="account-card" shadow="never">
            <template #header>
              <div class="card-header">
                <span>{{ $t('account.password') }}</span>
              </div>
            </template>
            <div class="password-form">
              <el-input
                v-model="currentPassword"
                type="password"
                show-password
                :placeholder="$t('account.currentPassword')"
                data-testid="password-current"
              />
              <el-input
                v-model="newPassword"
                type="password"
                show-password
                :placeholder="$t('account.newPassword')"
                data-testid="password-new"
              />
              <div v-if="passwordError !== ''" class="switch-error" data-testid="password-error">{{ passwordError }}</div>
              <div v-if="passwordChanged" class="password-changed" data-testid="password-changed">{{ $t('account.passwordChanged') }}</div>
              <div class="card-actions">
                <el-button
                  type="primary"
                  :icon="Check"
                  :disabled="currentPassword === '' || newPassword === ''"
                  @click="changePassword"
                  data-testid="password-submit"
                >{{ $t('account.changePassword') }}</el-button>
              </div>
            </div>
          </el-card>
        </el-col>

        <el-col :xs="24" :md="12">
          <el-card class="account-card danger-card" shadow="never">
            <template #header>
              <div class="card-header">
                <span>{{ $t('account.dangerZone') }}</span>
              </div>
            </template>
            <h4>{{ $t('account.deleteThisAccount') }}</h4>
            <div class="card-actions">
              <span>{{ $t('account.deleteDescription') }}</span>
              <el-button type="danger" id="delete" data-testid="account-delete" :icon="Delete" @click="accountDelete">{{ $t('account.delete') }}</el-button>
            </div>
          </el-card>
        </el-col>

      </el-row>
    </div>
  </div>

  <CustomDialog :visible="deleteConfirmationVisible" @cancel="deleteConfirmationVisible = false"
          id="delete_confirmation" @confirm="accountDeleteConfirm">
    <template v-slot:title>{{ $t('account.deleteAccountTitle') }}</template>
    <template v-slot:text>
      <div>{{ $t('account.deleteConfirmBody') }}
      </div>
      <br>
      <div>{{ $t('account.areYouSure') }}</div>
    </template>
  </CustomDialog>

  <CustomDialog :visible="switchConfirmationVisible" @cancel="switchConfirmationVisible = false"
          id="switch_confirmation" @confirm="switchToAnnualConfirm">
    <template v-slot:title>{{ $t('account.switchTitle') }}</template>
    <template v-slot:text>
      <div>
        {{ $t('account.switchBody', { from: monthlyPriceText, to: annualPriceText }) }}
      </div>
      <br>
      <div>{{ $t('account.continueQuestion') }}</div>
    </template>
  </CustomDialog>

  <CustomDialog :visible="cancelConfirmationVisible" @cancel="cancelConfirmationVisible = false"
          id="cancel_confirmation" @confirm="cancelSubscriptionConfirm">
    <template v-slot:title>{{ $t('account.cancelTitle') }}</template>
    <template v-slot:text>
      <div>
        {{ $t('account.cancelBody') }}
      </div>
      <br>
      <div>{{ $t('account.areYouSure') }}</div>
    </template>
  </CustomDialog>

</template>
<script>
import axios from 'axios'
import CustomDialog from '../components/CustomDialog.vue'
import { loadScript } from '@paypal/paypal-js'
import { CircleCheck, CopyDocument, Check, Close, Delete, CreditCard } from '@element-plus/icons-vue'
import { markRaw } from 'vue'
import i18n from '../i18n'
import {
  track,
  PLAN_VIEW,
  PLAN_SUBSCRIBED,
  PLAN_TIER,
  PLAN_PERIOD,
  PLAN_STRIPE,
  PLAN_PAYPAL,
  PLAN_PAYPAL_FAILED,
  PLAN_CRYPTO,
  PLAN_CRYPTO_SENT,
  PLAN_SWITCH_ANNUAL,
  PLAN_CANCEL,
  PLAN_ERROR
} from '../track'
import {
  TIER_PRICES_FROM_PRICE_CHANGE_DATE,
  priceChangeDateText,
  priceChangePending,
  tierPrices
} from '../data/pricing'

const GRANT = 4

export default {
  name: 'Account',
  components: {
    CircleCheck,
    CustomDialog
  },
  props: {
    checkUserSession: Function
  },
  data () {
    return {
      notificationEnabled: false,
      email: '',
      currentPassword: '',
      newPassword: '',
      passwordError: '',
      passwordChanged: false,
      newEmail: '',
      emailPassword: '',
      emailError: '',
      pendingEmail: null,
      subscriptionId: String,
      subscriptionType: undefined,
      subscriptionPeriod: '',
      subscriptionTier: '',
      domainGroups: Array,
      planMonthlyId: String,
      planAnnualId: String,
      clientId: String,
      sdkUrl: '',
      paypalLoaded: Boolean,
      paypalBroken: false,
      userLoaded: Boolean,
      deleteConfirmationVisible: false,
      cancelConfirmationVisible: false,
      switchConfirmationVisible: false,
      switchError: '',
      period: 'month',
      tier: 'pro',
      stripeMaxEnabled: false,
      paypalMaxEnabled: false,
      planMaxMonthlyId: String,
      planMaxAnnualId: String,
      busy: '',
      cryptoOpen: false,
      cryptoTransactionId: '',
      redeemOpen: false,
      redeemCode: '',
      redeemError: '',
      wallet: '0x1c644443EA113Ef5aA17255a777EB909e2217566',
      copied: false,
      CopyDocument: markRaw(CopyDocument),
      Check: markRaw(Check),
      Close: markRaw(Close),
      Delete: markRaw(Delete),
      CreditCard: markRaw(CreditCard)
    }
  },
  watch: {
    userLoaded (value) {
      if (value && this.subscriptionId === undefined) {
        track(PLAN_VIEW)
      }
    },
    tier () {
      track(PLAN_TIER)
    },
    period () {
      track(PLAN_PERIOD)
    }
  },
  mounted () {
    this.subscriptionId = undefined
    this.paypalLoaded = false
    this.userLoaded = false
    const sessionId = this.$route && this.$route.query ? this.$route.query.stripe_session_id : undefined
    if (sessionId) {
      this.confirmStripe(sessionId)
    } else {
      if (this.$route && this.$route.query && this.$route.query.paypal_switch) {
        this.$router.replace({ query: {} })
      }
      this.reload()
    }
  },
  computed: {
    paying () {
      return this.busy !== ''
    },
    maxEnabled: function () {
      return this.stripeMaxEnabled || this.paypalMaxEnabled
    },
    periodKey: function () {
      return this.period === 'year' ? 'year' : 'month'
    },
    tierPrices: function () {
      return tierPrices()
    },
    proPrice: function () {
      return this.tierPrices.pro[this.periodKey]
    },
    maxPrice: function () {
      return this.tierPrices.max[this.periodKey]
    },
    priceChangeNoticeVisible: function () {
      return this.userLoaded && this.subscriptionId === undefined && priceChangePending()
    },
    priceChangeDate: function () {
      return priceChangeDateText(i18n.global.locale.value)
    },
    proPriceFromPriceChangeDate: function () {
      return TIER_PRICES_FROM_PRICE_CHANGE_DATE.pro
    },
    currentTierKey: function () {
      return this.subscriptionTier === 'max' ? 'max' : 'pro'
    },
    included: function () {
      return this.subscriptionType === GRANT
    },
    currentPriceText: function () {
      return this.tierPrices[this.currentTierKey][this.subscriptionPeriod === 'year' ? 'year' : 'month']
    },
    monthlyPriceText: function () {
      return this.tierPrices[this.currentTierKey].month
    },
    annualPriceText: function () {
      return this.tierPrices[this.currentTierKey].year
    }
  },
  methods: {
    copy: function () {
      navigator.clipboard.writeText(this.wallet)
      this.copied = true
      setTimeout(() => { this.copied = false }, 2000)
    },
    reload: function () {
      this.busy = ''
      axios.get('/api/user')
        .then(response => {
          this.notificationEnabled = response.data.data.notification_enabled
          this.email = response.data.data.email
          this.subscriptionId = response.data.data.subscription_id
          this.subscriptionType = response.data.data.subscription_type
          this.userLoaded = true
          this.loadPlan(this.subscriptionId)
        })
        .catch(this.onError)
      this.loadEmail()
    },
    loadEmail: function () {
      axios.get('/api/user/email')
        .then(response => {
          this.pendingEmail = response.data.data.pending_email
        })
        .catch(this.onError)
    },
    changeEmail: function () {
      this.emailError = ''
      axios.post('/api/user/email', { current_password: this.emailPassword, email: this.newEmail })
        .then(_ => {
          this.newEmail = ''
          this.emailPassword = ''
          this.loadEmail()
        })
        .catch(err => {
          if (err.response !== undefined && err.response.status === 400) {
            const data = err.response.data
            if (data.parameters_messages) {
              this.emailError = data.parameters_messages.flatMap(pm => pm.messages).join('\n')
            } else {
              this.emailError = data.message
            }
            return
          }
          this.onError(err)
        })
    },
    cancelEmailChange: function () {
      axios.delete('/api/user/email')
        .then(_ => {
          this.loadEmail()
        })
        .catch(this.onError)
    },
    loadPlan: function (subscriptionId) {
      axios.get('/api/plan')
        .then(response => {
          this.planAnnualId = response.data.data.plan_annual_id
          this.planMonthlyId = response.data.data.plan_monthly_id
          this.planMaxAnnualId = response.data.data.plan_max_annual_id
          this.planMaxMonthlyId = response.data.data.plan_max_monthly_id
          this.clientId = response.data.data.client_id
          this.sdkUrl = response.data.data.sdk_url
          this.stripeMaxEnabled = response.data.data.stripe_max_enabled
          this.paypalMaxEnabled = response.data.data.paypal_max_enabled
          this.subscriptionPeriod = response.data.data.current_period
          this.subscriptionTier = response.data.data.current_tier
          if (!subscriptionId && !this.paypalLoaded) {
            this.enablePayPal(this.clientId)
          }
        })
        .catch(this.onPlanError)
    },
    subscribe: function () {

    },
    toggleCrypto: function () {
      this.cryptoOpen = !this.cryptoOpen
      if (this.cryptoOpen) {
        track(PLAN_CRYPTO)
      }
    },
    redeem: function () {
      this.redeemError = ''
      axios.post('/api/plan/redeem', { code: this.redeemCode })
        .then(_ => {
          this.redeemOpen = false
          this.redeemCode = ''
          this.reload()
        })
        .catch(err => {
          if (err.response !== undefined && err.response.status === 400) {
            this.redeemError = err.response.data.message
            return
          }
          this.onPlanError(err)
        })
    },
    cryptoSubscribe: function () {
      track(PLAN_CRYPTO_SENT)
      axios.post('/api/plan/subscribe/crypto', { subscription_id: this.cryptoTransactionId })
        .then(_ => {
          track(PLAN_SUBSCRIBED)
          this.reload()
        })
        .catch(this.onPlanError)
    },
    stripeCheckout: function () {
      this.busy = 'stripe'
      track(PLAN_STRIPE)
      const annual = this.period === 'year'
      let plan
      if (this.tier === 'max') {
        plan = annual ? 'max_annual' : 'max_monthly'
      } else {
        plan = annual ? 'annual' : 'monthly'
      }
      axios.post('/api/plan/subscribe/stripe/checkout', { plan: plan })
        .then(response => {
          window.location.href = response.data.data.url
        })
        .catch(this.onPlanError)
    },
    confirmStripe: function (sessionId) {
      axios.post('/api/plan/subscribe/stripe', { subscription_id: sessionId })
        .then(_ => {
          track(PLAN_SUBSCRIBED)
          this.$router.replace({ query: {} })
          this.reload()
        })
        .catch(this.onPlanError)
    },
    enablePayPal: function (clientId) {
      const options = {
        clientId: clientId,
        vault: true,
        intent: 'subscription',
        disableFunding: 'card'
      }
      if (this.sdkUrl) {
        options.sdkBaseUrl = this.sdkUrl
      }
      loadScript(options)
        .then((paypal) => {
          paypal
            .Buttons({
              style: { layout: 'vertical', label: 'paypal', tagline: false, height: 44, borderRadius: 0 },
              onClick: () => {
                this.busy = 'paypal'
                track(PLAN_PAYPAL)
              },
              onCancel: () => {
                this.busy = ''
              },
              onError: () => {
                this.busy = ''
              },
              createSubscription: (data, actions) => {
                let planId
                if (this.tier === 'max') {
                  planId = this.period === 'year' ? this.planMaxAnnualId : this.planMaxMonthlyId
                } else {
                  planId = this.period === 'year' ? this.planAnnualId : this.planMonthlyId
                }
                return actions.subscription.create({ plan_id: planId })
              },
              onApprove: (data, actions) => {
                axios.post('/api/plan/subscribe/paypal', { subscription_id: data.subscriptionID })
                  .then(_ => {
                    track(PLAN_SUBSCRIBED)
                    this.reload()
                  })
                  .catch(this.onPlanError)
              }
            })
            .render('#paypal-buttons')
          this.paypalLoaded = true
        })
        .catch((err) => {
          this.paypalBroken = true
          track(PLAN_PAYPAL_FAILED)
          console.error('failed to load the PayPal JS SDK script', err)
        })
    },
    changePassword: function () {
      this.passwordError = ''
      this.passwordChanged = false
      axios.post('/api/user/password', { current_password: this.currentPassword, password: this.newPassword })
        .then(_ => {
          this.currentPassword = ''
          this.newPassword = ''
          this.passwordChanged = true
        })
        .catch(err => {
          if (err.response !== undefined && err.response.status === 400) {
            const data = err.response.data
            if (data.parameters_messages) {
              this.passwordError = data.parameters_messages.flatMap(pm => pm.messages).join('\n')
            } else {
              this.passwordError = data.message
            }
            return
          }
          this.onError(err)
        })
    },
    notificationSave: function () {
      const action = this.notificationEnabled ? 'enable' : 'disable'
      axios.post('/api/notification/' + action)
        .then(_ => {
          this.reload()
        })
        .catch(this.onError)
    },
    switchToAnnual: function () {
      track(PLAN_SWITCH_ANNUAL)
      this.switchConfirmationVisible = true
    },
    switchToAnnualConfirm: function () {
      this.switchConfirmationVisible = false
      this.switchError = ''
      this.busy = 'switch'
      axios.post('/api/plan/switch')
        .then(response => {
          const url = response.data.data.url
          if (url) {
            window.location.href = url
          } else {
            this.reload()
          }
        })
        .catch(err => {
          this.busy = ''
          track(PLAN_ERROR)
          if (err.response && err.response.status === 401) {
            this.$router.push('/login')
            return
          }
          this.switchError = (err.response && err.response.data && err.response.data.message) ||
            this.$t('account.switchFailed')
        })
    },
    cancelSubscription: function () {
      track(PLAN_CANCEL)
      this.cancelConfirmationVisible = true
    },
    cancelSubscriptionConfirm: function () {
      this.cancelConfirmationVisible = false
      axios.delete('/api/plan')
        .then(_ => {
          this.reload()
        })
        .catch(this.onPlanError)
    },
    accountDelete: function () {
      this.deleteConfirmationVisible = true
    },
    accountDeleteConfirm: function () {
      this.deleteConfirmationVisible = false
      axios.delete('/api/user')
        .then(_ => {
          this.checkUserSession()
        })
        .catch(this.onError)
    },
    onPlanError: function (err) {
      track(PLAN_ERROR)
      this.onError(err)
    },
    onError: function (err) {
      this.busy = ''
      console.log(err)
      if (err.response.status === 401) {
        this.$router.push('/login')
      } else {
        this.$router.push('/error')
      }
    }
  }
}
</script>
<style>
.account-card {
  margin-bottom: 20px;
}
.card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.trial-note {
  color: var(--el-text-color-secondary);
  font-size: 14px;
}
.billing-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  margin-top: 8px;
  padding-top: 12px;
  border-top: 1px solid var(--el-border-color);
}
.billing-row #switch_annual {
  margin-left: auto;
}
.switch-error {
  margin-top: 8px;
  color: var(--el-color-danger);
  font-size: 14px;
}
.card-actions {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}
.password-form {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.email-pending {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.password-changed {
  color: var(--el-color-success);
}

.danger-card {
  --el-card-border-color: var(--el-color-danger);
}
.price-change-notice {
  margin-top: 12px;
  padding: 10px 12px;
  border-inline-start: 3px solid var(--el-color-primary);
  border-radius: 4px;
  background: var(--el-fill-color-light);
  color: var(--el-text-color-regular);
  font-size: 14px;
  line-height: 1.6;
}
.pay-section-label {
  font-weight: 600;
  color: var(--el-text-color-secondary);
  margin: 20px 0 8px 0;
}
.plan-grid {
  display: flex;
  gap: 12px;
  flex-wrap: wrap;
}
.plan-card {
  flex: 1 1 200px;
  border: 2px solid var(--el-border-color);
  border-radius: 12px;
  padding: 16px;
  cursor: pointer;
  transition: border-color 0.2s ease, box-shadow 0.2s ease;
}
.plan-card:hover {
  border-color: var(--el-color-primary-light-5);
}
.plan-card.selected {
  border-color: var(--el-color-primary);
  box-shadow: 0 0 0 1px var(--el-color-primary);
}
.plan-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  margin-bottom: 10px;
}
.plan-name {
  font-size: 18px;
  font-weight: 700;
}
.plan-price {
  font-size: 15px;
  font-weight: 600;
  color: var(--el-color-primary);
}
.plan-features {
  margin: 0;
  padding-left: 18px;
  color: var(--el-text-color-regular);
  font-size: 14px;
  line-height: 1.7;
}
.pay-methods {
  display: flex;
  flex-direction: column;
  gap: 12px;
  max-width: 320px;
}
.pay-button {
  width: 100%;
}
.pay-paypal-wrap {
  position: relative;
}
.pay-overlay {
  position: absolute;
  inset: 0;
  z-index: 1000;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: var(--el-border-radius-base, 4px);
  background: color-mix(in srgb, var(--el-bg-color) 78%, transparent);
}
.pay-spinner {
  width: 22px;
  height: 22px;
  border: 2px solid rgba(0, 0, 0, 0.18);
  border-top-color: var(--el-color-primary);
  border-radius: 50%;
  animation: pay-spin 0.7s linear infinite;
}
@keyframes pay-spin {
  to {
    transform: rotate(360deg);
  }
}
@media (prefers-reduced-motion: reduce) {
  .pay-spinner {
    animation-duration: 2.4s;
  }
}
.pay-paypal {
  height: 44px;
  border-radius: var(--el-border-radius-base, 4px);
  overflow: hidden;
  min-height: 1px;
}
.pay-crypto {
  margin-top: 4px;
}
.crypto-details {
  max-width: 400px;
  padding-top: 8px;
}
.crypto-row {
  padding-bottom: 10px;
}
.wallet {
  border: 2px dashed var(--el-border-color);
  font-size: 90%;
}
@media (max-width: 1000px) {
  .wallet {
    border: 2px dashed var(--el-border-color);
    font-size: 10px;
  }
}
@media (max-width: 767px) {
  .wallet {
    border: 2px dashed var(--el-border-color);
    font-size: 90%;
  }
}
@media (max-width: 430px) {
  .wallet {
    border: 2px dashed var(--el-border-color);
    font-size: 10px;
  }
}

</style>
