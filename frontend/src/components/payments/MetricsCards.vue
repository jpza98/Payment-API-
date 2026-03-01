<script setup lang="ts">
import { BanknotesIcon, CheckCircleIcon, ClockIcon, ArrowUturnLeftIcon } from '@heroicons/vue/24/outline'
import type { Payment } from '../../types'
import { computed } from 'vue'

const props = defineProps<{ payments: Payment[] }>()

const today = computed(() => {
  const start = new Date()
  start.setHours(0, 0, 0, 0)
  return start.toISOString()
})

const metrics = computed(() => {
  const list = props.payments
  const todayTotal = list
    .filter((p) => p.status === 'completed' && p.created_at >= today.value)
    .reduce((s, p) => s + p.amount, 0)
  return {
    today: todayTotal,
    completed: list.filter((p) => p.status === 'completed').length,
    pending: list.filter((p) => p.status === 'pending').length,
    refunded: list.filter((p) => p.status === 'refunded').length,
  }
})

const cards = [
  { title: 'Total hoje', value: () => `R$ ${metrics.value.today.toFixed(2)}`, icon: BanknotesIcon, color: 'bg-white border border-slate-200 dark:bg-slate-800 dark:border-slate-600' },
  { title: 'Aprovados', value: () => String(metrics.value.completed), icon: CheckCircleIcon, color: 'bg-emerald-50 border border-emerald-200 dark:bg-emerald-900/20 dark:border-emerald-800' },
  { title: 'Pendentes', value: () => String(metrics.value.pending), icon: ClockIcon, color: 'bg-amber-50 border border-amber-200 dark:bg-amber-900/20 dark:border-amber-800' },
  { title: 'Estornos', value: () => String(metrics.value.refunded), icon: ArrowUturnLeftIcon, color: 'bg-violet-50 border border-violet-200 dark:bg-violet-900/20 dark:border-violet-800' },
]
</script>

<template>
  <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
    <div
      v-for="card in cards"
      :key="card.title"
      :class="[card.color]"
      class="rounded-xl p-4 shadow-sm"
    >
      <div class="flex items-center gap-3">
        <div class="rounded-lg bg-white/80 p-2 shadow-sm dark:bg-slate-700/50">
          <component :is="card.icon" class="h-5 w-5 text-slate-600 dark:text-slate-300" />
        </div>
        <div>
          <p class="text-xs font-medium uppercase tracking-wide text-slate-500 dark:text-slate-400">
            {{ card.title }}
          </p>
          <p class="text-xl font-semibold text-slate-900 dark:text-white">
            {{ card.value() }}
          </p>
        </div>
      </div>
    </div>
  </div>
</template>
