<script setup lang="ts">
defineProps<{ status: string }>()
</script>

<template>
  <span
    :class="{
      'bg-emerald-100 text-emerald-800 dark:bg-emerald-900/40 dark:text-emerald-300': status === 'completed',
      'bg-amber-100 text-amber-800 dark:bg-amber-900/40 dark:text-amber-300': status === 'pending',
      'bg-red-100 text-red-800 dark:bg-red-900/40 dark:text-red-300': status === 'failed',
      'bg-violet-100 text-violet-800 dark:bg-violet-900/40 dark:text-violet-300': status === 'refunded',
    }"
    class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium"
  >
    {{ status }}
  </span>
</template>
