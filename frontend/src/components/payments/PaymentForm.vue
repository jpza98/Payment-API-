<script setup lang="ts">
import { ref, computed } from 'vue'
import { CreditCardIcon } from '@heroicons/vue/24/outline'
import type { CreatePaymentRequest } from '../../types'

const props = withDefaults(
  defineProps<{ userId?: string; loading?: boolean }>(),
  { userId: 'user_abc', loading: false }
)
const emit = defineEmits<{ create: [payload: CreatePaymentRequest] }>()

const description = ref('')
const amount = ref<number>(99.9)
const method = ref<'pix' | 'credit_card' | 'boleto'>('pix')

function generateIdempotencyKey() {
  return crypto.randomUUID?.() ?? `key-${Date.now()}-${Math.random().toString(36).slice(2)}`
}

const canSubmit = computed(() => description.value.trim().length > 0 && amount.value > 0)

function submit() {
  if (!canSubmit.value || props.loading) return
  const desc = description.value.trim()
  emit('create', {
    idempotency_key: generateIdempotencyKey(),
    user_id: props.userId,
    amount: Number(amount.value),
    currency: 'BRL',
    description: desc,
    method: method.value,
    metadata: {},
  })
  description.value = ''
  amount.value = 99.9
}
</script>

<template>
  <div class="rounded-xl border border-slate-200 bg-white p-6 shadow-sm dark:border-slate-600 dark:bg-slate-800">
    <h2 class="mb-4 flex items-center gap-2 text-lg font-semibold text-slate-900 dark:text-white">
      <CreditCardIcon class="h-5 w-5 text-brand-500" />
      Novo pagamento
    </h2>
    <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
      <div class="sm:col-span-2">
        <label class="mb-1 block text-sm font-medium text-slate-700 dark:text-slate-300">Descrição</label>
        <input
          v-model="description"
          type="text"
          placeholder="Ex: Assinatura Pro - Março 2025"
          class="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500 dark:border-slate-600 dark:bg-slate-700 dark:text-white dark:placeholder-slate-400"
        />
      </div>
      <div>
        <label class="mb-1 block text-sm font-medium text-slate-700 dark:text-slate-300">Valor (R$)</label>
        <input
          v-model.number="amount"
          type="number"
          step="0.01"
          min="0"
          class="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500 dark:border-slate-600 dark:bg-slate-700 dark:text-white"
        />
      </div>
      <div>
        <label class="mb-1 block text-sm font-medium text-slate-700 dark:text-slate-300">Método</label>
        <select
          v-model="method"
          class="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500 dark:border-slate-600 dark:bg-slate-700 dark:text-white"
        >
          <option value="pix">PIX</option>
          <option value="credit_card">Cartão de crédito</option>
          <option value="boleto">Boleto</option>
        </select>
      </div>
    </div>
    <div class="mt-4">
      <button
        type="button"
        :disabled="!canSubmit || loading"
        class="inline-flex items-center rounded-lg bg-brand-600 px-4 py-2 text-sm font-medium text-white shadow-sm transition hover:bg-brand-700 disabled:cursor-not-allowed disabled:opacity-60"
        @click="submit"
      >
        <span v-if="loading">Processando...</span>
        <span v-else>Criar pagamento</span>
      </button>
    </div>
  </div>
</template>
