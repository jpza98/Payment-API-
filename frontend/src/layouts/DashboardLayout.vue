<script setup lang="ts">
import { ref } from 'vue'
import {
  BanknotesIcon,
  ArrowRightOnRectangleIcon,
  ChartBarIcon,
  Bars3Icon,
  MoonIcon,
  SunIcon,
} from '@heroicons/vue/24/outline'
import { useDark } from '../composables/useDark'

defineProps<{ userId: string }>()
const emit = defineEmits<{ logout: [] }>()

const { isDark, toggle: toggleDark } = useDark()
const sidebarCollapsed = ref(false)
function toggleSidebar() {
  sidebarCollapsed.value = !sidebarCollapsed.value
}
</script>

<template>
  <div class="flex min-h-screen bg-slate-50 dark:bg-slate-900">
    <aside
      :class="[
        sidebarCollapsed ? 'w-20' : 'w-56',
        'fixed inset-y-0 left-0 z-10 flex flex-col border-r border-slate-200 bg-white shadow-sm transition-all duration-200 dark:border-slate-700 dark:bg-slate-800',
      ]"
    >
      <div class="flex h-14 items-center justify-between gap-2 border-b border-slate-200 px-3 dark:border-slate-700">
        <div class="flex min-w-0 flex-1 items-center gap-2">
          <div class="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg bg-brand-600 text-white">
            <BanknotesIcon class="h-5 w-5" />
          </div>
          <span
            v-show="!sidebarCollapsed"
            class="truncate text-sm font-semibold text-slate-900 dark:text-white"
          >
            Payment
          </span>
        </div>
        <button
          type="button"
          class="shrink-0 rounded p-1.5 text-slate-500 hover:bg-slate-100 hover:text-slate-700 dark:hover:bg-slate-700 dark:hover:text-slate-200"
          @click="toggleSidebar"
        >
          <Bars3Icon class="h-5 w-5" />
        </button>
      </div>
      <nav class="flex-1 space-y-0.5 p-3">
        <a
          href="#"
          class="flex items-center gap-3 rounded-lg bg-brand-50 px-3 py-2 text-sm font-medium text-brand-700 dark:bg-brand-900/30 dark:text-brand-300"
        >
          <ChartBarIcon class="h-5 w-5 shrink-0 text-brand-600 dark:text-brand-400" />
          <span v-show="!sidebarCollapsed">Dashboard</span>
        </a>
      </nav>
      <div class="space-y-1 border-t border-slate-200 p-3 dark:border-slate-700">
        <button
          type="button"
          class="flex w-full items-center gap-3 rounded-lg px-3 py-2 text-sm font-medium text-slate-600 transition hover:bg-slate-100 hover:text-slate-900 dark:text-slate-300 dark:hover:bg-slate-700 dark:hover:text-white"
          :title="isDark ? 'Claro' : 'Escuro'"
          @click="toggleDark"
        >
          <SunIcon v-if="isDark" class="h-5 w-5 shrink-0" />
          <MoonIcon v-else class="h-5 w-5 shrink-0" />
          <span v-show="!sidebarCollapsed">{{ isDark ? 'Claro' : 'Escuro' }}</span>
        </button>
        <div v-show="!sidebarCollapsed" class="truncate px-3 py-1 text-xs font-medium text-slate-500 dark:text-slate-400">
          {{ userId }}
        </div>
        <button
          type="button"
          class="flex w-full items-center gap-3 rounded-lg px-3 py-2 text-sm font-medium text-slate-600 transition hover:bg-slate-100 hover:text-slate-900 dark:text-slate-300 dark:hover:bg-slate-700 dark:hover:text-white"
          @click="emit('logout')"
        >
          <ArrowRightOnRectangleIcon class="h-5 w-5 shrink-0" />
          <span v-show="!sidebarCollapsed">Sair</span>
        </button>
      </div>
    </aside>
    <main
      :class="[
        sidebarCollapsed ? 'pl-20' : 'pl-56',
        'flex-1 transition-all duration-200',
      ]"
    >
      <div class="border-b border-slate-200 bg-white px-6 py-4 shadow-sm dark:border-slate-700 dark:bg-slate-800">
        <h1 class="text-xl font-semibold text-slate-900 dark:text-white">Dashboard</h1>
        <p class="text-sm text-slate-500 dark:text-slate-400">Visão geral dos pagamentos</p>
      </div>
      <div class="p-6">
        <slot />
      </div>
    </main>
  </div>
</template>
