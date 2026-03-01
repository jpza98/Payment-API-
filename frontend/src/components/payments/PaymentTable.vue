<script setup lang="ts">
import { ArrowPathIcon } from '@heroicons/vue/24/outline'
import PaymentStatusBadge from './PaymentStatusBadge.vue'
import type { Payment } from '../../types'

defineProps<{
  payments: Payment[]
  loadingRefundId: string | null
}>()

const emit = defineEmits<{ refund: [payment: Payment] }>()

function formatDate(s: string) {
  return new Date(s).toLocaleString('pt-BR', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}
</script>

<template>
  <div class="overflow-hidden rounded-xl border border-slate-200 bg-white shadow-sm dark:border-slate-600 dark:bg-slate-800">
    <div class="overflow-x-auto">
      <table class="min-w-full divide-y divide-slate-200 dark:divide-slate-600">
        <thead class="bg-slate-50 dark:bg-slate-700/50">
          <tr>
            <th
              scope="col"
              class="px-4 py-3 text-left text-xs font-semibold uppercase tracking-wider text-slate-600 dark:text-slate-300"
            >
              Descrição
            </th>
            <th
              scope="col"
              class="px-4 py-3 text-right text-xs font-semibold uppercase tracking-wider text-slate-600 dark:text-slate-300"
            >
              Valor
            </th>
            <th
              scope="col"
              class="px-4 py-3 text-left text-xs font-semibold uppercase tracking-wider text-slate-600 dark:text-slate-300"
            >
              Status
            </th>
            <th
              scope="col"
              class="px-4 py-3 text-left text-xs font-semibold uppercase tracking-wider text-slate-600 dark:text-slate-300"
            >
              Data
            </th>
            <th scope="col" class="relative px-4 py-3">
              <span class="sr-only">Ações</span>
            </th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-200 bg-white dark:divide-slate-600 dark:bg-slate-800">
          <tr v-if="payments.length === 0">
            <td colspan="5" class="px-4 py-8 text-center text-sm text-slate-500 dark:text-slate-400">
              Nenhum pagamento encontrado.
            </td>
          </tr>
          <tr
            v-for="p in payments"
            :key="p.id"
            class="transition hover:bg-slate-50/50 dark:hover:bg-slate-700/50"
          >
            <td class="whitespace-nowrap px-4 py-3 text-sm font-medium text-slate-900 dark:text-slate-100">
              {{ p.description || p.idempotency_key }}
            </td>
            <td class="whitespace-nowrap px-4 py-3 text-right text-sm font-semibold text-slate-900 dark:text-slate-100">
              {{ p.currency }} {{ p.amount.toFixed(2) }}
            </td>
            <td class="whitespace-nowrap px-4 py-3">
              <PaymentStatusBadge :status="p.status" />
            </td>
            <td class="whitespace-nowrap px-4 py-3 text-sm text-slate-500 dark:text-slate-400">
              {{ formatDate(p.created_at) }}
            </td>
            <td class="whitespace-nowrap px-4 py-3 text-right">
              <button
                v-if="p.status === 'completed'"
                type="button"
                :disabled="loadingRefundId === p.id"
                class="inline-flex items-center gap-1 rounded-md bg-red-50 px-2 py-1.5 text-xs font-medium text-red-700 transition hover:bg-red-100 disabled:opacity-60 dark:bg-red-900/30 dark:text-red-300 dark:hover:bg-red-900/50"
                @click="emit('refund', p)"
              >
                <ArrowPathIcon class="h-3.5 w-3.5" />
                <span v-if="loadingRefundId === p.id">Estornando...</span>
                <span v-else>Estornar</span>
              </button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
