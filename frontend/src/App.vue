<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import {
  getNewToken,
  setToken,
  clearToken,
  paymentService,
} from './services/payment.service'
import type { Payment, CreatePaymentRequest } from './types'
import { useDark } from './composables/useDark'
import { usePaymentSocket } from './composables/usePaymentSocket'
import DashboardLayout from './layouts/DashboardLayout.vue'
import MetricsCards from './components/payments/MetricsCards.vue'
import PaymentForm from './components/payments/PaymentForm.vue'
import PaymentTable from './components/payments/PaymentTable.vue'

useDark()

const token = ref<string | null>(localStorage.getItem('payment_token'))
const userId = ref('user_abc')
const loading = ref(false)
const error = ref('')
const payments = ref<Payment[]>([])
const loadingRefundId = ref<string | null>(null)

const isLoggedIn = computed(() => !!token.value)

function mergePaymentFromWS(p: Payment) {
  const i = payments.value.findIndex((x) => x.id === p.id)
  if (i >= 0) {
    payments.value[i] = p
  } else {
    payments.value = [p, ...payments.value]
  }
}

const { connected: wsConnected, connect: connectWS, disconnect: disconnectWS } = usePaymentSocket(
  () => token.value,
  mergePaymentFromWS
)

watch(token, (t) => {
  if (t) connectWS()
  else disconnectWS()
})

async function login() {
  error.value = ''
  loading.value = true
  try {
    const t = await getNewToken(userId.value)
    setToken(t)
    token.value = t
    await loadPayments()
    connectWS()
  } catch (e: unknown) {
    error.value = e instanceof Error ? e.message : 'Erro ao obter token'
  } finally {
    loading.value = false
  }
}

function logout() {
  disconnectWS()
  clearToken()
  token.value = null
  payments.value = []
}

async function loadPayments() {
  error.value = ''
  try {
    payments.value = await paymentService.list({ user_id: userId.value })
  } catch (e: unknown) {
    error.value = e instanceof Error ? e.message : 'Erro ao listar pagamentos'
  }
}

async function createPayment(payload: CreatePaymentRequest) {
  error.value = ''
  loading.value = true
  try {
    const p = await paymentService.create(payload)
    payments.value = [p, ...payments.value]
  } catch (e: unknown) {
    error.value = e instanceof Error ? e.message : 'Erro ao criar pagamento'
  } finally {
    loading.value = false
  }
}

async function refund(p: Payment) {
  if (p.status !== 'completed') return
  error.value = ''
  loadingRefundId.value = p.id
  try {
    const updated = await paymentService.refund(p.id)
    const i = payments.value.findIndex((x) => x.id === p.id)
    if (i >= 0) payments.value[i] = updated
  } catch (e: unknown) {
    error.value = e instanceof Error ? e.message : 'Erro ao estornar'
  } finally {
    loadingRefundId.value = null
  }
}

onMounted(() => {
  if (token.value) {
    loadPayments()
    connectWS()
  }
})
</script>

<template>
  <div v-if="!isLoggedIn" class="flex min-h-screen items-center justify-center bg-slate-100 p-4 dark:bg-slate-900">
    <div class="w-full max-w-sm rounded-xl border border-slate-200 bg-white p-6 shadow-lg dark:border-slate-600 dark:bg-slate-800">
      <h1 class="mb-2 text-xl font-semibold text-slate-900 dark:text-white">Payment API</h1>
      <p class="mb-4 text-sm text-slate-500 dark:text-slate-400">
        Informe um user_id para obter um token e acessar o dashboard.
      </p>
      <input
        v-model.trim="userId"
        type="text"
        placeholder="user_id"
        class="mb-4 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500 dark:border-slate-600 dark:bg-slate-700 dark:text-white dark:placeholder-slate-400"
      />
      <p v-if="error" class="mb-2 text-sm text-red-600 dark:text-red-400">{{ error }}</p>
      <button
        type="button"
        :disabled="loading"
        class="w-full rounded-lg bg-brand-600 py-2 text-sm font-medium text-white transition hover:bg-brand-700 disabled:opacity-60"
        @click="login"
      >
        {{ loading ? 'Entrando...' : 'Entrar' }}
      </button>
    </div>
  </div>

  <DashboardLayout v-else :user-id="userId" @logout="logout">
    <p v-if="error" class="mb-4 rounded-lg bg-red-50 px-4 py-2 text-sm text-red-700 dark:bg-red-900/30 dark:text-red-300">
      {{ error }}
    </p>

    <div class="space-y-6">
      <MetricsCards :payments="payments" />

      <PaymentForm :user-id="userId" :loading="loading" @create="createPayment" />

      <div>
        <div class="mb-3 flex items-center justify-between">
          <h2 class="text-lg font-semibold text-slate-900 dark:text-white">Pagamentos</h2>
          <div class="flex items-center gap-3">
            <span
              v-if="wsConnected"
              class="inline-flex items-center gap-1.5 rounded-full bg-emerald-100 px-2.5 py-0.5 text-xs font-medium text-emerald-800 dark:bg-emerald-900/40 dark:text-emerald-300"
            >
              <span class="h-1.5 w-1.5 rounded-full bg-emerald-500" />
              Tempo real
            </span>
            <button
              type="button"
              class="text-sm font-medium text-brand-600 hover:text-brand-700 dark:text-brand-400"
              @click="loadPayments"
            >
              Atualizar
            </button>
          </div>
        </div>
        <PaymentTable
          :payments="payments"
          :loading-refund-id="loadingRefundId"
          @refund="refund"
        />
      </div>
    </div>
  </DashboardLayout>
</template>
